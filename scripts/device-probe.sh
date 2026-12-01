#!/system/bin/sh
# Device half of scripts/device-verify.sh. The host feeds it to root's sh on stdin (sh -s), so no
# copy of it ever sits in a directory another uid could write; every command prints raw daemon
# output or key=value lines for the host to judge.
#
#   ctl <method>                       satsumad ctl <method>, no params
#   diag | recover-clean               satsumad diag / satsumad recover-clean
#   set-mode <mode>                    settings.update with only the proxy mode changed
#   probe <uid> <ip> <port>            plain HTTP HEAD to ip:port as uid; prints connected=0|1
#   leak <uid> <ip> <port> <iface> <tcpdump|none>
#                                      the same probe while tcpdump watches iface for ip;
#                                      prints connected=0|1 and packets=<n>|unknown
#   kill <pid>                         SIGKILL
#   rules                              ip rule show for IPv4 and IPv6
#   link <name>                        exit 0 when the network interface exists
set -u

SATSUMAD=/data/adb/satsuma/bin/satsumad
# mktemp makes a fresh 0700 directory with an unguessable name: /data/local/tmp belongs to the
# shell uid, which could otherwise plant a symlink where root writes.
WORK_TEMPLATE=/data/local/tmp/satsuma-verify.XXXXXX
CONNECT_TIMEOUT=5
LINGER_AFTER_EOF=3
CAPTURE_SETTLE=1

# HEAD over toybox nc as another uid; any HTTP status line means the connection went through.
http_head() { # uid ip port
    request="printf 'HEAD / HTTP/1.0\\r\\nHost: $2\\r\\n\\r\\n'"
    su "$1" -c "$request | nc -w $CONNECT_TIMEOUT -q $LINGER_AFTER_EOF $2 $3" 2>/dev/null
}

probe() { # uid ip port
    if http_head "$1" "$2" "$3" | grep -q '^HTTP/'; then echo connected=1; else echo connected=0; fi
}

leak() { # uid ip port iface tcpdump
    if [ "$5" = none ]; then
        probe "$1" "$2" "$3"
        echo packets=unknown
        return
    fi
    work=$(mktemp -d "$WORK_TEMPLATE") || {
        echo packets=unknown
        return 1
    }
    capture="$work/capture.txt"
    "$5" -i "$4" -n -p -l "host $2" >"$capture" 2>/dev/null &
    sniffer=$!
    sleep "$CAPTURE_SETTLE"
    probe "$1" "$2" "$3"
    sleep "$CAPTURE_SETTLE"
    kill "$sniffer" 2>/dev/null
    wait "$sniffer" 2>/dev/null
    echo "packets=$(grep -c . "$capture")"
    rm -f "$capture"
    rmdir "$work"
}

# The daemon writes the top-level "mode" before split.mode (struct order), so the first match
# is the proxy mode.
set_mode() { # mode
    settings=$("$SATSUMAD" ctl settings.get | tr -d '\n') || return 1
    updated=$(printf '%s' "$settings" | sed 's/"mode"[[:space:]]*:[[:space:]]*"[a-z]*"/"mode":"'"$1"'"/')
    "$SATSUMAD" ctl settings.update "{\"settings\":$updated}"
}

case ${1:-} in
    ctl) "$SATSUMAD" ctl "$2" ;;
    diag) "$SATSUMAD" diag ;;
    recover-clean) "$SATSUMAD" recover-clean ;;
    set-mode) set_mode "$2" ;;
    probe) probe "$2" "$3" "$4" ;;
    leak) leak "$2" "$3" "$4" "$5" "$6" ;;
    kill) kill -9 "$2" ;;
    rules)
        ip rule show
        ip -6 rule show
        ;;
    link) ip link show "$2" >/dev/null 2>&1 ;;
    *)
        echo "unknown command: ${1:-}" >&2
        exit 2
        ;;
esac
