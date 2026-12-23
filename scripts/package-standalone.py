"""Package the verified native builds from the directory in argv[1]."""
from pathlib import Path
import gzip
import hashlib
import json
import sys
import zipfile

source, dest = map(Path, sys.argv[1:])
manifest = json.loads(Path("builds.json").read_text())
dest.mkdir(exist_ok=True, parents=True)
checksums = []
for osname in ("darwin", "linux", "windows"):
    for arch in ("amd64", "arm64"):
        key = f"{osname}-{arch}"
        compressed = (source / (key + ".gz")).read_bytes()
        if hashlib.sha256(compressed).hexdigest() != manifest["sha256"][key]:
            raise SystemExit(f"Checksum mismatch: {key}")
        binary = gzip.decompress(compressed)
        if osname == "windows":
            asset = dest / f"agent-wrapped-windows-{arch}.exe"
            asset.write_bytes(binary)
        else:
            platform = "macos" if osname == "darwin" else "linux"
            asset = dest / f"agent-wrapped-{platform}-{arch}.zip"
            name = "Agent-Wrapped.command" if osname == "darwin" else "agent-wrapped"
            with zipfile.ZipFile(asset, "w") as archive:
                item = zipfile.ZipInfo(name)
                item.create_system = 3
                item.external_attr = 0o100755 << 16
                archive.writestr(item, binary, compress_type=zipfile.ZIP_DEFLATED)
                archive.writestr("LICENSE", Path("LICENSE").read_bytes())
            with zipfile.ZipFile(asset) as archive:
                if archive.read(name) != binary:
                    raise SystemExit("Archive check failed")
        checksums.append(f"{hashlib.sha256(asset.read_bytes()).hexdigest()}  {asset.name}")
(dest / "SHA256SUMS.txt").write_text("\n".join(checksums) + "\n")
