#!/bin/sh
# Checks a KernelSU / APatch / Magisk module tree: module.prop, LF line endings and `sh -n` of every
# shell script, and shellcheck when it is installed. For the repository's own module/ it also checks
# scripts/ and the executable bits git records for the module scripts and scripts/*.sh.
#
# Usage: sh scripts/check-module.sh [MODULE_DIR]     (default: module/ of this repository)
# Exit status: 0 when everything passes, 1 otherwise.
# shellcheck source-path=SCRIPTDIR
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH='' cd -- "$here/.." && pwd)
# shellcheck source=lib/log.sh
. "$here/lib/log.sh"

MODULE_ID=satsuma
REQUIRED_KEYS="id name version versionCode author description"
failures=0
shellcheck_found=no

fail() {
    printf 'FAIL %s\n' "$*" >&2
    failures=$((failures + 1))
}

# Counts bytes instead of grepping: grep on Windows strips the CR before matching.
has_cr() {
    [ "$(tr -dc '\r' <"$1" | wc -c)" -gt 0 ]
}

check_prop_value() { # where key value
    case $2 in
        id) [ "$3" = "$MODULE_ID" ] || fail "$1: id must be $MODULE_ID, not '$3'" ;;
        versionCode) case $3 in '' | *[!0-9]*) fail "$1: versionCode must be a whole number" ;; esac ;;
        name | version | author | description) [ -n "$3" ] || fail "$1: $2 is empty" ;;
        updateJson) case $3 in https://*) ;; *) fail "$1: updateJson must be an https URL" ;; esac ;;
    esac
}

check_module_prop() { # module.prop
    if [ ! -f "$1" ]; then
        fail "$1 is missing"
        return
    fi
    if has_cr "$1"; then fail "$1: CRLF line endings (the installers read LF only)"; fi
    seen=' '
    line_no=0
    while IFS= read -r line || [ -n "$line" ]; do
        line_no=$((line_no + 1))
        case $line in
            '' | '#'*) continue ;;
            *=*) ;;
            *)
                fail "$1:$line_no: not key=value"
                continue
                ;;
        esac
        key=${line%%=*}
        case $seen in *" $key "*) fail "$1:$line_no: $key is set twice" ;; esac
        seen="$seen$key "
        check_prop_value "$1:$line_no" "$key" "${line#*=}"
    done <"$1"
    for key in $REQUIRED_KEYS; do
        case $seen in *" $key "*) ;; *) fail "$1: $key is missing" ;; esac
    done
}

# Shell scripts of a module tree, relative to it. update-binary is the Magisk installer stub.
module_scripts() { # dir
    (cd "$1" && find . -type f \( -name '*.sh' -o -path './META-INF/com/google/android/update-binary' \) \
        ! -path './webroot/*' ! -path './node_modules/*' -print | sed 's|^\./||' | LC_ALL=C sort)
}

check_script() { # file shown-name
    if has_cr "$1"; then fail "$2: CRLF line endings (LF only)"; fi
    sh -n "$1" || fail "$2: sh -n found a syntax error"
    if [ "$shellcheck_found" = yes ]; then shellcheck --shell=sh --external-sources "$1" >&2 || fail "$2: shellcheck"; fi
}

check_scripts_in() { # base-dir list
    while IFS= read -r rel; do
        if [ -n "$rel" ]; then check_script "$1/$rel" "$rel"; fi
    done <<EOF
$2
EOF
}

# Executable bits as git stores them: a checkout on Linux gets exactly these modes.
check_git_modes() { # repo-relative paths, one per line
    if ! git -C "$root" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
        warn "not a git work tree: executable bits not checked"
        return
    fi
    while IFS= read -r path; do
        [ -n "$path" ] || continue
        mode=$(git -C "$root" ls-files -s -- "$path" | cut -d ' ' -f 1)
        case $mode in
            100755) ;;
            '') warn "$path is not in git yet: its executable bit cannot be checked" ;;
            *) fail "$path: git mode $mode, expected 100755 (git update-index --chmod=+x $path)" ;;
        esac
    done <<EOF
$1
EOF
}

check_repository() { # module-dir
    module_list=$(module_scripts "$1")
    script_list=$(cd "$root" && find scripts -type f -name '*.sh' -print | LC_ALL=C sort)
    check_scripts_in "$root" "$script_list"
    executable=$(printf '%s\n' "$module_list" | sed '/^$/d; s|^|module/|')
    top_level=$(printf '%s\n' "$script_list" | grep -v '^scripts/lib/' || true)
    check_git_modes "$executable
$top_level"
}

main() {
    module_dir=${1:-$root/module}
    [ -d "$module_dir" ] || die "no module directory at $module_dir"
    module_dir=$(CDPATH='' cd -- "$module_dir" && pwd)
    if command -v shellcheck >/dev/null 2>&1; then shellcheck_found=yes; else warn "shellcheck is not installed: skipped"; fi

    check_module_prop "$module_dir/module.prop"
    check_scripts_in "$module_dir" "$(module_scripts "$module_dir")"
    if [ "$module_dir" = "$root/module" ]; then check_repository "$module_dir"; fi

    [ "$failures" -eq 0 ] || die "$failures problem(s) in $module_dir"
    say "module check passed: $module_dir"
}

main "$@"
