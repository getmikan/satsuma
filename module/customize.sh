# Sourced by the module installer of Magisk, KernelSU and APatch, which set
# MODPATH, ARCH and API and provide ui_print, abort and set_perm. It installs
# satsumad and the Citrus core into /data/adb/satsuma and keeps the state
# (settings, profiles, the age key) of an earlier install.
# shellcheck shell=sh

SATSUMA=/data/adb/satsuma
CORE_GID=3005
MIN_API=31

case "$ARCH" in
    arm64) ABI=arm64-v8a ;;
    arm) ABI=armeabi-v7a ;;
    *) abort "! Satsuma supports arm64 and arm devices, not $ARCH" ;;
esac
if [ "$API" -lt "$MIN_API" ]; then
    abort "! Satsuma needs Android 12 (API $MIN_API) or newer, this is API $API"
fi
for binary in satsumad citrus; do
    [ -f "$MODPATH/bin/$ABI/$binary" ] || abort "! The zip has no $binary for $ABI"
done

ui_print "- Preparing $SATSUMA"
# mode owner group: the daemon resets them on every start as well.
make_dir() {
    mkdir -p "$1" || abort "! Cannot create $1"
    chmod "$2" "$1"
    chown "0:$3" "$1"
}
make_dir "$SATSUMA" 0700 0
make_dir "$SATSUMA/bin" 0700 0
make_dir "$SATSUMA/run" 0750 "$CORE_GID"
make_dir "$SATSUMA/state" 0700 0
make_dir "$SATSUMA/state/profiles" 0700 0
make_dir "$SATSUMA/citrus" 0750 "$CORE_GID"
make_dir "$SATSUMA/citrus/ui" 0750 "$CORE_GID"
make_dir "$SATSUMA/logs" 0750 0

# A new binary lands next to the old one and replaces it with one rename, so
# a running daemon or core is never left with half a file.
install_binary() {
    tmp="$SATSUMA/bin/.$1.new"
    cp -f "$MODPATH/bin/$ABI/$1" "$tmp" || abort "! Cannot copy $1"
    chown 0:0 "$tmp"
    chmod 0700 "$tmp"
    mv -f "$tmp" "$SATSUMA/bin/$1" || abort "! Cannot install $1"
}
ui_print "- Installing satsumad and the Citrus core for $ABI"
install_binary satsumad
install_binary citrus

if [ -d "$MODPATH/ui/zashboard" ]; then
    ui_print "- Installing zashboard"
    staging="$SATSUMA/citrus/ui/.zashboard.new"
    rm -rf "$staging"
    cp -R "$MODPATH/ui/zashboard" "$staging" || abort "! Cannot copy zashboard"
    chown -R "0:$CORE_GID" "$staging"
    rm -rf "$SATSUMA/citrus/ui/zashboard"
    mv "$staging" "$SATSUMA/citrus/ui/zashboard" || abort "! Cannot install zashboard"
fi

if [ -f "$SATSUMA/state/settings.json" ]; then
    ui_print "- Keeping the existing settings and profiles"
fi

# The binaries live in /data/adb/satsuma; the module keeps only its scripts
# and the WebUI.
rm -rf "${MODPATH:?}/bin" "${MODPATH:?}/ui"

set_perm_recursive "$MODPATH" 0 0 0755 0644
for script in post-fs-data.sh service.sh action.sh uninstall.sh; do
    set_perm "$MODPATH/$script" 0 0 0755
done
ui_print "- Satsuma is installed; it starts after the reboot"
