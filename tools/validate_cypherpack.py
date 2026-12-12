#!/usr/bin/env python3
"""Validate declarative CYPHER reference add-on packages without installing them."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import stat
import sys
import zipfile
import zlib
from pathlib import Path, PurePosixPath
from typing import Any

MAX_ARCHIVE_BYTES = 2 * 1024 * 1024
MAX_TOTAL_BYTES = 8 * 1024 * 1024
MAX_FILE_BYTES = 512 * 1024
MAX_ENTRIES = 1024
ALLOWED_TYPES = {"campaign", "app-tool", "skin", "alternate-handler"}
ALLOWED_SUFFIXES = {".json", ".txt"}
PACKAGE_ID = re.compile(r"^[a-z0-9][a-z0-9.-]{2,95}$")
SEMVER = re.compile(r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")
SHA256 = re.compile(r"^[0-9a-f]{64}$")
COLOR = re.compile(r"^#[0-9a-fA-F]{6}$")
PERMISSION = re.compile(r"^(?:action:[a-z][a-z0-9_.-]{1,63}|ui:declarative|theme:tokens|campaign-content|handler:profile-memory|handler:authored-rules)$")


class ValidationError(ValueError):
    pass


def fail(message: str) -> None:
    raise ValidationError(message)


def exact_fields(value: dict[str, Any], required: set[str], label: str, optional: set[str] | None = None) -> None:
    optional = optional or set()
    missing = required - value.keys()
    extra = value.keys() - required - optional
    if missing:
        fail(f"{label} is missing fields: " + ", ".join(sorted(missing)))
    if extra:
        fail(f"{label} has unsupported fields: " + ", ".join(sorted(extra)))


def safe_name(name: str, *, is_dir: bool = False) -> str:
    if not name or "\\" in name or name.startswith("/") or re.match(r"^[A-Za-z]:", name):
        fail(f"unsafe content path: {name!r}")
    path = PurePosixPath(name)
    if any(part in ("", ".", "..") for part in path.parts) or path.as_posix() != name:
        fail(f"unsafe content path: {name!r}")
    reserved_windows_names = {"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$", *(f"COM{i}" for i in range(1, 10)), *(f"LPT{i}" for i in range(1, 10))}
    if any(part.endswith((".", " ")) or any(ord(char) < 32 or char in '<>:"|?*' for char in part) or part.split(".", 1)[0].upper() in reserved_windows_names for part in path.parts):
        fail(f"non-portable content path: {name!r}")
    if not is_dir and Path(name).suffix.lower() not in ALLOWED_SUFFIXES:
        fail(f"only JSON and plain-text payloads are supported: {name}")
    return name


def read_directory(root: Path) -> dict[str, bytes]:
    try:
        root_mode = root.lstat().st_mode
    except OSError as exc:
        fail(f"cannot inspect package directory: {exc}")
    if not stat.S_ISDIR(root_mode):
        fail(f"not a directory: {root}")
    result: dict[str, bytes] = {}
    normalized_names: set[str] = set()
    total = 0
    # Walk incrementally so an oversized directory cannot allocate an
    # unbounded path list before the entry cap is enforced.
    entries_seen = 0
    pending = [root]
    while pending:
        directory = pending.pop()
        try:
            with os.scandir(directory) as children:
                for child in children:
                    entries_seen += 1
                    if entries_seen > MAX_ENTRIES:
                        fail(f"directory contains more than {MAX_ENTRIES} entries")
                    path = Path(child.path)
                    name = path.relative_to(root).as_posix()
                    normalized = name.casefold()
                    if normalized in normalized_names:
                        fail(f"case-insensitive duplicate content path: {name}")
                    normalized_names.add(normalized)
                    mode = path.lstat().st_mode
                    safe_name(name, is_dir=stat.S_ISDIR(mode))
                    if stat.S_ISLNK(mode):
                        fail(f"symlink is forbidden: {name}")
                    if stat.S_ISDIR(mode):
                        pending.append(path)
                        continue
                    if not stat.S_ISREG(mode):
                        fail(f"non-regular file is forbidden: {name}")
                    name = safe_name(name)
                    if normalized == "manifest.json" and name != "manifest.json":
                        fail("manifest path must use exact lowercase spelling")
                    if name == "manifest.json":
                        continue
                    size = path.stat().st_size
                    if size > MAX_FILE_BYTES:
                        fail(f"file exceeds {MAX_FILE_BYTES} bytes: {name}")
                    total += size
                    if total > MAX_TOTAL_BYTES:
                        fail(f"package exceeds {MAX_TOTAL_BYTES} uncompressed bytes")
                    result[name] = path.read_bytes()
        except OSError as exc:
            fail(f"cannot safely walk package directory: {exc}")
    return result


def read_archive(path: Path) -> tuple[bytes, dict[str, bytes]]:
    try:
        size = path.stat().st_size
    except OSError as exc:
        fail(f"cannot inspect ZIP archive: {exc}")
    if size > MAX_ARCHIVE_BYTES:
        fail(f"archive exceeds {MAX_ARCHIVE_BYTES} bytes")
    try:
        archive = zipfile.ZipFile(path)
    except (OSError, zipfile.BadZipFile) as exc:
        fail(f"invalid ZIP archive: {exc}")
    with archive:
        infos = archive.infolist()
        if len(infos) > MAX_ENTRIES:
            fail(f"archive contains more than {MAX_ENTRIES} entries")
        result: dict[str, bytes] = {}
        normalized_names: set[str] = set()
        total = 0
        manifest: bytes | None = None
        for info in infos:
            is_dir = info.is_dir()
            name = safe_name(info.filename[:-1] if is_dir and info.filename.endswith("/") else info.filename, is_dir=is_dir)
            normalized = name.casefold()
            if normalized in normalized_names:
                fail(f"case-insensitive duplicate archive entry: {name}")
            normalized_names.add(normalized)
            if normalized == "manifest.json" and name != "manifest.json":
                fail("manifest path must use exact lowercase spelling")
            if name in result or name == "manifest.json" and manifest is not None:
                fail(f"duplicate archive entry: {name}")
            mode = (info.external_attr >> 16) & 0xFFFF
            file_type = stat.S_IFMT(mode)
            if info.is_dir():
                if file_type not in (0, stat.S_IFDIR) or mode & (stat.S_ISUID | stat.S_ISGID | stat.S_ISVTX):
                    fail(f"unsafe directory metadata: {name}")
                continue
            if file_type not in (0, stat.S_IFREG):
                fail(f"non-regular archive entry is forbidden: {name}")
            if mode & (stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH | stat.S_ISUID | stat.S_ISGID | stat.S_ISVTX):
                fail(f"executable or special permission bits are forbidden: {name}")
            if info.file_size > MAX_FILE_BYTES:
                fail(f"file exceeds {MAX_FILE_BYTES} bytes: {name}")
            try:
                chunks: list[bytes] = []
                actual_size = 0
                with archive.open(info, "r") as member:
                    while chunk := member.read(64 * 1024):
                        actual_size += len(chunk)
                        total += len(chunk)
                        if actual_size > MAX_FILE_BYTES:
                            fail(f"decompressed file exceeds {MAX_FILE_BYTES} bytes: {name}")
                        if total > MAX_TOTAL_BYTES:
                            fail(f"package exceeds {MAX_TOTAL_BYTES} uncompressed bytes")
                        chunks.append(chunk)
                data = b"".join(chunks)
            except (RuntimeError, NotImplementedError, zipfile.BadZipFile, OSError, EOFError, zlib.error) as exc:
                fail(f"cannot safely read {name}: {exc}")
            if actual_size != info.file_size:
                fail(f"declared size does not match contents: {name}")
            if actual_size > 0 and info.compress_size == 0:
                fail(f"invalid compression metadata: {name}")
            if name == "manifest.json":
                manifest = data
            else:
                result[name] = data
        if manifest is None:
            fail("archive must contain manifest.json at its root")
        return manifest, result


def parse_json(data: bytes, label: str) -> dict[str, Any]:
    try:
        value = json.loads(data.decode("utf-8"))
    except (UnicodeDecodeError, json.JSONDecodeError, RecursionError) as exc:
        fail(f"{label} is not valid UTF-8 JSON: {exc}")
    if not isinstance(value, dict):
        fail(f"{label} must contain a JSON object")
    return value


def check_manifest(manifest: dict[str, Any], files: dict[str, bytes], api_version: int) -> str:
    required = {"schema_version", "id", "type", "version", "author", "license", "description", "api", "dependencies", "conflicts", "permissions", "content_files", "signature"}
    missing = required - manifest.keys()
    extra = manifest.keys() - required
    if missing:
        fail("manifest is missing fields: " + ", ".join(sorted(missing)))
    if extra:
        fail("manifest has unsupported fields: " + ", ".join(sorted(extra)))
    if type(manifest["schema_version"]) is not int or manifest["schema_version"] != 1:
        fail("unsupported manifest schema_version")
    package_id = manifest["id"]
    if not isinstance(package_id, str) or not PACKAGE_ID.fullmatch(package_id):
        fail("id must be a lowercase namespaced package ID")
    pack_type = manifest["type"]
    if not isinstance(pack_type, str) or pack_type not in ALLOWED_TYPES:
        fail("type must be one of: " + ", ".join(sorted(ALLOWED_TYPES)))
    if not isinstance(manifest["version"], str) or not SEMVER.fullmatch(manifest["version"]):
        fail("version must use MAJOR.MINOR.PATCH semantic-version form")
    for field in ("author", "license", "description"):
        value = manifest[field]
        if not isinstance(value, str) or not value.strip() or len(value) > 500:
            fail(f"{field} must be a non-empty string of at most 500 characters")
    api = manifest["api"]
    if not isinstance(api, dict) or set(api) != {"min", "max"}:
        fail("api must contain integer min and max fields")
    if any(type(api[k]) is not int or api[k] < 1 for k in ("min", "max")) or api["min"] > api["max"]:
        fail("api range is invalid")
    if not api["min"] <= api_version <= api["max"]:
        fail(f"package API range does not include validator API {api_version}")
    for field in ("dependencies", "conflicts", "permissions"):
        if not isinstance(manifest[field], list) or any(not isinstance(v, str) or not v for v in manifest[field]):
            fail(f"{field} must be an array of non-empty strings")
        if len(manifest[field]) > 128:
            fail(f"{field} exceeds the 128-entry limit")
        if len(set(manifest[field])) != len(manifest[field]):
            fail(f"{field} contains duplicate values")
    if package_id in manifest["dependencies"] or package_id in manifest["conflicts"]:
        fail("a package cannot depend on or conflict with itself")
    for field in ("dependencies", "conflicts"):
        if any(not PACKAGE_ID.fullmatch(value) for value in manifest[field]):
            fail(f"{field} must contain namespaced package IDs")
    if any(not PERMISSION.fullmatch(value) for value in manifest["permissions"]):
        fail("permissions contain an unsupported capability")
    if manifest["signature"] is not None:
        fail("publisher signatures are not supported by this validator; use null")
    declared = manifest["content_files"]
    if not isinstance(declared, dict) or not declared:
        fail("content_files must be a non-empty path-to-SHA-256 object")
    declared_names = set()
    normalized_declared: set[str] = set()
    for name, digest in declared.items():
        safe_name(name)
        normalized = name.casefold()
        if normalized in normalized_declared:
            fail(f"case-insensitive duplicate content path: {name}")
        normalized_declared.add(normalized)
        if name == "manifest.json":
            fail("manifest.json cannot declare itself as payload")
        if not isinstance(digest, str) or not SHA256.fullmatch(digest):
            fail(f"invalid lowercase SHA-256 for {name}")
        declared_names.add(name)
    if declared_names != files.keys():
        missing_files = sorted(declared_names - files.keys())
        unlisted = sorted(files.keys() - declared_names)
        details = []
        if missing_files:
            details.append("missing: " + ", ".join(missing_files))
        if unlisted:
            details.append("undeclared: " + ", ".join(unlisted))
        fail("content_files does not match package files (" + "; ".join(details) + ")")
    for name, expected in declared.items():
        actual = hashlib.sha256(files[name]).hexdigest()
        if actual != expected:
            fail(f"SHA-256 mismatch for {name}")
    return pack_type


def check_payload(pack_type: str, manifest: dict[str, Any], files: dict[str, bytes]) -> None:
    json_files = {name: parse_json(data, name) for name, data in files.items() if name.endswith(".json")}
    permissions = set(manifest["permissions"])
    if pack_type == "skin":
        if permissions != {"theme:tokens"}:
            fail("skin packages may request only theme:tokens")
        payload = json_files.get("skin.json")
        if payload is None or payload.get("id") != manifest["id"]:
            fail("skin package needs skin.json with an id matching the manifest")
        exact_fields(payload, {"schema_version", "id", "title", "tokens", "typography", "assets"}, "skin payload")
        if type(payload["schema_version"]) is not int or payload["schema_version"] != 1 or not isinstance(payload["title"], str) or not payload["title"]:
            fail("skin payload metadata is invalid")
        if payload.get("assets") != []:
            fail("reference skin assets must be empty; imported assets are not enabled")
        tokens = payload.get("tokens")
        if not isinstance(tokens, dict) or not tokens:
            fail("skin tokens must be a non-empty object")
        if tokens.keys() - {"background", "panel", "accent", "foreground", "muted", "warning", "danger", "focus"}:
            fail("skin contains an unsupported design token")
        if any(not isinstance(value, str) or not COLOR.fullmatch(value) for value in tokens.values()):
            fail("skin tokens must use literal #RRGGBB colors")
        typography = payload["typography"]
        if not isinstance(typography, dict):
            fail("skin typography must be an object")
        exact_fields(typography, {"scale", "font_family"}, "skin typography")
        if not isinstance(typography["scale"], str) or not isinstance(typography["font_family"], str) or typography["scale"] not in {"compact", "comfortable", "large"} or typography["font_family"] != "system-ui":
            fail("skin typography values are not in the supported token set")
    elif pack_type == "app-tool":
        if "ui:declarative" not in permissions or any(not value.startswith(("ui:declarative", "action:")) for value in permissions):
            fail("app-tool packages may request only ui:declarative and declared typed actions")
        payload = json_files.get("app.json")
        if payload is None or payload.get("id") != manifest["id"]:
            fail("app-tool package needs app.json with an id matching the manifest")
        exact_fields(payload, {"schema_version", "id", "title", "description", "screens", "actions"}, "app payload")
        if type(payload["schema_version"]) is not int or payload["schema_version"] != 1 or not isinstance(payload["screens"], list) or not payload["screens"]:
            fail("app payload metadata is invalid")
        if len(payload["screens"]) > 32:
            fail("app payload exceeds the 32-screen limit")
        actions = payload.get("actions")
        if not isinstance(actions, list) or not actions or any(not isinstance(a, str) or not re.fullmatch(r"[a-z][a-z0-9_.-]{1,63}", a) for a in actions):
            fail("app-tool actions must be non-empty local typed action IDs")
        granted_actions = {value.removeprefix("action:") for value in manifest["permissions"] if value.startswith("action:")}
        if set(actions) != granted_actions:
            fail("app-tool action permissions must exactly match the declared typed actions")
        for screen in payload["screens"]:
            if not isinstance(screen, dict):
                fail("app screens must be objects")
            exact_fields(screen, {"id", "title", "components"}, "app screen")
            if not isinstance(screen["components"], list):
                fail("screen components must be arrays")
            if len(screen["components"]) > 64:
                fail("screen exceeds the 64-component limit")
            for component in screen["components"]:
                if not isinstance(component, dict) or not isinstance(component.get("type"), str) or component.get("type") not in {"text", "record-list", "action-button"}:
                    fail("app component type is unsupported")
                component_type = component["type"]
                fields = {"id", "type", "text"} if component_type == "text" else {"id", "type", "action"} if component_type == "record-list" else {"id", "type", "label", "action"}
                exact_fields(component, fields, "app component")
                if "action" in component and component["action"] not in actions:
                    fail("app component calls an undeclared typed action")
    elif pack_type == "alternate-handler":
        if permissions != {"handler:profile-memory", "handler:authored-rules"}:
            fail("alternate handlers may request only profile-memory and authored-rules capabilities")
        payload = json_files.get("handler.json")
        if payload is None or payload.get("id") != manifest["id"]:
            fail("alternate-handler package needs handler.json with a matching id")
        exact_fields(payload, {"schema_version", "id", "name", "summary", "compatibility", "persona", "knowledge_policy", "memory", "rules", "executable"}, "handler payload")
        if type(payload["schema_version"]) is not int or payload["schema_version"] != 1 or not isinstance(payload["rules"], list):
            fail("handler payload metadata is invalid")
        if len(payload["rules"]) > 128:
            fail("handler payload exceeds the 128-rule limit")
        if payload.get("executable") is not False:
            fail("handler payload must explicitly set executable to false")
        policy = payload.get("knowledge_policy")
        for field in ("compatibility", "persona", "knowledge_policy"):
            if not isinstance(payload.get(field), dict):
                fail(f"handler {field} must be an object")
        exact_fields(payload["compatibility"], {"scope", "canonical_marlowe"}, "handler compatibility")
        exact_fields(payload["persona"], {"voice", "limits"}, "handler persona")
        exact_fields(policy, {"source", "require_observed_source_for_case_facts", "spoiler_boundary"}, "handler knowledge policy")
        if not isinstance(policy, dict) or policy.get("source") != "observed-records-and-authored-events-only" or policy.get("require_observed_source_for_case_facts") is not True:
            fail("handler must enforce observed-record knowledge boundaries")
        if payload.get("compatibility", {}).get("canonical_marlowe") != "unchanged":
            fail("handler pack must preserve canonical Marlowe")
        for rule in payload["rules"]:
            if not isinstance(rule, dict):
                fail("handler rules must be objects")
            exact_fields(rule, {"id", "event", "reply"}, "handler rule")
            if not all(isinstance(rule[k], str) and rule[k] for k in ("id", "event", "reply")):
                fail("handler rule fields must be non-empty text")
    elif pack_type == "campaign":
        if permissions != {"campaign-content"}:
            fail("campaign packages may request only campaign-content")
        payload = json_files.get("campaign.json")
        if payload is None:
            fail("campaign package needs campaign.json")
        exact_fields(payload, {"schema_version", "campaign_id", "title", "description", "start_mission", "missions", "edges", "endings"}, "campaign payload")
        if type(payload["schema_version"]) is not int or payload["schema_version"] != 1 or not isinstance(payload["edges"], list):
            fail("campaign payload metadata is invalid")
        if len(payload["edges"]) > 512:
            fail("campaign exceeds the 512-edge limit")
        missions = payload.get("missions")
        if not isinstance(missions, list) or not missions:
            fail("campaign must declare at least one mission")
        if len(missions) > 128:
            fail("campaign exceeds the 128-mission limit")
        by_id: dict[str, dict[str, Any]] = {}
        for mission in missions:
            if not isinstance(mission, dict) or not isinstance(mission.get("id"), str) or mission["id"] in by_id:
                fail("campaign mission IDs must be unique strings")
            exact_fields(mission, {"id", "title", "act", "location", "requires", "objective", "sources", "routes", "outcomes"}, "campaign mission")
            if not isinstance(mission["outcomes"], list) or not mission["outcomes"]:
                fail(f"mission {mission['id']} needs outcomes")
            by_id[mission["id"]] = mission
            if type(mission["act"]) is not int or mission["act"] < 1:
                fail(f"mission {mission['id']} needs a positive integer act")
            if not isinstance(mission["requires"], list) or any(not isinstance(value, str) for value in mission["requires"]):
                fail(f"mission {mission['id']} requires must be a list of mission IDs")
            sources = mission.get("sources")
            if not isinstance(sources, list) or not sources:
                fail(f"mission {mission['id']} needs sources")
            source_ids = set()
            for source in sources:
                if not isinstance(source, dict) or not isinstance(source.get("id"), str) or source.get("id") in source_ids:
                    fail(f"mission {mission['id']} has invalid or duplicate source IDs")
                exact_fields(source, {"id", "origin", "path"}, "campaign source")
                if not isinstance(source["origin"], str) or not source["origin"]:
                    fail(f"mission {mission['id']} source needs a non-empty origin")
                source_ids.add(source.get("id"))
                source_path = source.get("path")
                if not isinstance(source_path, str) or source_path not in files:
                    fail(f"mission {mission['id']} references undeclared source {source_path!r}")
            routes = mission.get("routes")
            if not isinstance(routes, list) or not routes:
                fail(f"mission {mission['id']} needs at least one evidence route")
            for route in routes:
                if not isinstance(route, list) or len(route) < 2 or any(not isinstance(source_id, str) for source_id in route) or len(set(route)) != len(route) or not set(route).issubset(source_ids):
                    fail(f"mission {mission['id']} has a route referencing unknown sources")
                origins = {source["origin"] for source in sources if source["id"] in route}
                if len(origins) != len(route):
                    fail(f"mission {mission['id']} route does not use independent source origins")
            outcomes = mission["outcomes"]
            if any(not isinstance(value, str) or not value for value in outcomes) or len(set(outcomes)) != len(outcomes):
                fail(f"mission {mission['id']} outcomes must be unique non-empty strings")
        if payload.get("campaign_id") != manifest["id"] or payload.get("start_mission") not in by_id:
            fail("campaign ID or start_mission does not match declared missions")
        prerequisites: dict[str, list[str]] = {}
        for mission in missions:
            if any(required not in by_id or required == mission["id"] for required in mission["requires"]):
                fail(f"mission {mission['id']} requires an unknown or itself")
            prerequisites[mission["id"]] = mission["requires"]
        prereq_visiting: set[str] = set()
        prereq_visited: set[str] = set()

        def visit_prerequisites(node: str) -> None:
            if node in prereq_visiting:
                fail("campaign prerequisites contain a cycle")
            if node in prereq_visited:
                return
            prereq_visiting.add(node)
            for requirement in prerequisites[node]:
                visit_prerequisites(requirement)
            prereq_visiting.remove(node)
            prereq_visited.add(node)

        for mission_id in by_id:
            visit_prerequisites(mission_id)
        graph: dict[str, list[str]] = {mission_id: [] for mission_id in by_id}
        for edge in payload.get("edges", []):
            if not isinstance(edge, dict):
                fail("campaign edges must be objects")
            exact_fields(edge, {"from", "to", "when"}, "campaign edge")
            if not isinstance(edge.get("from"), str) or not isinstance(edge.get("to"), str) or edge.get("from") not in by_id or edge.get("to") not in by_id:
                fail("campaign edge references an unknown mission")
            allowed = by_id[edge["from"]].get("outcomes", [])
            if edge.get("when") not in allowed:
                fail("campaign edge condition is not an outcome of its source mission")
            graph[edge["from"]].append(edge["to"])
        endings = payload.get("endings")
        if not isinstance(endings, list) or not endings or any(not isinstance(ending, str) or ending not in by_id for ending in endings) or len(set(endings)) != len(endings):
            fail("campaign endings must reference declared missions")
        terminal_nodes = {mission_id for mission_id, targets in graph.items() if not targets}
        if terminal_nodes != set(endings):
            fail("campaign endings must list exactly the terminal missions")
        start = payload["start_mission"]
        reachable: set[str] = set()
        pending = [start]
        while pending:
            current = pending.pop()
            if current in reachable:
                continue
            reachable.add(current)
            pending.extend(graph[current])
        if reachable != by_id.keys() or not set(endings).issubset(reachable):
            fail("campaign graph has missions or endings unreachable from start_mission")
        for mission_id, requirements in prerequisites.items():
            for requirement in requirements:
                # A path from prerequisite to mission is not enough: another
                # branch might bypass it and softlock the gated mission. The
                # prerequisite must dominate the mission from the start.
                pending_without_requirement = [start] if start != requirement else []
                reachable_without_requirement: set[str] = set()
                while pending_without_requirement:
                    current = pending_without_requirement.pop()
                    if current == requirement or current in reachable_without_requirement:
                        continue
                    reachable_without_requirement.add(current)
                    pending_without_requirement.extend(graph[current])
                if mission_id in reachable_without_requirement:
                    fail(f"mission {mission_id} can be reached without prerequisite {requirement}")
        for mission_id, mission in by_id.items():
            if mission_id not in endings:
                outgoing_conditions = {edge["when"] for edge in payload["edges"] if edge["from"] == mission_id}
                if outgoing_conditions != set(mission["outcomes"]):
                    fail(f"mission {mission_id} must route every outcome to another mission")
        visiting: set[str] = set()
        visited: set[str] = set()

        def visit(node: str) -> None:
            if node in visiting:
                fail("campaign graph contains a cycle")
            if node in visited:
                return
            visiting.add(node)
            for child in graph[node]:
                visit(child)
            visiting.remove(node)
            visited.add(node)

        for mission_id in by_id:
            visit(mission_id)
    for name, data in files.items():
        if b"http://" in data.lower() or b"https://" in data.lower():
            fail(f"external URLs are not permitted in reference payloads: {name}")


def validate(path: Path, api_version: int) -> tuple[str, str]:
    if path.is_dir():
        manifest_path = path / "manifest.json"
        if not manifest_path.is_file() or manifest_path.is_symlink():
            fail("source package directory needs a regular root manifest.json")
        if manifest_path.stat().st_size > MAX_FILE_BYTES:
            fail(f"manifest exceeds {MAX_FILE_BYTES} bytes")
        manifest_bytes = manifest_path.read_bytes()
        files = read_directory(path)
    else:
        manifest_bytes, files = read_archive(path)
    manifest = parse_json(manifest_bytes, "manifest.json")
    try:
        pack_type = check_manifest(manifest, files, api_version)
        check_payload(pack_type, manifest, files)
    except (AttributeError, KeyError, TypeError) as exc:
        fail(f"invalid package field type or shape: {exc}")
    return manifest["id"], pack_type


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("packages", nargs="+", type=Path, help="source pack directories or .cypherpack ZIP files")
    parser.add_argument("--api", type=int, default=1, help="local content API version (default: 1)")
    args = parser.parse_args()
    if args.api < 1:
        parser.error("--api must be at least 1")
    failed = False
    for path in args.packages:
        try:
            package_id, pack_type = validate(path, args.api)
            print(f"VALID {package_id} [{pack_type}] — {path}")
        except (OSError, ValidationError, zipfile.BadZipFile) as exc:
            failed = True
            print(f"INVALID {path}: {exc}", file=sys.stderr)
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
