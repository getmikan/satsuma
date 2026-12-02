#!/system/bin/sh
# Puts a new version to work without a reboot. customize.sh has already
# replaced satsumad and the Citrus core in /data/adb/satsuma.
#
# KernelSU with hot install runs this script once the new module is live
# (MODULE_HOT_RUN_SCRIPT, https://kernelsu.org/guide/module.html#hot-install):
# a running daemon is stopped and the supervisor of service.sh starts the new
# binary; with no supervisor (first install, or the module was disabled) this
# script starts service.sh itself.
# Magisk and APatch have no hot install: customize.sh runs this script with
# --restart-only, which only restarts a running daemon. The module scripts and
# the WebUI change on the next reboot.

MODDIR=$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)
SATSUMA=/data/adb/satsuma
DAEMON=$SATSUMA/bin/satsumad
LOCK=$SATSUMA/run/satsumad.lock
SUPERVISOR_PID=$SATSUMA/run/supervisor.pid
STOP_WAIT_SECONDS=10
START_WAIT_SECONDS=15

# The pid satsumad wrote into the lock it holds, if that process runs our
# binary (the old one shows as deleted after the update replaced it).
daemon_pid() {
    pid=$(cat "$LOCK" 2>/dev/null)
    case $pid in '' | *[!0-9]*) return 1 ;; esac
    exe=$(readlink "/proc/$pid/exe" 2>/dev/null)
    [ "$exe" = "$DAEMON" ] || [ "$exe" = "$DAEMON (deleted)" ] || return 1
    echo "$pid"
}

# The supervisor loop of service.sh writes its pid; a second one would fight
# the first for the daemon's lock.
supervisor_alive() {
    pid=$(cat "$SUPERVISOR_PID" 2>/dev/null)
    case $pid in '' | *[!0-9]*) return 1 ;; esac
    case $(tr '\0' ' ' <"/proc/$pid/cmdline" 2>/dev/null) in
        */modules/satsuma/service.sh*) return 0 ;;
        *) return 1 ;;
    esac
}

stop_daemon() { # pid
    kill -TERM "$1" 2>/dev/null || return 0
    waited=0
    while [ -d "/proc/$1" ] && [ "$waited" -lt "$STOP_WAIT_SECONDS" ]; do
        sleep 1
        waited=$((waited + 1))
    done
}

# Waits for a satsumad other than the old pid and reports what it says.
wait_for_daemon() { # old-pid
    waited=0
    while [ "$waited" -lt "$START_WAIT_SECONDS" ]; do
        if pid=$(daemon_pid) && [ "$pid" != "$1" ]; then
            echo "- satsumad $("$DAEMON" version 2>/dev/null | head -n 1) is running"
            return 0
        fi
        sleep 1
        waited=$((waited + 1))
    done
    echo "- satsumad is not up yet; the supervisor keeps starting it (logs: $SATSUMA/logs)"
}

case ${1:-} in
    '') restart_only=no ;;
    --restart-only) restart_only=yes ;;
    *)
        echo "usage: live-update.sh [--restart-only]"
        exit 2
        ;;
esac
[ -x "$DAEMON" ] || exit 0

if old=$(daemon_pid); then
    echo "- Restarting satsumad with the new version"
    stop_daemon "$old"
    wait_for_daemon "$old"
elif supervisor_alive; then
    echo "- satsumad is between restarts; its supervisor starts the new version"
elif [ "$restart_only" = yes ]; then
    echo "- Satsuma starts after the reboot"
    exit 0
else
    echo "- Starting Satsuma"
    sh "$MODDIR/service.sh" </dev/null >/dev/null 2>&1
    wait_for_daemon ''
fi
if [ "$restart_only" = yes ]; then
    echo "- The module scripts and the WebUI update after the next reboot"
fi
exit 0
