"""Mirror only the pinned public installers during the Pages build."""
import hashlib
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

TAG = "v1.2.1"
PREFIX = "jpop-live-calendar"
CHECKSUMS = "SHA256SUMS.txt"
SUMS_SHA256 = "e5182f1006cdd9f8489ccad467fdb203e1a473e5c19058bb43df1cd136c1cc25"
MAX_FILE = 25 * 1024 * 1024  # Cloudflare Pages per-file limit


def fetch(url, limit):
    # A file lets curl truncate interrupted downloads before retrying.
    with TemporaryDirectory() as tmp:
        out = Path(tmp) / "asset"
        subprocess.run([
            "curl", "-q", "-fsSL", "--proto", "=https", "--retry", "3",
            "--connect-timeout", "15", "--max-time", "180", "--max-filesize", str(limit),
            "-o", str(out), url,
        ], check=True)
        return out.read_bytes()


def stage(site, repo):
    base = f"https://github.com/{repo}/releases/download/{TAG}/"
    sums = fetch(base + CHECKSUMS, 64 * 1024)
    if hashlib.sha256(sums).hexdigest() != SUMS_SHA256:
        raise ValueError(f"unexpected {CHECKSUMS} for {TAG}")
    hashes = {name: digest for digest, name in
              (line.split() for line in sums.decode().splitlines())}
    version = TAG.removeprefix("v")
    names = (f"{PREFIX}-darwin-arm64-{version}.dmg",
             f"{PREFIX}-windows-amd64-{version}-setup.exe",
             f"{PREFIX}-windows-amd64-{version}.exe")
    files = {CHECKSUMS: sums}
    for name in names:
        data = fetch(base + name, MAX_FILE)
        if len(data) > MAX_FILE or hashlib.sha256(data).hexdigest() != hashes[name]:
            raise ValueError(f"size or checksum mismatch for {name}")
        files[name] = data

    # Failing the build leaves the previous deployment intact.
    dest = site / "downloads" / TAG
    dest.mkdir(parents=True, exist_ok=True)
    for name, data in files.items():
        (dest / name).write_bytes(data)
    print(f"site: verified and staged {len(names)} installers for {TAG}")
    return files


if __name__ == "__main__":
    stage(Path("_site"), sys.argv[1])
