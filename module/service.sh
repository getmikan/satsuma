#!/system/bin/sh
# Starts satsumad once the boot completed and restarts it when it dies, with
# an exponential backoff that a long enough run resets. Nothing is started,
# or restarted, while the module is disabled or marked for removal.

MODDIR=${0%/*}
SATSUMA=/data/adb/satsuma
DAEMON=$SATSUMA/bin/satsumad
STDERR_LOG=$SATSUMA/logs/satsumad.stderr
SUPERVISOR_PID=$SATSUMA/run/supervisor.pid
APP_LOG=$SATSUMA/logs/install-app.log
BOOT_POLL_SECONDS=2
BACKOFF_MIN_SECONDS=1
BACKOFF_MAX_SECONDS=60
# A run this long counts as healthy: the next crash starts the backoff over.
STABLE_SECONDS=60
# stderr only carries what the daemon could not log itself (Go panics).
STDERR_MAX_BYTES=1048576

module_active() {
    [ ! -f "$MODDIR/disable" ] && [ ! -f "$MODDIR/remove" ]
}

rotate_stderr() {
    [ -f "$STDERR_LOG" ] || return 0
    size=$(wc -c <"$STDERR_LOG")
    if [ "$size" -gt "$STDERR_MAX_BYTES" ]; then
        mv -f "$STDERR_LOG" "$STDERR_LOG.1"
    fi
}

# A daemon that died (OOM, SIGKILL, panic) leaves its proxy rules pointing at a
# core that is gone: ordinary apps would sit in a black hole for the whole
# backoff. recover-clean removes them and keeps the lock (satsuma_guard).
recover_clean() {
    "$DAEMON" recover-clean >>"$STDERR_LOG" 2>&1 || true
}

supervise() {
    backoff=$BACKOFF_MIN_SECONDS
    while module_active; do
        mkdir -p "${STDERR_LOG%/*}"
        rotate_stderr
        started=$(date +%s)
        "$DAEMON" run >>"$STDERR_LOG" 2>&1
        status=$?
        ran=$(($(date +%s) - started))
        echo "$(date) satsumad exited with $status after ${ran}s" >>"$STDERR_LOG"
        if [ "$ran" -ge "$STABLE_SECONDS" ]; then
            backoff=$BACKOFF_MIN_SECONDS
        fi
        if [ "$status" -ne 0 ] || ! module_active; then
            recover_clean
        fi
        module_active || break
        sleep "$backoff"
        backoff=$((backoff * 2))
        if [ "$backoff" -gt "$BACKOFF_MAX_SECONDS" ]; then
            backoff=$BACKOFF_MAX_SECONDS
        fi
    done
}

[ -x "$DAEMON" ] || exit 0
until [ "$(getprop sys.boot_completed)" = 1 ]; do
    sleep "$BOOT_POLL_SECONDS"
done
supervise &
# live-update.sh checks it before it starts a supervisor of its own.
echo $! >"$SUPERVISOR_PID"
# An app that came in the zip but could not be installed then (an install
# from recovery, a busy package manager) is installed now.
sh "$MODDIR/install-app.sh" >"$APP_LOG" 2>&1 &
