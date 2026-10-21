#!/usr/bin/env bash
set -euo pipefail

LOG="${1:-.prolong/log.txt}"

if [[ ! -f "$LOG" ]]; then
  printf 'prolong: no log at %s\n' "$LOG" >&2
  exit 1
fi

printf 'time\tdecision\n'
awk '
  /^\[[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}\] DEC: / {
    stamp = substr($0, 2, 16)
    text = substr($0, 25)
    gsub(/\t/, " ", text)
    printf "%s\t%s\n", stamp, text
    count++
  }
  END { if (count == 0) printf "prolong: no DEC entries in the log\n" > "/dev/stderr" }
' "$LOG"
