#!/bin/bash
set -euo pipefail

PROFILE="$HOME/.mozilla/firefox/pentest"
NSSDB="sql:$PROFILE"

[ -f "$PROFILE/cert9.db" ] || certutil -N --empty-password -d "$NSSDB"

import_ca() {
  local name="$1" url="$2"
  local der
  der=$(mktemp)
  if ! curl -sf --max-time 5 "$url" -o "$der"; then
    rm -f "$der"
    echo "skip   $name (no proxy answering at $url)"
    return 0
  fi
  certutil -D -n "$name" -d "$NSSDB" 2>/dev/null || true
  certutil -A -n "$name" -t "C,," -i "$der" -d "$NSSDB"
  rm -f "$der"
  echo "trust  $name"
}

import_ca "Burp CA" "http://127.0.0.1:8080/cert"

certutil -L -d "$NSSDB"
