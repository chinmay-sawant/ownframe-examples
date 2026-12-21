#!/bin/sh
# TEMPORARY. Build the ui-props check as a debug APK, and with "install" put it
# on the phone through the Windows adb.exe (this runs in WSL2).
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
android="$root/ui-props-temp/android"
aar="$android/uiprops/uiprops.aar"
apk="$android/app/build/outputs/apk/debug/app-debug.apk"
export ANDROID_HOME="${ANDROID_HOME:-$HOME/Android/Sdk}"
export PATH="$HOME/go/bin:$PATH"
cd "$root"
# Do not export GOWORK: gomobile builds in a temp module the workspace would disown.
# The committed go.work still applies from here, so local ownframe/blinkless are used.
ebitenmobile bind -target android/arm64 \
	-ldflags "-s -w -extldflags '-Wl,-z,max-page-size=16384 -Wl,-z,common-page-size=16384'" \
	-javapkg com.chinmaysawant.uiprops \
	-o "$aar" ./ui-props-temp/mobile
(cd "$android" && ./gradlew --no-daemon :app:assembleDebug)
echo "APK: $apk"
if [ "${1:-}" = "install" ]; then
	# Set ADB to the Windows adb.exe when running in WSL2, for example
	# ADB=/mnt/c/Users/<you>/AppData/Local/Android/Sdk/platform-tools/adb.exe
	adb=${ADB:-adb}
	install_path=$apk
	case "$adb" in
	*.exe) install_path=$(wslpath -w "$apk") ;;
	esac
	"$adb" install -r "$install_path"
fi
