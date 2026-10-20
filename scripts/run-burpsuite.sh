#!/bin/bash
set -euo pipefail

XAUTH=$(mktemp)
trap 'rm -f "$XAUTH"' EXIT
xauth nlist "${DISPLAY:?DISPLAY is not set}" | sed -e 's/^..../ffff/' | xauth -f "$XAUTH" nmerge -

mkdir -p "$HOME/burp_data/config" "$HOME/burp_data/project"

podman run --rm \
  --network=host \
  --userns=keep-id:uid=101,gid=101 \
  -v "/tmp/.X11-unix:/tmp/.X11-unix" \
  -e "DISPLAY=$DISPLAY" \
  -e "XAUTHORITY=/home/burp/.Xauthority" \
  -v "$XAUTH:/home/burp/.Xauthority:ro" \
  -v "$HOME/burp_data/config:/home/burp/config" \
  -v "$HOME/burp_data/project:/home/burp/project" \
  --name burp-suite docker.io/hexcowboy/burpsuite
