#!/usr/bin/env bash
set -euo pipefail

SGREP="${SGREP:-$HOME/.cargo/bin/sgrep}"

usage() {
  printf 'usage: __sgrep.sh [-n N] [--model auto|code|text] [--stdin] [--no-cache]\n' >&2
  printf '                   <query> [path]\n' >&2
  exit 2
}

(( $# >= 1 )) || usage
[[ -x "$SGREP" ]] || { printf 'sgrep not executable at %s\n' "$SGREP" >&2; exit 2; }

COUNT=8
MODEL=""
STDIN_MODE=0
NOCACHE=0
while (( $# > 0 )); do
  case "$1" in
    -n) [[ -n "${2:-}" ]] || usage; COUNT="$2"; shift 2 ;;
    --model) [[ -n "${2:-}" ]] || usage; MODEL="$2"; shift 2 ;;
    --stdin) STDIN_MODE=1; shift ;;
    --no-cache) NOCACHE=1; shift ;;
    -*) usage ;;
    *) break ;;
  esac
done

QUERY="${1:-}"
[[ -n "$QUERY" ]] || usage
shift

ARGS=(-n "$COUNT" --json --explain)
if [[ -n "$MODEL" ]]; then
  ARGS+=(--model "$MODEL")
fi
if (( NOCACHE )); then
  ARGS+=(--no-cache)
fi

if (( STDIN_MODE )); then
  RAW=$("$SGREP" "${ARGS[@]}" "$QUERY" --stdin || true)
else
  RAW=$("$SGREP" "${ARGS[@]}" "$QUERY" "${1:-.}" || true)
fi

HITS=$(printf '%s' "$RAW" | jq 'length')
if (( HITS == 0 )); then
  printf 'no passage\n' >&2
  exit 1
fi

printf '%s' "$RAW" | jq -r '
  def fused: if .scores.fused == null then "?" else (.scores.fused * 1000 | round / 1000) end;
  .[] | "\(.path):\(.start)-\(.end) fused=\(fused)\n\(.content)"'
