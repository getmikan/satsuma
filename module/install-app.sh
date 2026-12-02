#!/system/bin/sh
# Installs the app that came in the module zip. customize.sh stages it as
# /data/adb/satsuma/app/satsuma.apk and runs this once Android is up; after an
# install from recovery service.sh runs it when the boot completed. The app is
# never uninstalled and never downgraded, so it always keeps its data.

SATSUMA=/data/adb/satsuma
APK=$SATSUMA/app/satsuma.apk
# system_server reads the file: /data/adb is closed to it, /data/local/tmp is
# where adb puts APKs as well.
TMP_APK=/data/local/tmp/satsuma-module-$$.apk

[ -f "$APK" ] || exit 0
if [ "$(getprop sys.boot_completed)" != 1 ] || ! command -v pm >/dev/null 2>&1; then
    echo "- The Satsuma app is installed after the boot"
    exit 0
fi

if ! cp -f "$APK" "$TMP_APK" || ! chmod 0644 "$TMP_APK"; then
    rm -f "$TMP_APK"
    echo "! Cannot copy the app to /data/local/tmp; the module tries again after the next reboot"
    exit 1
fi
result=$(pm install -r "$TMP_APK" 2>&1)
rm -f "$TMP_APK"
case $result in
    *Success*)
        rm -f "$APK"
        echo "- The Satsuma app is installed"
        ;;
    *INSTALL_FAILED_VERSION_DOWNGRADE*)
        rm -f "$APK"
        echo "- A newer Satsuma app is already installed; it stays"
        ;;
    *INSTALL_FAILED_UPDATE_INCOMPATIBLE*)
        # Kept: once the user removes the other build, the next boot installs this one.
        echo "! The installed Satsuma app is signed with another key (a debug build against a release build)."
        echo "! It stays as it is, with its data. To switch, uninstall the app and reboot: the module then installs its own."
        exit 1
        ;;
    *)
        echo "! The app was not installed: $result"
        echo "! The module tries again after the next reboot"
        exit 1
        ;;
esac
