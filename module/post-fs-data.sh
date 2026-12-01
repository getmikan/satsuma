#!/system/bin/sh
# Raises the Anti-Leak Lock from the saved state before Zygote starts any app.
# post-fs-data blocks the boot while it runs: satsumad early-guard needs no
# network and no core and gives up after 3 seconds. It never fails the boot.

SATSUMA=/data/adb/satsuma
DAEMON=$SATSUMA/bin/satsumad
LOG=$SATSUMA/logs/early-guard.log

[ -x "$DAEMON" ] || exit 0
# A failed redirection would skip the command, so the log never decides
# whether the guard comes up.
if mkdir -p "${LOG%/*}" 2>/dev/null && : >"$LOG" 2>/dev/null; then
    # Only the last run is kept.
    "$DAEMON" early-guard >"$LOG" 2>&1 || echo "early-guard exited with $?" >>"$LOG"
else
    "$DAEMON" early-guard >/dev/null 2>&1
fi
exit 0
