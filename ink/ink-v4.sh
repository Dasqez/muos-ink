#!/bin/sh
app='/mnt/mmc/MUOS/application/Ink Index'
[ -f "$app/ink-index" ] || exit 1
chmod +x "$app/ink-index" /mnt/mmc/MUOS/application/Scrappy/.scrappy/bin/Skyscraper.aarch64 2>/dev/null || :
mkdir -p /tmp/ink41
if [ "$MUOS_HOOK_EVENT" = startup ] && [ ! -e "$app/.transition-before" ]; then
 . /opt/muos/script/var/func.sh
 case "$(GET_VAR config theme/active)" in
  *"Sage Ink"*|*"Monochrome Paper"*)
   prev=$(GET_VAR config visual/boxarttransition)
   case "$prev" in
    ''|*[!0-9]*) ;;
    *) printf '%s\n' "$prev" > "$app/.transition-before" && SET_VAR config visual/boxarttransition 13 ;;
   esac ;;
 esac
fi
case "$MUOS_HOOK_EVENT" in
 startup|awake|network_connect) date +%s > "/tmp/ink41/$MUOS_HOOK_EVENT" ;;
esac
hub='/mnt/mmc/MUOS/application/Ink Library/ink-hub'
if [ -f "$hub" ]; then
 chmod +x "$hub" 2>/dev/null || :
 setsid "$hub" </dev/null >/tmp/ink41/hub.log 2>&1 &
fi
exec "$app/ink-index"

