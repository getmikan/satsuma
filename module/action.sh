#!/system/bin/sh
# The Action button of the root manager: turns the proxy on or off and shows
# the state. The guard of locked apps stays up either way.

DAEMON=/data/adb/satsuma/bin/satsumad

# json_field name json: the value of a top-level string field of the
# daemon's compact JSON (enough for its enums).
json_field() {
    printf '%s' "$2" | sed -n "s/.*[{,]\"$1\":\"\([^\"]*\)\".*/\1/p"
}

if ! status=$("$DAEMON" ctl daemon.status 2>&1); then
    echo "Satsuma: the daemon is not running ($status)"
    exit 1
fi
case $(json_field state "$status") in
    running | starting | restarting | paused) method=proxy.stop ;;
    *) method=proxy.start ;;
esac
echo "Satsuma: $method"
if ! status=$("$DAEMON" ctl "$method" 2>&1); then
    echo "Satsuma: $method failed: $status"
    exit 1
fi
echo "state:          $(json_field state "$status")"
echo "mode:           $(json_field mode "$status")"
echo "effective mode: $(json_field effective_mode "$status")"
reason=$(json_field reason "$status")
if [ -n "$reason" ]; then
    echo "reason:         $reason"
fi
