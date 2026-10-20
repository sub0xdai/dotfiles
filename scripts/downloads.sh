#!/usr/bin/env bash
set -euo pipefail

SRC="${1:-$HOME/Downloads}"
PDF_DIR="$HOME/3-resources/library/inbox"
IMG_DIR="$HOME/Pictures"
AV_DIR="$HOME/Pictures/audio"
LOCK="${XDG_RUNTIME_DIR:-/tmp}/downloads-sort.lock"

log() { printf '%s %s\n' "$(date '+%F %T')" "$*"; }

[ -d "$SRC" ] || { log "no such source dir: $SRC"; exit 1; }
mkdir -p "$PDF_DIR" "$IMG_DIR" "$AV_DIR"

exec 9>"$LOCK"
flock -n 9 || { log "previous run still active, skipping"; exit 0; }

mapfile -d '' -t files < <(find "$SRC" -maxdepth 1 -type f \
  ! -iname '*.crdownload' ! -iname '*.part' ! -iname '*.tmp' \
  ! -iname '*.download' ! -iname '*.opdownload' -print0)

moved=0
kept=0
skipped=0

for f in "${files[@]}"; do
  name="${f##*/}"
  ext="${name##*.}"
  ext="${ext,,}"
  case "$ext" in
    pdf) dest="$PDF_DIR" ;;
    png | jpg | jpeg | webp | gif | svg | bmp | tif | tiff) dest="$IMG_DIR" ;;
    mp4 | mkv | mov | webm | avi | mp3 | flac | wav | ogg | m4a | opus) dest="$AV_DIR" ;;
    *)
      skipped=$((skipped + 1))
      continue
      ;;
  esac
  if [ -e "$dest/$name" ]; then
    log "keep, name exists: $name"
    kept=$((kept + 1))
    continue
  fi
  if mv -n -- "$f" "$dest/"; then
    [ -f "$dest/$name" ] || { log "vanished after move: $name"; continue; }
    log "moved: $name -> $dest"
    moved=$((moved + 1))
  else
    log "move failed: $name"
  fi
done

log "done: moved=$moved kept=$kept skipped=$skipped"
