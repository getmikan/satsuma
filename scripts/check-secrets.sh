#!/bin/sh
# Fails when the repository holds something that must never be committed or shipped:
#   1. secrets: private keys, age identities, cloud and chat tokens, keystores, hard-coded passwords;
#   2. unfinished work in sources: TODO / FIXME / XXX / HACK markers, placeholder notes in
#      comments, "not implemented" (this script and the audit documents are exempt);
#   3. security findings in docs/SECURITY_AUDIT.md that are still OPEN or lack a valid status.
# Scans tracked files and untracked files that git does not ignore. Matched secret values are
# never printed, only the file, the line and the rule.
#
# Usage: sh scripts/check-secrets.sh
# Exit status: 0 when clean, 1 when something was found.
# shellcheck source-path=SCRIPTDIR
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
root=$(CDPATH='' cd -- "$here/.." && pwd)
# shellcheck source=lib/log.sh
. "$here/lib/log.sh"

SELF=scripts/check-secrets.sh
AUDIT_DOC=docs/SECURITY_AUDIT.md
# Lines whose value announces itself as fake (test constants, fixtures, examples) hold no secret.
FAKE_VALUE='not-real|example|fake|dummy|fixture|sample|(^|[^a-z])test([^a-z]|$)'
problems=0

report() {
    printf '%s\n' "$*" >&2
    problems=$((problems + 1))
}

# Tracked and untracked-but-not-ignored regular files, relative to the repository root.
list_files() {
    git -C "$root" -c core.quotePath=false ls-files --cached --others --exclude-standard |
        while IFS= read -r path; do
            if [ -f "$root/$path" ]; then printf '%s\n' "$path"; fi
        done
}

# grep over a list of files (one per line on stdin). Exit 1 of grep means "no match"; anything
# worse aborts xargs and, through set -e, this script.
grep_list() { # grep options and pattern
    # shellcheck disable=SC2016 # "$@" and $? belong to the inner sh that xargs starts
    tr '\n' '\0' | (cd "$root" && xargs -0 sh -c 'grep "$@"; status=$?; [ "$status" -le 1 ] || exit 255' grep_list "$@")
}

# Reports each match as path:line and the rule, never the matched text.
report_secrets() { # rule matches
    printf '%s\n' "$2" | while IFS= read -r match; do
        if [ -n "$match" ]; then printf 'SECRET %s: %s\n' "$(printf '%s' "$match" | cut -d : -f 1,2)" "$1" >&2; fi
    done
    count=$(printf '%s\n' "$2" | grep -c . || true)
    problems=$((problems + count))
}

scan_secret() { # rule extended-regex
    report_secrets "$1" "$(printf '%s\n' "$files" | grep -v -x -F "$SELF" | grep_list -n -H -I -E -- "$2")"
}

scan_secrets() {
    scan_secret 'private key' '-----BEGIN ([A-Z0-9]+ )*PRIVATE KEY( BLOCK)?-----'
    scan_secret 'age identity' 'AGE-SECRET-KEY-1[0-9A-Z]{58}'
    scan_secret 'GitHub token' '(gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{40,})'
    scan_secret 'AWS access key' '(AKIA|ASIA)[0-9A-Z]{16}'
    scan_secret 'Slack token' 'xox[abposr]-[A-Za-z0-9-]{10,}'
    scan_secret 'Google API key' 'AIza[0-9A-Za-z_-]{35}'
    scan_secret 'Telegram bot token' '[0-9]{8,10}:AA[0-9A-Za-z_-]{33}'
    scan_secret 'JSON web token' 'eyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}'
    scan_secret 'signing password in a build file' '(store|key)Password[[:space:]]*=[[:space:]]*"[^"$]+"'
    scan_hardcoded_credentials
    scan_secret_files
}

# password = "..." and the like with a long literal value, unless the value says it is fake.
scan_hardcoded_credentials() {
    pattern='(password|passwd|secret|token|api[_-]?key)["'"'"']?[[:space:]]*[:=][[:space:]]*["'"'"'][A-Za-z0-9+/_=.-]{16,}["'"'"']'
    matches=$(printf '%s\n' "$files" | grep -v -x -F "$SELF" | grep_list -n -H -I -i -E -- "$pattern")
    real=$(printf '%s\n' "$matches" | awk -v fake="$FAKE_VALUE" '
        NF { text = $0; sub(/^[^:]*:[0-9]+:/, "", text); if (tolower(text) !~ fake) print }')
    report_secrets 'hard-coded credential' "$real"
}

scan_secret_files() {
    found=$(printf '%s\n' "$files" | grep -E '\.(jks|keystore|p12|pfx)$|(^|/)(age\.key|\.env|id_(rsa|ecdsa|ed25519))$' || true)
    printf '%s\n' "$found" | while IFS= read -r path; do
        if [ -n "$path" ]; then printf 'SECRET %s: key or keystore file\n' "$path" >&2; fi
    done
    problems=$((problems + $(printf '%s\n' "$found" | grep -c . || true)))
}

scan_markers() {
    sources=$(printf '%s\n' "$files" | grep -v -x -F -e "$SELF" -e LICENSE | grep -v -E '(^|/)docs/[^/]*AUDIT[^/]*\.md$' || true)
    comment_marker='(//|#|/\*|\*|<!--|--)[[:space:]]*(TODO|FIXME|XXX|HACK)([^A-Za-z0-9_]|$)'
    inline_marker='(^|[^A-Za-z0-9_])(TODO|FIXME|XXX|HACK)[:(]'
    # Only marker-style stubs ("// placeholder", "PLACEHOLDER"); skeleton UI legitimately has placeholders.
    placeholder_note='(//|#|/\*|\*|<!--)[[:space:]]*[Pp]laceholder[[:space:]]*(:|$|\*/|-->)|(^|[^A-Za-z0-9_])PLACEHOLDER([^A-Za-z0-9_]|$)'
    matches=$(printf '%s\n' "$sources" | grep_list -n -H -I -E -e "$comment_marker" -e "$inline_marker" -e "$placeholder_note")
    stubs=$(printf '%s\n' "$sources" | grep_list -n -H -I -i -E -- 'not[ _-]?implemented')
    printf '%s\n%s\n' "$matches" "$stubs" | while IFS= read -r match; do
        if [ -n "$match" ]; then printf 'MARKER %s\n' "$match" >&2; fi
    done
    problems=$((problems + $(printf '%s\n%s\n' "$matches" "$stubs" | grep -c . || true)))
}

# Findings are "### SAT-NNN: title" sections, each with exactly one status line:
#   - **Status:** OPEN
#   - **Status:** FIXED: <evidence: commit, test or command>
#   - **Status:** ACCEPTED: <one-line reason the coordinator approved>
# OPEN fails the check, and so do a missing, repeated or unknown status, FIXED or ACCEPTED
# without their text, and an id used twice. Fenced examples are skipped.
check_findings() {
    if [ ! -f "$root/$AUDIT_DOC" ]; then
        report "MISSING $AUDIT_DOC"
        return
    fi
    bad=$(awk -v doc="$AUDIT_DOC" '
        function close_finding() {
            if (id != "" && statuses == 0) print "FINDING " doc ":" opened ": " id " has no status"
            id = ""
            statuses = 0
        }
        /^```/ { fenced = !fenced; next }
        fenced { next }
        /^#+[[:space:]]/ { close_finding() }
        /^###[[:space:]]+SAT-[0-9]+/ {
            id = $2
            sub(/:$/, "", id)
            opened = NR
            if (seen[id]++) print "FINDING " doc ":" NR ": " id " is used twice"
        }
        /^[[:space:]]*[-*][[:space:]]+\*\*Status:\*\*/ {
            if (id == "") { print "FINDING " doc ":" NR ": a status outside a finding"; next }
            if (++statuses > 1) print "FINDING " doc ":" NR ": " id " has more than one status"
            value = $0
            sub(/^[[:space:]]*[-*][[:space:]]+\*\*Status:\*\*[[:space:]]*/, "", value)
            if (value ~ /^OPEN([^A-Za-z]|$)/) print "OPEN " doc ":" NR ": " id
            else if (value !~ /^(FIXED|ACCEPTED):[[:space:]]*[^[:space:]]/) print "FINDING " doc ":" NR ": " id " needs OPEN, FIXED: <evidence> or ACCEPTED: <reason>"
        }
        END { close_finding() }
    ' "$root/$AUDIT_DOC")
    if [ -n "$bad" ]; then
        printf '%s\n' "$bad" >&2
        problems=$((problems + $(printf '%s\n' "$bad" | grep -c .)))
    fi
}

main() {
    git -C "$root" rev-parse --is-inside-work-tree >/dev/null 2>&1 || die "$root is not a git work tree"
    files=$(list_files)
    scan_secrets
    scan_markers
    check_findings
    [ "$problems" -eq 0 ] || die "$problems problem(s) found"
    say "no secrets, unfinished-work markers or open findings"
}

main "$@"
