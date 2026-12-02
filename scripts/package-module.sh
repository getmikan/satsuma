#!/bin/sh
# Builds dist/satsuma-module-v<version>.zip:
#   module.prop with the version, the module scripts, the KSU WebUI (module/webroot built with npm),
#   bin/<abi>/satsumad (arm64-v8a: GOOS=android, armeabi-v7a: static GOOS=linux, CGO_ENABLED=0),
#   bin/<abi>/citrus and ui/zashboard, both pinned by SHA-256 in scripts/versions.env,
#   and app/satsuma.apk when SATSUMA_APK names one (the module installs it, see module/install-app.sh).
# The only network access: the pinned downloads (cached in dist/cache), Go modules verified by
# go.sum and npm packages verified by package-lock.json.
#
# Usage: sh scripts/package-module.sh <version>        e.g. 0.1.0 or v0.1.0
# Environment: GO (go binary, default: go), SATSUMA_VERSION_CODE (default: from the version),
#              SATSUMA_DOWNLOAD_CACHE (default: dist/cache), SOURCE_DATE_EPOCH (default: last commit),
#              SATSUMA_APK (the APK to bundle: the debug build in CI, the signed build for a release;
#              default: none, the zip then carries no app).
# shellcheck source-path=SCRIPTDIR
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH='' cd -- "$here/.." && pwd)
# shellcheck source=lib/log.sh
. "$here/lib/log.sh"
# shellcheck source=versions.env
. "$here/versions.env"

GO=${GO:-go}
DIST="$root/dist"
CACHE=${SATSUMA_DOWNLOAD_CACHE:-$DIST/cache}

usage() {
    say "usage: sh scripts/package-module.sh <version>   (e.g. 0.1.0)" >&2
    exit 2
}

require() {
    for tool in "$@"; do
        command -v "$tool" >/dev/null 2>&1 || die "$tool is required but not installed"
    done
}

sha256_of() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | cut -d ' ' -f 1
    else
        shasum -a 256 "$1" | cut -d ' ' -f 1
    fi
}

# Refuses to package a binary for the wrong architecture: ELF class and e_machine per ABI.
check_elf() { # file abi
    header=$(od -A n -t x1 -N 20 "$1" | tr -d ' \n')
    case $2 in
        arm64-v8a) expected=7f454c4602 machine=b700 ;;
        armeabi-v7a) expected=7f454c4601 machine=2800 ;;
        *) die "unknown ABI $2" ;;
    esac
    case $header in "$expected"*) ;; *) die "$1 is not an ELF binary for $2" ;; esac
    [ "$(printf '%s' "$header" | cut -c 37-40)" = "$machine" ] || die "$1 is built for another CPU than $2"
}

build_daemon() { # abi goos goarch [goarm]
    out="$DIST/bin/$1/satsumad"
    mkdir -p "$DIST/bin/$1"
    say "satsumad for $1"
    (cd "$root/daemon" && GOOS=$2 GOARCH=$3 GOARM=${4:-} CGO_ENABLED=0 GOTOOLCHAIN=${GOTOOLCHAIN:-local} \
        "$GO" build -trimpath -buildvcs=false -ldflags "-s -w -X main.version=$version -X main.commit=$commit" \
        -o "$out" ./cmd/satsumad)
    check_elf "$out" "$1"
    mkdir -p "$stage/bin/$1"
    cp "$out" "$stage/bin/$1/satsumad"
}

# Downloads url into dest unless a file with the pinned hash is already there.
fetch_pinned() { # url sha256 dest
    if [ -f "$3" ] && [ "$(sha256_of "$3")" = "$2" ]; then return; fi
    mkdir -p "$(dirname -- "$3")"
    say "download $1"
    curl --fail --location --silent --show-error --proto '=https' --tlsv1.2 --retry 3 \
        --connect-timeout 20 --max-time 600 --output "$3.part" "$1"
    actual=$(sha256_of "$3.part")
    if [ "$actual" != "$2" ]; then
        rm -f "$3.part"
        die "SHA-256 mismatch for $1: pinned $2, got $actual"
    fi
    mv "$3.part" "$3"
}

install_citrus() { # abi asset-arch sha256
    asset="citrus-android-$2-$CITRUS_VERSION.gz"
    archive="$CACHE/citrus/$CITRUS_VERSION/$asset"
    fetch_pinned "https://github.com/$CITRUS_REPO/releases/download/$CITRUS_VERSION/$asset" "$3" "$archive"
    gzip -dc "$archive" >"$stage/bin/$1/citrus"
    check_elf "$stage/bin/$1/citrus" "$1"
}

# Every entry must stay under prefix: no absolute paths, no .., no symbolic links.
check_archive_paths() { # zip prefix
    unzip -Z1 "$1" | while IFS= read -r entry; do
        case $entry in "$2"*) ;; *) die "$1: entry outside $2: $entry" ;; esac
        case $entry in /* | ../* | */../* | */..) die "$1: unsafe path: $entry" ;; esac
    done
    if unzip -Z "$1" | grep -q '^l'; then die "$1 contains a symbolic link"; fi
}

install_zashboard() {
    archive="$CACHE/zashboard/$ZASHBOARD_VERSION/$ZASHBOARD_ASSET"
    fetch_pinned "https://github.com/$ZASHBOARD_REPO/releases/download/$ZASHBOARD_VERSION/$ZASHBOARD_ASSET" \
        "$ZASHBOARD_SHA256" "$archive"
    check_archive_paths "$archive" dist/
    unzip -q "$archive" -d "$work/zashboard"
    mkdir -p "$stage/ui"
    mv "$work/zashboard/dist" "$stage/ui/zashboard"
    [ -f "$stage/ui/zashboard/index.html" ] || die "zashboard $ZASHBOARD_VERSION has no index.html"
}

# Dependencies come from the lockfile; their install scripts do not run.
build_webroot() {
    webroot="$root/module/webroot"
    [ -f "$webroot/package-lock.json" ] || die "module/webroot/package-lock.json is missing; npm ci needs it"
    say "KSU WebUI"
    npm --prefix "$webroot" ci --ignore-scripts --no-audit --no-fund
    npm --prefix "$webroot" run build
}

# The app goes in as it is: the release workflow bundles the APK it signed. Only its shape is
# checked here, so a wrong file fails the build instead of the install on the phone.
bundle_apk() {
    if [ -z "${SATSUMA_APK:-}" ]; then
        warn "SATSUMA_APK is not set: the zip carries no app"
        return
    fi
    [ -f "$SATSUMA_APK" ] || die "SATSUMA_APK: no file at $SATSUMA_APK"
    entries=$(unzip -Z1 "$SATSUMA_APK" 2>/dev/null) || die "$SATSUMA_APK is not an APK (not a zip)"
    printf '%s\n' "$entries" | grep -qx AndroidManifest.xml || die "$SATSUMA_APK has no AndroidManifest.xml"
    printf '%s\n' "$entries" | grep -qx 'classes.dex' || die "$SATSUMA_APK has no classes.dex"
    say "app $(basename -- "$SATSUMA_APK")"
    mkdir -p "$stage/app"
    cp "$SATSUMA_APK" "$stage/app/satsuma.apk"
}

# Copies files of src (relative paths on stdin) into dst.
copy_listed() { # src dst
    while IFS= read -r rel; do
        if [ -z "$rel" ]; then continue; fi
        mkdir -p "$2/$(dirname -- "$rel")"
        cp "$1/$rel" "$2/$rel"
    done
}

# The WebUI without its sources, dependencies, build scripts and configuration, and source maps.
copy_webroot() {
    (cd "$root/module/webroot" && find . -type f \
        ! -path './node_modules/*' ! -path './src/*' ! -path './test/*' ! -path './tests/*' ! -path './build.*' \
        ! -name 'package.json' ! -name 'package-lock.json' ! -name 'tsconfig*.json' \
        ! -name '*.config.js' ! -name '*.config.mjs' ! -name '*.config.cjs' ! -name '*.config.ts' \
        ! -name '*.map' ! -name '.*' -print | sed 's|^\./||') | copy_listed "$root/module/webroot" "$stage/webroot"
    [ -f "$stage/webroot/index.html" ] || die "module/webroot has no index.html after the build"
}

copy_module_files() {
    (cd "$root/module" && find . -type f ! -path './webroot/*' ! -path './bin/*' ! -name '.*' -print |
        sed 's|^\./||') | copy_listed "$root/module" "$stage"
    prop="$stage/module.prop"
    [ -f "$prop" ] || die "module/module.prop is missing"
    sed -e "s/^version=.*/version=v$version/" -e "s/^versionCode=.*/versionCode=$code/" "$prop" >"$prop.new"
    mv "$prop.new" "$prop"
    if ! grep -Fqx "version=v$version" "$prop" || ! grep -Fqx "versionCode=$code" "$prop"; then
        die "module/module.prop needs version= and versionCode= lines to fill in"
    fi
}

# Binaries, scripts and the Magisk installer stub are executed; everything else is data.
is_executable() { # path relative to the stage
    case $1 in *.sh | bin/* | META-INF/com/google/android/update-binary) return 0 ;; *) return 1 ;; esac
}

# One timestamp for every file: the last commit, unless SOURCE_DATE_EPOCH says otherwise.
build_epoch() {
    epoch=${SOURCE_DATE_EPOCH:-$(git -C "$root" log -1 --format=%ct 2>/dev/null || true)}
    if [ -z "$epoch" ]; then
        warn "no commit and no SOURCE_DATE_EPOCH: the zip carries the build time and is not repeatable"
        epoch=$(date +%s)
    fi
    printf '%s\n' "$epoch"
}

# 0755 for directories, binaries and scripts, 0644 for the rest, one mtime for everything.
normalize_tree() { # epoch
    (cd "$stage" && find . -type f -print | sed 's|^\./||' | LC_ALL=C sort) >"$work/files"
    find "$stage" -type d -exec chmod 0755 {} +
    while IFS= read -r rel; do
        if is_executable "$rel"; then chmod 0755 "$stage/$rel"; else chmod 0644 "$stage/$rel"; fi
    done <"$work/files"
    find "$stage" -exec touch -h -d "@$1" {} + || warn "touch cannot set file times here: the zip is not repeatable"
}

# zip on Linux and macOS; bsdtar (tar.exe of Windows 10+) where zip is missing, as in Git Bash.
zip_writer() {
    if command -v zip >/dev/null 2>&1; then echo zip && return; fi
    if command -v bsdtar >/dev/null 2>&1; then echo bsdtar && return; fi
    if [ -n "${SYSTEMROOT:-}" ] && command -v cygpath >/dev/null 2>&1; then
        windows_tar="$(cygpath -u "$SYSTEMROOT")/System32/tar.exe"
        if [ -x "$windows_tar" ]; then echo "$windows_tar" && return; fi
    fi
    return 1
}

# bsdtar would store the creation and access times of the files (and on Windows no modes), so it
# gets an mtree list with the exact mode and one time per entry instead of the files themselves.
write_mtree() { # epoch
    printf '#mtree\n'
    while IFS= read -r rel; do
        case $rel in *[!A-Za-z0-9._/@+-]*) die "an mtree list cannot carry this file name as is: $rel" ;; esac
        mode=0644
        if is_executable "$rel"; then mode=0755; fi
        printf '%s type=file mode=%s uid=0 gid=0 time=%s.0 contents=%s\n' "$rel" "$mode" "$1" "$rel"
    done <"$work/files"
}

# Zip stores local DOS times: TZ=UTC keeps the bytes equal across build machines.
make_zip() { # output epoch
    writer=$(zip_writer) || die "zip (or bsdtar) is required to write the module zip"
    rm -f "$1"
    if [ "$writer" = zip ]; then
        (cd "$stage" && TZ=UTC zip -q -X -9 "$1" -@ <"$work/files")
    else
        write_mtree "$2" >"$work/files.mtree"
        spec="$work/files.mtree"
        # A native Windows tar cannot open an MSYS path that hides behind the @ of the argument.
        if command -v cygpath >/dev/null 2>&1; then spec=$(cygpath -m "$spec"); fi
        (cd "$stage" && TZ=UTC "$writer" --format zip -cf "$1" "@$spec")
    fi
    unzip -tq "$1" >/dev/null || die "$1 failed its integrity test"
}

main() {
    [ $# -eq 1 ] || usage
    version=${1#v}
    # version-code.sh also refuses anything that is not MAJOR.MINOR.PATCH[-PRERELEASE].
    derived_code=$(sh "$here/version-code.sh" "$version")
    code=${SATSUMA_VERSION_CODE:-$derived_code}
    case $code in *[!0-9]*) die "SATSUMA_VERSION_CODE must be a whole number" ;; esac
    require "$GO" npm curl gzip unzip od
    # No commit yet (fresh repository) is the only reason for "unknown".
    commit=$(git -C "$root" rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
    work=$(mktemp -d "${TMPDIR:-/tmp}/satsuma-module.XXXXXX")
    trap 'rm -rf "$work"' EXIT
    trap 'exit 130' INT TERM
    stage="$work/module"
    mkdir -p "$stage" "$DIST"

    build_daemon arm64-v8a android arm64
    build_daemon armeabi-v7a linux arm 7
    install_citrus arm64-v8a arm64-v8 "$CITRUS_ARM64_SHA256"
    install_citrus armeabi-v7a armv7 "$CITRUS_ARMV7_SHA256"
    install_zashboard
    build_webroot
    copy_webroot
    copy_module_files
    bundle_apk
    sh "$here/check-module.sh" "$stage"
    epoch=$(build_epoch)
    normalize_tree "$epoch"

    out="$DIST/satsuma-module-v$version.zip"
    make_zip "$out" "$epoch"
    say "$(sha256_of "$out")  $(basename -- "$out")"
}

main "$@"
