#!/system/bin/sh
# Runs when the module is removed: stops the daemon, removes every rule of
# Satsuma (the proxy and the guard) and deletes /data/adb/satsuma.

SATSUMA=/data/adb/satsuma
DAEMON=$SATSUMA/bin/satsumad
LOCK=$SATSUMA/run/satsumad.lock
STOP_WAIT_SECONDS=10

# The daemon writes its pid into the lock file it holds; only a process that
# runs our binary is signalled, never anything matched by name.
stop_daemon() {
    [ -f "$LOCK" ] || return 0
    pid=$(cat "$LOCK" 2>/dev/null)
    case $pid in '' | *[!0-9]*) return 0 ;; esac
    exe=$(readlink "/proc/$pid/exe" 2>/dev/null)
    [ "$exe" = "$DAEMON" ] || [ "$exe" = "$DAEMON (deleted)" ] || return 0
    kill -TERM "$pid" 2>/dev/null || return 0
    waited=0
    while [ -d "/proc/$pid" ] && [ "$waited" -lt "$STOP_WAIT_SECONDS" ]; do
        sleep 1
        waited=$((waited + 1))
    done
}

stop_daemon
if [ -x "$DAEMON" ]; then
    "$DAEMON" recover-clean --all >/dev/null 2>&1 || echo "satsuma: some rules could not be removed; a reboot clears them"
fi
rm -rf "$SATSUMA"
