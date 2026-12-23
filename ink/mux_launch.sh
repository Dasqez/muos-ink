#!/bin/sh
# HELP: Ink Index
# ICON: inkindex
# GRID: Ink Index
app='/mnt/mmc/MUOS/application/Ink Index'
[ -f "$app/ink-index" ] || exit 1
chmod +x "$app/ink-index" /mnt/mmc/MUOS/application/Scrappy/.scrappy/bin/Skyscraper.aarch64 2>/dev/null || :
setsid "$app/ink-index" manual </dev/null >/dev/null 2>&1 &
exit 0
