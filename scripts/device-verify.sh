#!/bin/sh
# End-to-end check of Satsuma on a rooted device over adb: module and daemon, proxy rules, app
# traffic in every data plane, fail-safe after a core crash, the Anti-Leak Lock with the proxy
# stopped, and a clean stop. It switches the proxy and its mode while it runs and puts back the
# starting state at the end.
#
# Usage: sh scripts/device-verify.sh [-s SERIAL] [--target IP] [--port PORT]
#                                    [--locked-uid UID] [--tcpdump DEVICE_PATH]
#   --target, --port  where the probes connect over plain HTTP (default 1.1.1.1 80)
#   --locked-uid      uid of an app under the Anti-Leak Lock (default: the first resolved one)
#   --tcpdump         tcpdump on the device (default: tcpdump from the device PATH, if any)
# Needs on the device: the Satsuma module, su (Magisk, KernelSU or APatch), toybox nc and ip.
# Exit status: 0 every check passed, 1 a check failed, 2 no device, no root or bad arguments.
# shellcheck source-path=SCRIPTDIR
set -eu

here=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=lib/log.sh
. "$here/lib/log.sh"

APP_PACKAGE=org.getmikan.satsuma
MODULE_DIR=/data/adb/modules/satsuma
SATSUMAD=/data/adb/satsuma/bin/satsumad
SHELL_UID=2000
STATE_TIMEOUT=30
MODES="tproxy tun redirect mixed"

serial=''
target=1.1.1.1
port=80
locked_uid=''
tcpdump=''
passed=0
failed=0
skipped=0

usage() {
    say "usage: sh scripts/device-verify.sh [-s SERIAL] [--target IP] [--port PORT] [--locked-uid UID] [--tcpdump PATH]" >&2
    exit 2
}

# Values end up in device shell command lines: only plain tokens are accepted.
plain() { # name value pattern
    printf '%s\n' "$2" | grep -Eqx "$3" || {
        say "invalid $1: $2" >&2
        exit 2
    }
}

parse_args() {
    while [ $# -gt 0 ]; do
        [ $# -ge 2 ] || usage
        case $1 in
            -s) serial=$2 ;;
            --target) target=$2 ;;
            --port) port=$2 ;;
            --locked-uid) locked_uid=$2 ;;
            --tcpdump) tcpdump=$2 ;;
            *) usage ;;
        esac
        shift 2
    done
    plain serial "${serial:-x}" '[A-Za-z0-9._:-]+'
    plain target "$target" '[0-9A-Fa-f.:]+'
    plain port "$port" '[0-9]{1,5}'
    plain locked-uid "${locked_uid:-0}" '[0-9]+'
    plain tcpdump "${tcpdump:-none}" '[A-Za-z0-9_./-]+'
}

record() { # PASS|FAIL|SKIP check detail
    printf '%-4s  %-18s %s\n' "$1" "$2" "$3"
    case $1 in
        PASS) passed=$((passed + 1)) ;;
        FAIL) failed=$((failed + 1)) ;;
        *) skipped=$((skipped + 1)) ;;
    esac
}

device() { # adb arguments
    if [ -n "$serial" ]; then adb -s "$serial" "$@"; else adb "$@"; fi
}

# adb (shell protocol, Android 7+) and su both pass the exit status of the command through.
# -T: no pseudo-terminal, so stdin passes through untouched and no CR ends a line.
as_root() { # command line for the device shell
    device shell -T "su -c '$1'" </dev/null
}

# device-probe.sh goes to root's sh on stdin: a copy in /data/local/tmp, which the shell uid
# (and apps running as shell, such as Shizuku clients) can write, could be swapped before root runs it.
on_device() { # device-probe.sh arguments (plain tokens only)
    device shell -T "su -c 'sh -s -- $*'" <"$here/device-probe.sh"
}

# JSON from the daemon, flattened to one line with no blanks after keys.
ctl() { # method
    on_device ctl "$1" | tr -d '\r\n' | sed 's/":[[:space:]]*/":/g'
}

json_str() { # key; first occurrence
    grep -o "\"$1\":\"[^\"]*\"" | head -n 1 | cut -d '"' -f 4
}

json_num() { # key; first occurrence
    grep -o "\"$1\":-\{0,1\}[0-9]*" | head -n 1 | cut -d : -f 2
}

json_object() { # key of an object without nested objects; first occurrence
    grep -o "\"$1\":{[^}]*}" | head -n 1
}

wait_for() { # state [mode]
    i=0
    while [ "$i" -lt "$STATE_TIMEOUT" ]; do
        status=$(ctl daemon.status)
        if [ "$(printf '%s' "$status" | json_str state)" = "$1" ] &&
            { [ $# -lt 2 ] || [ "$(printf '%s' "$status" | json_str mode)" = "$2" ]; }; then
            return 0
        fi
        sleep 1
        i=$((i + 1))
    done
    return 1
}

app_traffic() { # uid → connected=0|1
    on_device probe "$1" "$target" "$port"
}

preflight() {
    command -v adb >/dev/null 2>&1 || {
        say "adb is not installed" >&2
        exit 2
    }
    if [ "$(device get-state 2>/dev/null || true)" != device ]; then
        say "no device: connect one over USB or adb connect, allow USB debugging, or pass -s SERIAL" >&2
        exit 2
    fi
    case $(as_root id 2>/dev/null || true) in
        uid=0*) ;;
        *)
            say "no root: su is missing or the root manager denied the shell" >&2
            exit 2
            ;;
    esac
    if [ -z "$tcpdump" ]; then tcpdump=$(as_root "command -v tcpdump" || true); fi
    plain tcpdump "${tcpdump:-none}" '[A-Za-z0-9_./-]+'
}

check_module() {
    prop=$(as_root "cat $MODULE_DIR/module.prop 2>/dev/null" || true)
    if ! printf '%s\n' "$prop" | grep -qx 'id=satsuma'; then
        record FAIL module "$MODULE_DIR/module.prop missing or not id=satsuma"
        return
    fi
    if as_root "test -e $MODULE_DIR/disable"; then
        record FAIL module "the module is disabled in the root manager"
        return
    fi
    if ! as_root "test -x $SATSUMAD"; then
        record FAIL module "$SATSUMAD is missing or not executable"
        return
    fi
    record PASS module "$(printf '%s\n' "$prop" | grep '^version=' | cut -d = -f 2)"
}

check_daemon() {
    status=$(ctl daemon.status)
    state=$(printf '%s' "$status" | json_str state)
    if [ -z "$state" ]; then
        record FAIL daemon "satsumad ctl daemon.status gave no state"
        return 1
    fi
    initial_state=$state
    initial_mode=$(printf '%s' "$status" | json_str mode)
    if [ -z "$initial_mode" ]; then
        record FAIL daemon "satsumad ctl daemon.status gave no mode"
        return 1
    fi
    record PASS daemon "state $state, mode $initial_mode"
}

check_start() {
    on_device ctl proxy.start >/dev/null || true
    if wait_for running; then record PASS start "running"; else record FAIL start "not running after ${STATE_TIMEOUT} s"; fi
}

# satsumad diag lists what it installed; ip rule shows the policy routing of the data plane.
check_rules() {
    diag=$(on_device diag) || {
        record FAIL rules "satsumad diag failed"
        return
    }
    rules=$(on_device rules || true)
    missing=''
    printf '%s\n' "$diag" | grep -qi satsuma_proxy || missing="$missing satsuma_proxy"
    printf '%s\n' "$diag" | grep -qi satsuma_guard || missing="$missing satsuma_guard"
    printf '%s\n' "$rules" | grep -Eq 'lookup (2022|2024)' || missing="$missing policy-route"
    if [ -n "$missing" ]; then record FAIL rules "missing:$missing"; else record PASS rules "proxy and guard tables, policy routes"; fi
}

# Empty when the app is not installed.
app_uid() {
    as_root "stat -c %u /data/data/$APP_PACKAGE 2>/dev/null" || true
}

check_app_traffic() {
    uid=$(app_uid)
    if [ -z "$uid" ]; then
        record SKIP app-traffic "$APP_PACKAGE is not installed"
        return
    fi
    if [ "$(app_traffic "$uid")" = connected=1 ]; then
        record PASS app-traffic "uid $uid reached $target:$port through the proxy"
    else
        record FAIL app-traffic "uid $uid could not reach $target:$port"
    fi
}

mode_supported() { # mode capabilities-json
    case $1 in
        tproxy) printf '%s' "$2" | grep -Eq '"(nft_tproxy|xt_tproxy)":true' ;;
        tun | mixed) printf '%s' "$2" | grep -q '"tun_device":true' ;;
        *) true ;;
    esac
}

check_mode() { # mode capabilities uid
    if ! mode_supported "$1" "$2"; then
        record SKIP "mode $1" "the kernel lacks what this mode needs"
        return
    fi
    if ! on_device set-mode "$1" >/dev/null || ! wait_for running "$1"; then
        record FAIL "mode $1" "did not reach running in mode $1"
        return
    fi
    effective=$(ctl daemon.status | json_str effective_mode)
    if [ -z "$3" ] || [ "$(app_traffic "$3")" = connected=1 ]; then
        record PASS "mode $1" "effective $effective"
    else
        record FAIL "mode $1" "effective $effective, app traffic does not get through"
    fi
}

check_modes() {
    capabilities=$(ctl daemon.status | json_object capabilities)
    uid=$(app_uid)
    for mode in $MODES; do check_mode "$mode" "$capabilities" "$uid"; done
    on_device set-mode "$initial_mode" >/dev/null || record FAIL modes "could not restore mode $initial_mode"
    wait_for running "$initial_mode" || record FAIL modes "not running again in mode $initial_mode"
}

# Kills Citrus and expects the daemon to restart it: a new pid and a higher restart count.
check_fail_safe() {
    citrus=$(ctl daemon.status | json_object citrus)
    pid=$(printf '%s' "$citrus" | json_num pid)
    restarts=$(printf '%s' "$citrus" | json_num restarts)
    if [ -z "$pid" ] || [ "$pid" -le 0 ]; then
        record FAIL fail-safe "daemon.status has no Citrus pid"
        return
    fi
    on_device kill "$pid" >/dev/null || true
    seen=''
    i=0
    while [ "$i" -lt "$STATE_TIMEOUT" ]; do
        status=$(ctl daemon.status)
        state=$(printf '%s' "$status" | json_str state)
        seen="$seen $state"
        now=$(printf '%s' "$status" | json_object citrus | json_num pid)
        if [ "$state" = running ] && [ -n "$now" ] && [ "$now" -gt 0 ] && [ "$now" != "$pid" ]; then
            record PASS fail-safe "Citrus $pid killed, back as $now (restarts $restarts -> $(printf '%s' "$status" | json_object citrus | json_num restarts))"
            return
        fi
        sleep 1
        i=$((i + 1))
    done
    record FAIL fail-safe "no running Citrus ${STATE_TIMEOUT} s after the kill; states seen:$seen"
}

# The first locked app the guard resolved, preferring one without trusted-home access.
pick_locked_uid() { # guard-json
    entries=$(printf '%s' "$1" | grep -o '{[^{}]*"resolved":true[^{}]*}' || true)
    choice=$(printf '%s\n' "$entries" | grep '"allow_trusted_home":false' | head -n 1)
    if [ -z "$choice" ] && ! printf '%s' "$1" | grep -q '"trusted_home_active":true'; then
        choice=$(printf '%s\n' "$entries" | head -n 1)
    fi
    printf '%s' "$choice" | json_num uid
}

leak_capture() { # uid iface → connected=… packets=…
    on_device leak "$1" "$target" "$port" "$2" "${tcpdump:-none}" | tr '\n' ' '
}

judge_leak() { # locked-result control-result
    case $1 in *connected=1*)
        record FAIL anti-leak "locked uid $uid reached $target with the proxy stopped"
        return
        ;;
    esac
    case $1 in *packets=unknown*)
        record PASS anti-leak "locked uid $uid blocked (no tcpdump on the device: packets not counted)"
        return
        ;;
    esac
    case $2 in *packets=0* | *connected=0*)
        record FAIL anti-leak "control probe (uid $SHELL_UID) failed: the capture proves nothing ($2)"
        return
        ;;
    esac
    case $1 in
        *packets=0*) record PASS anti-leak "locked uid $uid blocked, 0 packets to $target on $iface" ;;
        *) record FAIL anti-leak "packets to $target left $iface for locked uid $uid: $1" ;;
    esac
}

# With the proxy stopped ordinary apps go direct (fail-open); a locked app must not get out at all.
check_anti_leak() {
    guard=$(ctl guard.status)
    uid=${locked_uid:-$(pick_locked_uid "$guard")}
    if [ -z "$uid" ]; then
        record SKIP anti-leak "no locked app to test: lock one in Satsuma or pass --locked-uid"
        return
    fi
    on_device ctl proxy.stop >/dev/null || true
    if ! wait_for stopped; then
        record FAIL anti-leak "the proxy did not stop"
        return
    fi
    if ! ctl guard.status | grep -q '"active":true'; then
        record FAIL anti-leak "the guard is not active with the proxy stopped"
        return
    fi
    iface=$(ctl daemon.status | json_object network | json_str default_iface)
    plain iface "${iface:-none}" '[A-Za-z0-9_.-]+'
    judge_leak "$(leak_capture "$uid" "$iface")" "$(leak_capture "$SHELL_UID" "$iface")"
}

check_clean_stop() {
    on_device ctl proxy.stop >/dev/null || true
    wait_for stopped || record FAIL clean-stop "the proxy did not stop"
    if ! on_device recover-clean >/dev/null; then
        record FAIL clean-stop "satsumad recover-clean failed"
        return
    fi
    diag=$(on_device diag || true)
    left=''
    printf '%s\n' "$diag" | grep -qi satsuma_proxy && left="$left satsuma_proxy"
    on_device rules | grep -Eq 'lookup (2022|2024|2025)' && left="$left policy-routes"
    on_device link satsuma0 && left="$left satsuma0"
    if [ -n "$left" ]; then
        record FAIL clean-stop "left behind:$left"
    elif ! printf '%s\n' "$diag" | grep -qi satsuma_guard; then
        record FAIL clean-stop "the guard table is gone too"
    else
        record PASS clean-stop "nothing left but the guard"
    fi
}

restore() {
    if [ "$initial_state" = running ]; then on_device ctl proxy.start >/dev/null || warn "could not start the proxy again"; fi
}

main() {
    parse_args "$@"
    preflight
    check_module
    check_daemon || exit 1
    check_start
    check_rules
    check_app_traffic
    check_modes
    check_fail_safe
    check_anti_leak
    check_clean_stop
    restore
    say "passed $passed, failed $failed, skipped $skipped"
    if [ "$failed" -gt 0 ]; then
        say FAIL
        exit 1
    fi
    say PASS
}

main "$@"
