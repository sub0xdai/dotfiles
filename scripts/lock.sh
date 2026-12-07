#!/bin/bash
i3lock -n -f -e -c 000000 \
    --radius 120 \
    --ring-color=ffffff3e \
    --inside-color=00000000 \
    --line-color=ffffff00 \
    --keyhl-color=ffffff80 \
    --ringver-color=ffffff3e \
    --insidever-color=ffffff1c "$@"

if ! xrandr --listmonitors | grep -q 'HDMI-0'; then
    /home/m0xu/dotfiles/scripts/manage_monitors.sh &
fi
