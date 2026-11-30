#!/usr/bin/env python3
"""Stage prepared iOS assets before signing; verify every asset in the final IPA."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import zipfile


SPEC = importlib.util.spec_from_file_location("add_assets", Path(__file__).with_name("add-assets.py"))
ASSETS = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(ASSETS)


def sha256(stream):
    """Hash a file without loading a large carrier into memory."""
    return hashlib.file_digest(stream, "sha256").hexdigest()


def stage(local, app, manifest):
    """Copy only the two asset roots and record hashes of the prepared inputs."""
    directories = ASSETS.source_dirs(local)
    # Successful assetc preparation writes this stamp only after recording carrier results.
    stamp = json.loads((local / ASSETS.COMPILED / "prepared.json").read_text())
    if not stamp.get("carriers"):
        raise ASSETS.AssetError("asset preparation stamp has no carriers; run make assets")
    source = json.loads(ASSETS.VANILLA_SOURCE.read_text())
    files = {}
    for relative in directories:
        for path in sorted((local / relative).rglob("*")):
            if not path.is_file():
                continue
            if path.is_symlink():
                raise ASSETS.AssetError(f"asset symlinks are not allowed: {path}")
            name = f"{ASSETS.resource_dir()}/{path.relative_to(local).as_posix()}"
            destination = app / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            with path.open("rb") as stream:
                digest = sha256(stream)
            shutil.copyfile(path, destination)
            files[name] = {"sha256": digest, "bytes": path.stat().st_size}
    manifest.write_text(json.dumps({
        "schema": 1,
        "source_tag": source["tag"],
        "source_sha256": source["sha256"],
        "files": files,
    }, indent=2) + "\n")
    print(f"Staged {len(files)} asset files before signing")


def verify(ipa, manifest):
    """Fail before artifact upload if an asset is absent, truncated or changed in the IPA."""
    inventory = json.loads(manifest.read_text())
    files = inventory["files"]
    if not files:
        raise ASSETS.AssetError("empty asset inventory")
    with zipfile.ZipFile(ipa) as archive:
        prefix = ASSETS.app_dir(archive.namelist())
        for name, expected in files.items():
            info = archive.getinfo(prefix + name)
            if info.file_size != expected["bytes"]:
                raise ASSETS.AssetError(f"asset size mismatch: {name}")
            with archive.open(info) as stream:
                if sha256(stream) != expected["sha256"]:
                    raise ASSETS.AssetError(f"asset checksum mismatch: {name}")
    print(f"Verified all {len(files)} bundled asset files in {ipa.name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    staging = commands.add_parser("stage")
    staging.add_argument("--local", type=Path, required=True)
    staging.add_argument("--app", type=Path, required=True)
    staging.add_argument("--manifest", type=Path, required=True)
    checking = commands.add_parser("verify")
    checking.add_argument("--ipa", type=Path, required=True)
    checking.add_argument("--manifest", type=Path, required=True)
    args = vars(parser.parse_args())
    command = args.pop("command")
    (stage if command == "stage" else verify)(**args)


if __name__ == "__main__":
    main()
