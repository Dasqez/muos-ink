#!/bin/sh
# HELP: Ink Monitor
# ICON: inkmonitor
# GRID: Ink Monitor
. /opt/muos/script/var/func.sh
base='/mnt/mmc/MUOS/application'
ui="$base/Ink Monitor"
bin="$base/Scrappy/.scrappy/bin"
index="$base/Ink Index"
size="$(GET_VAR device mux/width)x$(GET_VAR device mux/height)"
theme="$(GET_VAR config theme/active)"
hooks="$(GET_VAR config settings/advanced/user_init)"
mkdir -p /tmp/ink41
chmod +x "$index/ink-index" "$bin/love" "$bin/Skyscraper.aarch64" 2>/dev/null || :
hub='/mnt/mmc/MUOS/application/Ink Library/ink-hub'
if [ -f "$hub" ]; then
 chmod +x "$hub" 2>/dev/null || :
 setsid "$hub" </dev/null >/tmp/ink41/hub.log 2>&1 &
fi
setsid "$index/ink-index" </dev/null >/dev/null 2>&1 &
if command -v SETUP_APP >/dev/null 2>&1; then
 SETUP_STAGE_OVERLAY
 APP_BIN="$bin/love"
 SETUP_APP love ""
else
 SETUP_SDL_ENVIRONMENT
fi
cd "$ui" || exit 1
export SDL_GAMECONTROLLERCONFIG_FILE=/usr/lib/gamecontrollerdb.txt
export LD_LIBRARY_PATH="/usr/lib:/usr/lib/aarch64-linux-gnu:$bin/libs.aarch64"
export HOME="$ui" XDG_DATA_HOME="$ui"
SET_VAR system foreground_process love
"$bin/love" . "$size" "$theme" "$hooks" >"$ui/monitor.log" 2>&1
