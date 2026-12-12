#!/usr/bin/env python3
"""Build-time native dependency inventory; never imported by the game runtime."""
import argparse
import hashlib
import json
import pathlib
import re
import shutil
import subprocess
import sys

def go(*args):
    return subprocess.check_output(["go", *args], text=True, encoding="utf-8")

def objects(text):
    decoder = json.JSONDecoder()
    pos = 0
    while pos < len(text):
        while pos < len(text) and text[pos].isspace():
            pos += 1
        if pos == len(text):
            break
        value, pos = decoder.raw_decode(text, pos)
        yield value

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def evidence_files(root):
    if not root.is_dir():
        return []
    return sorted(p for p in root.iterdir()
                  if p.is_file() and not p.is_symlink()
                  and re.match(r"^(licen[cs]e|copying|notice|copyright|unlicense|authors)(?:$|[._-])",
                               p.name, re.IGNORECASE))

def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--out", required=True, type=pathlib.Path)
    parser.add_argument("--binary", required=True, type=pathlib.Path)
    args = parser.parse_args()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    subprocess.run(["go", "mod", "verify"], check=True)
    modules = list(objects(go("list", "-m", "-json", "all")))
    records = []
    for m in sorted(modules, key=lambda x: (x["Path"], x.get("Version", ""))):
        actual = m.get("Replace", m)
        name = actual["Path"]
        version = actual.get("Version", "")
        local = m.get("Main", False) or (not version and "Replace" in m)
        record = {"module": m["Path"], "version": m.get("Version", ""),
                  "resolved_module": name, "resolved_version": version,
                  "module_sum": actual.get("Sum", ""), "go_mod_sum": actual.get("GoModSum", ""),
                  "local_project": local, "notices": []}
        if not local:
            directory = actual.get("Dir")
            if not directory or not record["module_sum"]:
                raise RuntimeError("unresolved or unverified module: " + name)
            root = pathlib.Path(directory)
            key = hashlib.sha256((name + "@" + version).encode()).hexdigest()[:20]
            for p in evidence_files(root):
                target = out / "notices" / key / p.name
                target.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(p, target)
                record["notices"].append({"file": target.relative_to(out).as_posix(), "sha256": sha(target)})
            record["review_required"] = not bool(record["notices"])
        records.append(record)
    goroot = pathlib.Path(go("env", "GOROOT").strip())
    go_notices = []
    for p in evidence_files(goroot):
        dest = out / "notices" / "go-toolchain" / p.name
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(p, dest)
        go_notices.append({"file": dest.relative_to(out).as_posix(), "sha256": sha(dest)})
    for name in ("go.mod", "go.sum"):
        shutil.copyfile(name, out / name)
    binary = args.binary.resolve()
    build = go("version", "-m", str(binary))
    (out / "binary-build-info.txt").write_text(build, encoding="utf-8")
    info = {"schema": 1, "go_version": go("version").strip(),
            "target": json.loads(go("env", "-json", "GOOS", "GOARCH", "CGO_ENABLED")),
            "binary": {"name": binary.name, "sha256": sha(binary)},
            "go_mod_sha256": sha(out / "go.mod"), "go_sum_sha256": sha(out / "go.sum"),
            "modules": records, "go_notices": go_notices,
            "system_components_review_required": ["Linux GTK/WebKitGTK", "Windows WebView2", "macOS WebKit"],
            "scope": "Development build evidence only; notice collection is not legal clearance."}
    (out / "inventory.json").write_text(json.dumps(info, indent=2) + "\n", encoding="utf-8")
    print("CYPHER_NATIVE_DEPENDENCY_INVENTORY_OK", len(records), "modules;",
          sum(bool(m.get("review_required")) for m in records), "without root notices")
    # Public dependency metadata only; commit these exact resolved lock inputs.
    print("CYPHER_GO_MOD_BEGIN")
    print((out / "go.mod").read_text(encoding="utf-8"), end="")
    print("CYPHER_GO_MOD_END")
    print("CYPHER_GO_SUM_BEGIN")
    print((out / "go.sum").read_text(encoding="utf-8"), end="")
    print("CYPHER_GO_SUM_END")

if __name__ == "__main__":
    main()
