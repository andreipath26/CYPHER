#!/usr/bin/env python3
"""Build a deterministic, validated .cypherpack archive from a source folder."""

from __future__ import annotations

import argparse
import os
import sys
import tempfile
import zipfile
from pathlib import Path

from validate_cypherpack import ValidationError, read_directory, validate


def build(source: Path, output: Path, *, force: bool = False) -> tuple[str, str]:
	if not source.is_dir():
		raise ValidationError("source must be a package directory")
	source = source.resolve(strict=True)
	output = output.expanduser()
	if output.is_symlink():
		raise ValidationError("output symlinks are not permitted")
	output = output.resolve()
	if output.suffix != ".cypherpack":
		raise ValidationError("output filename must end with .cypherpack")
	try:
		output.relative_to(source)
	except ValueError:
		pass
	else:
		raise ValidationError("output must be outside the source package directory")
	if not output.parent.is_dir():
		raise ValidationError("output directory does not exist")
	if output.exists() and not force:
		raise ValidationError("output already exists; pass --force to replace it")

	package_id, package_type = validate(source, 1)
	files = read_directory(source)
	manifest = source / "manifest.json"
	if manifest.is_symlink() or not manifest.is_file():
		raise ValidationError("source package needs a regular root manifest.json")
	entries = {"manifest.json": manifest.read_bytes(), **files}
	temp_path: Path | None = None
	try:
		with tempfile.NamedTemporaryFile(prefix=".cypherpack-", suffix=".tmp", dir=output.parent, delete=False) as tmp:
			temp_path = Path(tmp.name)
		with zipfile.ZipFile(temp_path, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9, strict_timestamps=True) as archive:
			for name, data in sorted(entries.items()):
				info = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
				info.create_system = 3
				info.external_attr = (0o100644 << 16)
				info.compress_type = zipfile.ZIP_DEFLATED
				archive.writestr(info, data, compress_type=zipfile.ZIP_DEFLATED, compresslevel=9)
		validate(temp_path, 1)
		if output.exists() and not force:
			raise ValidationError("output appeared during packaging; refusing to replace it")
		os.replace(temp_path, output)
		temp_path = None
		return package_id, package_type
	finally:
		if temp_path is not None:
			temp_path.unlink(missing_ok=True)


def main() -> int:
	parser = argparse.ArgumentParser(description=__doc__)
	parser.add_argument("source", type=Path, help="validated source package directory")
	parser.add_argument("output", type=Path, help="destination .cypherpack archive")
	parser.add_argument("--force", action="store_true", help="replace an existing output archive")
	args = parser.parse_args()
	try:
		package_id, package_type = build(args.source, args.output, force=args.force)
	except (OSError, ValidationError, zipfile.BadZipFile) as exc:
		print(f"INVALID: {exc}", file=sys.stderr)
		return 1
	print(f"PACKAGED {package_id} [{package_type}] -> {args.output}")
	return 0


if __name__ == "__main__":
	raise SystemExit(main())
