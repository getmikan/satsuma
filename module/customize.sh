# Sourced by the module installer of Magisk, KernelSU and APatch, which set
# MODPATH, ARCH, API and BOOTMODE and provide ui_print, abort and set_perm. It
# installs satsumad and the Citrus core into /data/adb/satsuma, keeps the state
# (settings, profiles, the age key) of an earlier install, installs the app
# that comes in the zip and puts an update to work without a reboot where the
# root manager allows it (live-update.sh).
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
make_dir "$SATSUMA/app" 0700 0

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

# The app waits in /data/adb/satsuma until install-app.sh got it installed.
if [ -f "$MODPATH/app/satsuma.apk" ]; then
    cp -f "$MODPATH/app/satsuma.apk" "$SATSUMA/app/satsuma.apk" || abort "! Cannot copy the app"
    chown 0:0 "$SATSUMA/app/satsuma.apk"
    chmod 0600 "$SATSUMA/app/satsuma.apk"
fi

# The binaries and the app live in /data/adb/satsuma; the module keeps only
# its scripts and the WebUI.
rm -rf "${MODPATH:?}/bin" "${MODPATH:?}/ui" "${MODPATH:?}/app"

set_perm_recursive "$MODPATH" 0 0 0755 0644
for script in post-fs-data.sh service.sh action.sh uninstall.sh install-app.sh live-update.sh; do
    set_perm "$MODPATH/$script" 0 0 0755
done

# BOOTMODE: installed from the root manager on a running Android, not from
# recovery, where service.sh installs the app after the boot.
if [ "$BOOTMODE" = true ]; then
    sh "$MODPATH/install-app.sh" || true
fi

# KernelSU swaps the module in right after this script and runs
# live-update.sh, https://kernelsu.org/guide/module.html#hot-install
# Magisk and APatch only swap it on the next boot.
if [ "${KSU_HAS_HOT_INSTALL:-false}" = true ]; then
    export MODULE_HOT_INSTALL_REQUEST=true
    export MODULE_HOT_RUN_SCRIPT=live-update.sh
    ui_print "- KernelSU applies this version right away: no reboot needed"
elif [ "$BOOTMODE" = true ]; then
    sh "$MODPATH/live-update.sh" --restart-only
else
    ui_print "- Satsuma is installed; it starts after the reboot"
fi
