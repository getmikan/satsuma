# shellcheck shell=sh
# Messages of the Satsuma scripts. Sourced by them, never run on its own.

say() {
    printf '%s\n' "$*"
}

warn() {
    printf 'warning: %s\n' "$*" >&2
}

die() {
    printf 'error: %s\n' "$*" >&2
    exit 1
}
