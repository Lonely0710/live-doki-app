"""Stage the latest public release only after authenticating its checksum list."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import sys
from tempfile import TemporaryDirectory

CHECKSUMS = "SHA256SUMS.txt"
# The last release before signed checksum lists. Never trust a different
# unsigned list, even if a release uses the same tag or filenames.
LEGACY_SUMS = "e5182f1006cdd9f8489ccad467fdb203e1a473e5c19058bb43df1cd136c1cc25"
MAX_FILE = 25 * 1024 * 1024
TARGETS = ("darwin-arm64", "windows-amd64")


def fetch(url, limit):
    with TemporaryDirectory() as tmp:
        out = Path(tmp) / "asset"
        subprocess.run([
            "curl", "-q", "-fsSL", "--proto", "=https", "--retry", "3",
            "--connect-timeout", "15", "--max-time", "180", "--max-filesize", str(limit),
            "-o", str(out), url,
        ], check=True)
        return out.read_bytes()


def stage(site, repo):
    root = f"https://github.com/{repo}/releases/"
    sums = fetch(root + "latest/download/" + CHECKSUMS, 64 * 1024)
    legacy = hashlib.sha256(sums).hexdigest() == LEGACY_SUMS
    if legacy:
        version, prefix = "1.2.1", "jpop-live-calendar"
    else:
        # Resolve latest once. All remaining downloads must use the same tag.
        versions = re.findall(rb"  livedoki-darwin-arm64-(\d+\.\d+\.\d+)\.dmg$", sums, re.M)
        if len(versions) != 1:
            raise ValueError("missing or ambiguous stable release")
        version, prefix = versions[0].decode(), "livedoki"
    tag = "v" + version
    base = root + "download/" + tag + "/"
    files = {CHECKSUMS: sums}
    if not legacy:
        sig = CHECKSUMS + ".sig"
        files[sig] = fetch(base + sig, 1024)
        with TemporaryDirectory() as tmp:
            for name, data in files.items():
                (Path(tmp) / name).write_bytes(data)
            subprocess.run(["go", "run", "./cmd/releasecheck", tmp], check=True)

    hashes = {}
    for line in sums.decode().splitlines():
        digest, name = line.split()
        if not re.fullmatch(r"[a-zA-Z0-9][a-zA-Z0-9._-]+", name) or name in hashes:
            raise ValueError(f"invalid release asset: {name}")
        hashes[name] = digest

    def verified(name, limit=MAX_FILE):
        expected = hashes[name]
        data = fetch(base + name, limit)
        if len(data) > limit or hashlib.sha256(data).hexdigest() != expected:
            raise ValueError(f"size or checksum mismatch for {name}")
        return data

    names = [f"{prefix}-darwin-arm64-{version}.dmg",
             f"{prefix}-windows-amd64-{version}-setup.exe",
             f"{prefix}-windows-amd64-{version}.exe"]
    for name in names:
        files[name] = verified(name)

    manifests = {}
    for target in TARGETS:
        name = f"update-{target}.json"
        manifests[name] = verified(name, 1 << 20)
        meta = json.loads(manifests[name])
        if meta["version"] != version:
            raise ValueError(f"version mismatch for {name}")
        for asset in [meta, *meta.get("deltas", [])]:
            # Oversized updates remain available at their original GitHub URL.
            if asset["size"] > MAX_FILE:
                continue
            filename = asset["url"].rsplit("/", 1)[-1]
            if not filename.endswith((f"-{target}.tar.gz", f"-{target}.delta")):
                raise ValueError(f"wrong target for {filename}")
            data = verified(filename)
            if len(data) != asset["size"]:
                raise ValueError(f"size mismatch for {filename}")
            files[filename] = data

    guide = site / "download.html"
    markup = guide.read_text(encoding="utf-8")
    marker = '<script type="application/json" id="mirror">null</script>'
    if markup.count(marker) != 1:
        raise ValueError("missing download metadata slot")
    payload = json.dumps({
        "tag_name": tag,
        "assets": [{"name": name, "size": len(files[name])} for name in [CHECKSUMS, *names]],
    })
    # Keep MyGo manifests byte-identical to GitHub, including their origin URLs.
    for dest, items in [(site / "downloads" / tag, files), (site / "updates", manifests)]:
        dest.mkdir(parents=True, exist_ok=True)
        for name, data in items.items():
            (dest / name).write_bytes(data)
    guide.write_text(markup.replace(marker, marker.replace("null", payload)), encoding="utf-8")
    print(f"site: staged {len(names)} installers and {len(manifests)} update feeds for {tag}")


if __name__ == "__main__":
    stage(Path("_site"), sys.argv[1])
