#!/usr/bin/env bash
# Build the app and collect what ships, per version, in one place:
#
#   build/release/<version>/
#     livedoki-<goos>-<goarch>-<version>.<ext>
#     update-<platform>.json, signed archives and optional deltas
#     SHA256SUMS.txt, SHA256SUMS.txt.sig
#
# Everything else under build/ is an intermediate: the builds mygo and this
# script make are removed once the packages are in the release folder.
#
# usage: scripts/package.sh [platform|all|clean]
#   scripts/package.sh                     # the host platform
#   scripts/package.sh all                 # macOS + Windows in one go
#   scripts/package.sh darwin/arm64
#   scripts/package.sh darwin/universal
#   scripts/package.sh windows/amd64
#   scripts/package.sh clean               # drop intermediates, keep release/
#
# The version comes from mygo.json.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

usage() {
  echo "usage: $0 [goos/goarch|all|clean] (for example windows/amd64)" >&2
  exit 2
}

version=$(sed -n 's/^[[:space:]]*"version"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' mygo.json | head -n 1)
if [[ -z "$version" ]]; then
  echo "package: cannot read version from mygo.json" >&2
  exit 1
fi

final="build/release/$version"
stage=""
signed=0

# Use the CI secret first, then the MyGo keygen location. Keep the key out
# of command arguments, the repository and unrelated packaging processes.
prepare_release() {
  local key_dir
  case "$1" in
    darwin/*|windows/*|all)
      signed=1
      signing_key=${MYGO_UPDATER_PRIVATE_KEY:-}
      unset MYGO_UPDATER_PRIVATE_KEY
      if [[ -z "$signing_key" ]]; then
        key_dir="${XDG_CONFIG_HOME:-$HOME/.config}/mygo/update-keys"
        if [[ "$(uname -s)" == Darwin ]]; then
          key_dir="$HOME/Library/Application Support/mygo/update-keys"
        fi
        local key_file="${MYGO_UPDATER_KEY_FILE:-$key_dir/mygo-update.key}"
        if [[ ! -s "$key_file" ]]; then
          echo "package: missing update signing key at $key_file; set MYGO_UPDATER_PRIVATE_KEY or MYGO_UPDATER_KEY_FILE" >&2
          exit 1
        fi
        signing_key=$(cat "$key_file")
      fi
      ;;
  esac
  mkdir -p build/release
  stage=$(mktemp -d build/.staging-release.XXXXXX)
  release="$stage/new"
  mkdir "$release"
  # Until both signatures and checksums are ready, the previous release
  # remains untouched. Keep other platforms on a single-platform rebuild.
  if [[ -d "$final" && ( "$1" != all || "$(uname -s)" != Darwin ) ]]; then
    cp -R "$final/." "$release/"
  fi
}

cleanup_stage() {
  [[ -n "$stage" ]] || return 0
  if [[ -d "$stage/previous" && ! -e "$final" ]]; then
    mv "$stage/previous" "$final" || return 1
  fi
  rm -rf "$stage"
}
trap cleanup_stage EXIT

# Whether this run put a package in the release folder; the checksums are
# written once every platform of the run is in.
count=0

# built_dirs collects the per-platform build directories of this run, which
# are intermediates once their packages are in the release folder.
built_dirs=()

# add_artifact counts a file this run produced.
add_artifact() {
  count=$((count + 1))
}

# human-readable size, for the summary
sizeof() {
  du -h "$1" | cut -f1 | tr -d ' '
}

# collect_updates copies the signed update files of a build, when it had
# MYGO_UPDATER_PRIVATE_KEY: the archive installed apps download, the deltas
# from earlier versions and the manifest that names them. Their names stay
# as mygo wrote them, because the manifest's URLs name the assets of the
# release, so they sit beside the installers under mygo's naming, not this
# script's.
collect_updates() {
  local built=$1 slug=$2 f name
  for f in "$built/livedoki-$version-$slug.tar.gz" "$built/update-$slug.json"; do
    if [[ ! -s "$f" ]]; then
      echo "package: missing signed update file $f" >&2
      exit 1
    fi
  done
  rm -f "$release"/livedoki-*-"$slug".tar.gz "$release"/livedoki-*-"$slug".delta
  for f in "$built/livedoki-$version-$slug.tar.gz" "$built"/livedoki-*-to-"$version-$slug".delta "$built/update-$slug.json"; do
    [[ -f "$f" ]] || continue
    name=$(basename "$f")
    cp "$f" "$release/$name"
    add_artifact
  done
}

# package_platform goos/goarch builds one platform and moves its artifact
# into the release folder.
package_platform() {
  local platform=$1 goos goarch slug base built
  goos=${platform%%/*}
  goarch=${platform#*/}
  slug="$goos-$goarch"
  base="livedoki-$slug-$version"
  built="build/$slug"
  built_dirs[${#built_dirs[@]}]=$built

  echo "package: $base"
  if [[ "$goos" == windows ]] && command -v makensis >/dev/null 2>&1; then
    # Build the branded installer once, below.
    MYGO_UPDATER_PRIVATE_KEY="${signing_key:-}" go tool mygo build -platform "$platform" -skip-installer
  else
    MYGO_UPDATER_PRIVATE_KEY="${signing_key:-}" go tool mygo build -platform "$platform"
  fi

  mkdir -p "$release"
  rm -f "$release/$base.exe" "$release/$base.zip" "$release/$base.dmg" \
    "$release/$base.tar.gz" "$release/$base.deb" "$release/$base-setup.exe"

  case "$goos" in
    windows)
      # All runtime artwork is embedded. Never pick up an NSIS executable
      # when collecting the portable app from the same directory.
      local exe="$built/LiveDoki.exe"
      if [[ ! -f "$exe" ]]; then
        echo "package: missing $exe" >&2
        exit 1
      fi
      cp "$exe" "$release/$base.exe"
      add_artifact "$release/$base.exe"
      # Our own installer, not mygo's: it draws packaging/windows/wizard.bmp
      # instead of the NSIS default artwork, says the finish-page checkbox in
      # the app's three languages, and installs the executable alone (it
      # needs no resource files next to it). mygo's is the fallback.
      if command -v makensis >/dev/null 2>&1; then
        scripts/windows-installer.sh --exe "$exe" --out "$release/$base-setup.exe"
        add_artifact "$release/$base-setup.exe"
      else
        local setup="$built/livedoki-setup-$version-$goarch.exe"
        if [[ -f "$setup" ]]; then
          echo "package: no makensis, shipping mygo's installer with the NSIS artwork" >&2
          cp "$setup" "$release/$base-setup.exe"
          add_artifact "$release/$base-setup.exe"
        fi
      fi
      ;;
    darwin)
      local dmg app
      dmg=$(find "$built" -maxdepth 1 -name '*.dmg' -print -quit)
      app=$(find "$built" -maxdepth 1 -name '*.app' -print -quit)
      if [[ -n "$dmg" ]]; then
        cp "$dmg" "$release/$base.dmg"
        # The window of mygo's image is white; put the artwork of
        # packaging/darwin/background.png behind the app and the Applications link.
        if [[ -n "$app" ]] && command -v python3 >/dev/null 2>&1; then
          python3 scripts/dmg-layout.py "$release/$base.dmg" \
            --background packaging/darwin/background.png \
            --background-2x "packaging/darwin/background@2x.png" \
            --app-name "$(basename "$app")"
        else
          echo "package: no python3 or no .app, keeping the plain Finder window" >&2
        fi
        add_artifact "$release/$base.dmg"
      else
        app="$built/LiveDoki.app"
        if [[ ! -d "$app" ]]; then
          echo "package: no .app or .dmg in $built" >&2
          exit 1
        fi
        ditto -c -k --sequesterRsrc --keepParent "$app" "$release/$base.zip"
        add_artifact "$release/$base.zip"
      fi
      ;;
    linux)
      local archive deb
      archive=$(find "$built" -maxdepth 1 -name '*.tar.gz' -print -quit)
      if [[ -n "$archive" ]]; then
        cp "$archive" "$release/$base.tar.gz"
        add_artifact "$release/$base.tar.gz"
      fi
      deb=$(find "$built" -maxdepth 1 -name '*.deb' -print -quit)
      if [[ -n "$deb" ]]; then
        cp "$deb" "$release/$base.deb"
        add_artifact "$release/$base.deb"
      fi
      if [[ -z "${archive:-}${deb:-}" ]]; then
        echo "package: no .tar.gz or .deb in $built" >&2
        exit 1
      fi
      ;;
    *)
      echo "package: unsupported platform $platform" >&2
      exit 2
      ;;
  esac

  # Only the platforms this app ships: Linux's install archive already went
  # to the release folder under this script's name.
  case "$goos" in
    darwin|windows) collect_updates "$built" "$slug" ;;
  esac
}

# finish writes the checksums of every package in the release folder — from
# the folder, not from this run, so packaging one platform after the other
# keeps them complete — then drops the intermediate builds.
finish() {
  [[ $count -gt 0 ]] || return 0

  local f
  local parts=()
  for f in "$release"/livedoki-* "$release"/update-*.json; do
    [[ -f "$f" ]] || continue
    parts[${#parts[@]}]=$(basename "$f")
  done
  [[ ${#parts[@]} -gt 0 ]] || return 0

  local sum
  if command -v shasum >/dev/null 2>&1; then
    sum="shasum -a 256"
  else
    sum="sha256sum"
  fi
  (cd "$release" && $sum "${parts[@]}" >SHA256SUMS.txt)
  if [[ $signed == 1 ]]; then
    MYGO_UPDATER_PRIVATE_KEY="$signing_key" go run ./cmd/releasecheck -sign "$release"
    unset signing_key
    go run ./cmd/releasecheck "$release"
  fi
  (cd "$release" && $sum -c SHA256SUMS.txt)
  if [[ -d "$final" ]]; then mv "$final" "$stage/previous"; fi
  mv "$release" "$final"
  release="$final"

  # MyGo's checksums refer to intermediate filenames removed below.
  rm -f build/SHA256SUMS build/.DS_Store "$release/.DS_Store"
  local dir
  for dir in "${built_dirs[@]}"; do
    rm -rf "$dir"
  done

  echo
  echo "release: $release/"
  for f in "$release"/*; do
    printf '  %-48s %s\n' "$(basename "$f")" "$(sizeof "$f")"
  done
}

case "${1:-}" in
  clean)
    # Intermediates only: the per-platform builds of mygo and the staging of
    # this script. build/release/ holds the packages and stays.
    rm -rf build/.staging-* build/.DS_Store build/SHA256SUMS
    for dir in build/*/; do
      [[ -d "$dir" ]] || continue
      [[ "$(basename "$dir")" == release ]] || rm -rf "$dir"
    done
    echo "package: removed intermediates; kept build/release/"
    exit 0
    ;;
  all)
    prepare_release all
    platforms=(windows/amd64)
    if [[ "$(uname -s)" == Darwin ]]; then
      platforms=(darwin/arm64 windows/amd64)
    else
      echo "package: not macOS, so no .dmg; packaging Windows only" >&2
    fi
    for platform in "${platforms[@]}"; do
      package_platform "$platform"
    done
    finish
    ;;
  "")
    host="$(go env GOOS)/$(go env GOARCH)"
    prepare_release "$host"
    package_platform "$host"
    finish
    ;;
  */*)
    prepare_release "$1"
    package_platform "$1"
    finish
    ;;
  *)
    usage
    ;;
esac
