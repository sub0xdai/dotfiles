#!/bin/bash

detect_monitors() {
    DP1_ACTIVE=$(xrandr | grep -c "^DP-1 connected")
    HDMI0_ACTIVE=$(xrandr | grep -c "^HDMI-0 connected")

    if [ "$DP1_ACTIVE" -eq 1 ] && [ "$HDMI0_ACTIVE" -eq 1 ]; then
        echo "dual"
    elif [ "$DP1_ACTIVE" -eq 1 ] || [ "$HDMI0_ACTIVE" -eq 1 ]; then
        echo "single"
    else
        echo "none"
    fi
}

wait_for_monitors() {
    for _ in 1 2 3 4 5 6 7 8 9 10; do
        if [ "$(detect_monitors)" = "dual" ]; then
            return 0
        fi
        sleep 0.5
    done
}

setup_dual_monitors() {
    echo "Setting up dual monitor workspace layout..."

    xrandr --output HDMI-0 --primary --mode 3840x2160 \
        --output DP-1 --mode 1920x1080 --left-of HDMI-0

    i3-msg "workspace 1; move workspace to output DP-1"
    i3-msg "workspace 9; move workspace to output DP-1"
    i3-msg "workspace 0; move workspace to output DP-1"

    for ws in 2 3 4 5 6 7 8; do
        i3-msg "workspace $ws; move workspace to output HDMI-0"
    done

    i3-msg "workspace 1"
}

setup_single_monitor() {
    echo "Setting up single monitor workspace layout..."

    DP1_ACTIVE=$(xrandr | grep -c "^DP-1 connected")
    HDMI0_ACTIVE=$(xrandr | grep -c "^HDMI-0 connected")

    if [ "$DP1_ACTIVE" -eq 1 ]; then
        xrandr --output DP-1 --primary --mode 1920x1080 --output HDMI-0 --off
        PRIMARY_OUTPUT="DP-1"
    elif [ "$HDMI0_ACTIVE" -eq 1 ]; then
        xrandr --output HDMI-0 --primary --mode 3840x2160 --output DP-1 --off
        PRIMARY_OUTPUT="HDMI-0"
    fi

    for ws in 1 2 3 4 5 6 7 8 9 0; do
        i3-msg "workspace $ws; move workspace to output $PRIMARY_OUTPUT"
    done

    i3-msg "workspace 1"
}

main() {
    wait_for_monitors
    MONITOR_CONFIG=$(detect_monitors)

    case $MONITOR_CONFIG in
        "dual")
            setup_dual_monitors
            ;;
        "single")
            setup_single_monitor
            ;;
        "none")
            echo "No monitors detected!"
            exit 1
            ;;
    esac

    feh --randomize --bg-scale ~/Pictures/Wallpapers/*
}

main
