#!/usr/bin/env bash
# Builds the website into _site/ with live data: syncs the official sources
# of config/sources.yaml once and writes _site/data/events.json.
# Cloudflare Pages: build command `bash scripts/build-site.sh`, output `_site`.
set -euo pipefail
cd "$(dirname "$0")/.."
# --static stages the public files offline, without a sync or download mirror.
case "${1:-}" in
    ""|--static) ;;
    *) echo "usage: scripts/build-site.sh [--static]" >&2; exit 2 ;;
esac
rm -rf _site
mkdir -p _site/data

# A local build may contain drafts and ignored files. Publish explicit inputs
# only, even when the build runs outside a Git checkout.
for src in \
    docs/{_headers,_routes.json,index.html,download.html,apple-touch-icon.png,favicon.png,favicon.svg} \
    docs/{site,kubai}.css docs/{site,badges,download,film,releases,share-ticket}.js \
    docs/art/{Uniguri-Cheer.webp,Uniguri-Curious.webp,sticker-poster.jpg} \
    docs/art/{qr-macos,qr-windows}.png \
    docs/badges/{commit,language,license,pr,robots,tag}.png \
    docs/features/motion.css \
    {assets/features,docs/features/motion}/{Artists,Calendar,DataStatus,MapJapan,SettingsNav,SourceInfo,SourceSite,Synced,Time,UpdateLog}.svg \
    docs/fonts/{Geist-OFL.txt,GeistMono.ttf} \
    assets/screenshots/{zh,ja,en}/{artists-live,inspector,map,month-live,sources}.png \
    assets/credits/{awesome-mygo,dataofjapan,deezer,fan-pages,gsi,jelly,kubai,mygo,sony-mark}.png \
    assets/credits/{github,go,vercel,x}.svg assets/credits/zutomayo.jpg \
    docs/video/LiveDoki-1080p-60fps.mp4 \
    internal/views/headings/{artists-mini-vinyls,map-atlas,map-back,map-paw-r,map-plane,map-reader}.png \
    resources/PPEditorialNew-Ultrabold.otf \
    resources/licenses/{Jelly,Kubai,Kubai-MyGo,Kubai-third-party}.txt
do
    [[ -f "$src" && ! -L "$src" ]] || { echo "site: invalid public asset: $src" >&2; exit 1; }
    case "$src" in
        internal/views/headings/*) dest="_site/art/${src##*/}" ;;
        resources/licenses/Jelly.txt) dest="_site/features/LICENSE.txt" ;;
        resources/licenses/*) dest="_site/badges/${src##*/}" ;;
        resources/*) dest="_site/fonts/${src##*/}" ;;
        *) dest="_site/${src#docs/}" ;;
    esac
    mkdir -p "${dest%/*}"
    cp "$src" "$dest"
done
# Source CSS resolves from docs/ for file previews. Publish relative URLs
# pointing into the self-contained site, without copying the source trees.
perl -pi -e 's{url\("\.\./internal/views/headings/}{url("art/}g; s{url\("\.\./assets/}{url("assets/}g' _site/index.html
perl -pi -e 's{url\("\.\./resources/}{url("fonts/}g' _site/site.css
if [[ "${1:-}" == --static ]]; then
    echo "site: staged offline assets in _site/"
    exit 0
fi
go run ./cmd/export -o _site/data/events.json -cache .cache/cache.json

# The stickers of the page are drawn from BUILD: this commit, and the share of
# Go the GitHub API reports for the repository. A visitor whose network cannot
# reach api.github.com keeps them; one who can gets the numbers of that moment.
# Without the stamp a sticker would still say "yesterday" a fortnight later.
stamp=$(git log -1 --format=%cI 2>/dev/null || true)
repo="Lonely0710/live-doki-app"
# The release history follows GitHub independently of the download mirror.
if ! node scripts/snapshot-releases.cjs "$repo" _site/index.html; then
    echo "site: no release snapshot, using the browser refresh"
fi
# Pages mirrors the latest authenticated release. Local site builds can opt in explicitly.
if [[ "${LIVEDOKI_MIRROR_RELEASE:-${CF_PAGES:-0}}" == 1 ]]; then
    python3 scripts/mirror-downloads.py "$repo"
fi
share=$(curl -fsS --max-time 10 "https://api.github.com/repos/$repo/languages" 2>/dev/null |
	tr -d ' \n' | tr ',' '\n' | awk -F: '{ n = $2 + 0; total += n; if ($1 ~ /"Go"/) go = n }
		END { if (total > 0 && go > 0) printf "%.1f", 100*go/total }' || true)
if [ -n "$stamp" ] && [ -n "$share" ]; then
	perl -0pi -e "s/const BUILD = \{commit:'[^']*', go:[0-9.]+\}/const BUILD = {commit:'$stamp', go:$share}/" _site/index.html
	echo "site: stamped $stamp, go $share%"
else
	echo "site: kept the page's own stamp (no git or no GitHub API)"
fi

echo "site: $(du -sh _site | cut -f1) in _site/"
