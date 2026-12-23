#!/bin/bash
# HELP: Ink Index
# ICON: explore
# GRID: Ink Index
set -e
cd "$(dirname "$0")"
if [ "$1" = "--fixture" ]; then
 catdir="$2"; shift 2; roots=("$@")
else
 . /opt/muos/script/var/func.sh
 catdir=/run/muos/storage/info/catalogue
 roots=("$(GET_VAR device storage/rom/mount)/ROMS" /mnt/mmc/ROMS /mnt/sdcard/ROMS /mnt/usb/ROMS)
fi
exec >index.log 2>&1
export LC_ALL=C
w=$(sed -n 's/^WIDTH=\([0-9]*\).*/\1/p' "$catdir/Folder.ini" | head -1)
case "$w" in 640|720) ;; *) echo "Install Ink catalogue first"; exit 1;; esac
folder="$catdir/Folder"
grep -q "^FOLDER=InkV3_$w" "$catdir/Folder.ini" || exit 1
mkdir -p "$folder/box" "$folder/InkHigh_$w" "$folder/InkLow_$w" "$folder/InkNext_$w"
declare -A seen cnt
for root in "${roots[@]}"; do
 [ -d "$root" ] || continue
 real=$(cd "$root"; pwd -P)
 [ -z "${seen[$real]}" ] || continue
 seen[$real]=1
 for path in "$root"/*; do
  [ -d "$path" ] || continue
  name=${path##*/}
  [[ "$name" != *$'\n'* ]] || continue
  [[ "$name" != *'|'* ]] || continue
  n=$(find "$path" -type f ! -path '*/.*' | grep -Eic '\.(gb|gbc|gba|nes|fds|sfc|smc|z64|v64|n64|nds|iso|cso|chd|pbp|cue|m3u|md|gen|smd|gdi|cdi|zip|7z|neo|p8|p8.png|sh|unf|unif|dsi|32x)$' || :)
  cnt[$name]=$(( ${cnt[$name]:-0} + n ))
 done
done
mapfile -t dirs < <(printf '%s\n' "${!cnt[@]}" | sed '/^$/d' | sort -f)
lookup(){ awk -F'|' -v key="$1" 'tolower($1)==tolower(key){print $2; exit}' aliases.txt; }
for ((i=0;i<${#dirs[@]};i++)); do
 name=${dirs[$i]}
 sys=$(lookup "$name")
 [ -n "$sys" ] || continue
 [ -f "$folder/InkV3_$w/$name.png" ] || cp "$folder/InkV3_$w/$sys.png" "$folder/InkV3_$w/$name.png"
 [ -f "$folder/box/$name.png" ] || cp blank.png "$folder/box/$name.png"
 n=${cnt[$name]}
 echo "$name $n"
 if ((n>9999)); then
  cp blank.png "$folder/InkHigh_$w/$name.png"; cp "$w/overflow.png" "$folder/InkLow_$w/$name.png"
 else
  cp "$w/High$((n/100)).png" "$folder/InkHigh_$w/$name.png"
  cp "$w/Low$((n%100)).png" "$folder/InkLow_$w/$name.png"
 fi
 next=$(lookup "${dirs[$(((i+1)%${#dirs[@]}))]}")
 src=blank.png
 if [[ -n "$next" ]] ; then if ((${#dirs[@]}>1)); then src="$w/$next.png"; fi; fi
 cp "$src" "$folder/InkNext_$w/$name.png"
done
echo "Indexed ${#dirs[@]} folders"

