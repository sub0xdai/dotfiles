# Arch System State & Wayland Migration Map

- Host: `sub0x` (kernel `7.3.7-arch1-1`)
- Dotfiles: `/home/m0xu/dotfiles` @ `f9e489f`
- Native explicit packages: 209
- AUR packages: 29
- Stow packages: 32
- Blood: `blood 0.0.27 (#b574eb11, store vintage #b6a0044a)`
- Pi harness: `bfb94ba` (9 packages)
- Agy n0x-harness: true (40 active skills)

## Wayland (Sway) Migration Audit

### Swap for Wayland equivalents

| Source | Item | Wayland Replacement | Notes |
|---|---|---|---|
| pacman | `copyq` | wl-clipboard + cliphist | Wayland clipboard |
| pacman | `dmenu` | fuzzel or wmenu | Native Wayland menu |
| pacman | `feh` | swaybg or swww | Wayland wallpaper daemon |
| pacman | `flameshot` | grim + slurp + satty | Wayland screenshots |
| pacman | `i3-wm` | sway | Drop-in i3-compatible Wayland compositor |
| pacman | `i3blocks` | waybar | Native Wayland status bar |
| pacman | `i3status` | waybar | Native Wayland status bar |
| pacman | `lightdm` | greetd + tuigreet | Wayland display manager |
| pacman | `polybar` | waybar | Native Wayland status bar |
| pacman | `rofi` | rofi-wayland or fuzzel | Native Wayland launcher |
| pacman | `xclip` | wl-clipboard + cliphist | Wayland clipboard |
| pacman | `xorg-xrandr` | kanshi + wlr-randr | Wayland output profiles |
| aur | `espanso-x11-bin` | espanso-wayland | Wayland text expander |
| aur | `i3lock-color` | swaylock-effects | Wayland screen locker |
| aur | `lightdm-webkit-theme-aether` | greetd + tuigreet | Wayland display manager |
| aur | `xidlehook` | swayidle | Wayland idle daemon |
| stow | `espanso` | espanso-wayland | Keep matches; switch package to espanso-wayland |
| stow | `flameshot` | grim + slurp + satty | Replace X11 screenshot config |
| stow | `i3` | sway | Port ~/.config/i3/config to ~/.config/sway/config |
| stow | `polybar` | waybar | Replace polybar bars with waybar config + style.css |
| stow | `rofi` | fuzzel or rofi-wayland | Update launcher theme for Wayland |
| stow | `screenlayout` | kanshi | Replace xrandr scripts with kanshi output profiles |
| script | `betterlock_single_display.sh` | swaylock | Replace i3lock wrapper with swaylock |
| script | `custom_flameshot.sh` | grim + slurp | Replace X11 flameshot capture |
| script | `lock.sh` | swaylock | Replace i3lock wrapper with swaylock |
| script | `manage_monitors.sh` | kanshi / wlr-randr | Replace xrandr monitor layout |
| script | `wallpaper.sh` | swaybg / swww | Replace feh/xwallpaper command |
| script | `xautolock_wrapper.sh` | swayidle | Replace xautolock with swayidle |
| i3-exec | `exec_always --no-startup-id ~/dotfiles/scripts/manage_monitors.sh` | kanshi | Automatic Wayland output hotplug profiles |
| i3-exec | `exec_always --no-startup-id xsetroot -cursor_name left_ptr` | seat * xcursor_theme | Set cursor size/theme natively in sway config |
| i3-exec | `exec_always --no-startup-id echo "Xcursor.size: 24" > ~/.Xresources` | seat * xcursor_theme | Set cursor size/theme natively in sway config |
| i3-exec | `exec_always --no-startup-id xrdb -merge ~/.Xresources` | seat * xcursor_theme | Set cursor size/theme natively in sway config |
| i3-exec | `exec_always --no-startup-id sleep 0.5 && xmodmap ~/.xmodmap` | input type:keyboard | Set repeat_delay, repeat_rate, xkb_options in sway |
| i3-exec | `exec_always --no-startup-id xset r rate 200 40` | input type:keyboard | Set repeat_delay, repeat_rate, xkb_options in sway |
| i3-exec | `exec --no-startup-id dbus-update-activation-environment --systemd DISPLAY` | WAYLAND_DISPLAY XDG_CURRENT_DESKTOP=sway | Export Wayland env to systemd |
| i3-exec | `exec --no-startup-id flameshot` | grim + slurp + satty | Bind screenshot keys directly in sway |
| i3-exec | `exec --no-startup-id copyq` | wl-paste --watch cliphist store | Wayland clipboard history daemon |
| i3-exec | `exec_always --no-startup-id killall polybar` | waybar | Launch waybar via sway bar_command or exec |
| i3-exec | `exec_always --no-startup-id ~/.config/polybar/launch_polybar.sh` | waybar | Launch waybar via sway bar_command or exec |
| i3-exec | `exec --no-startup-id xset s off -dpms` | swayidle + swaylock | Handle DPMS and idle lock in swayidle |
| i3-exec | `exec --no-startup-id xidlehook \` | swayidle + swaylock | Handle DPMS and idle lock in swayidle |

### Drop (X11-only)

| Source | Item | Reason |
|---|---|---|
| pacman | `picom` | Wayland compositors handle compositing natively |
| pacman | `xorg-server-xvfb` | Xorg server or video driver not needed on Wayland |
| pacman | `xorg-xev` | X11-only utility; configure via sway input/output/exec |
| pacman | `xorg-xhost` | Xorg server or video driver not needed on Wayland |
| pacman | `xorg-xinit` | X11-only utility; configure via sway input/output/exec |
| stow | `picom` | No separate compositor needed under Sway |
| stow | `xresources` | Move cursor/DPI/font settings into sway + ghostty |
| i3-exec | `exec_always --no-startup-id picom -b --config ~/.config/picom/picom.conf` | Compositor built into Sway |

## Stow Packages (32)

- `alacritty`
- `astro`
- `atuin`
- `bash`
- `btop`
- `cheat`
- `dunst`
- `espanso`
- `eza`
- `fastfetch`
- `flameshot`
- `gammastep`
- `ghostty`
- `herdr`
- `i3`
- `lazygit`
- `micro`
- `nvim`
- `pgcli`
- `picom`
- `polybar`
- `rofi`
- `screenlayout`
- `sioyek`
- `starship`
- `systemd`
- `tmux`
- `tuicr`
- `typst`
- `xresources`
- `zed`
- `zsh`

## AUR Packages (29)

- `arc-gtk-theme`
- `beads-rust-bin`
- `cglm`
- `elan-lean`
- `espanso-x11-bin`
- `foundry-bin`
- `ghgrab-bin`
- `gnu-netcat`
- `gtk-engine-murrine`
- `i3lock-color`
- `infisical-bin`
- `libclipboard-git`
- `lightdm-webkit-theme-aether`
- `limusic-bin`
- `localsend`
- `obs-multi-rtmp`
- `obsidian-bin`
- `pandoc-bin`
- `python-jupytext`
- `redli-bin`
- `sesh-bin`
- `sioyek-git`
- `snapd`
- `snitch-bin`
- `themix-gui-git`
- `vagrant`
- `xidlehook`
- `yay-bin`
- `zen-browser-bin`

## Mise Runtimes (19)

- `atuin           18.28.0 (pruned in 24h)`
- `atuin           18.29.0`
- `bun             1.4.5 (pruned in 24h)`
- `bun             1.5.0`
- `go              1.24.2                             ~/.tool-versions  1.24.2`
- `go              1.27.2`
- `go              1.27.5`
- `herdr           0.9.5`
- `http:tla2tools  1.7.4`
- `java            temurin-25.0.5+8.0.LTS`
- `node            26.15.1`
- `odin            dev-2026-12 (pruned in 24h)`
- `odin            dev-2026-12a`
- `poetry          2.1.3                              ~/.tool-versions  2.1.3`
- `poetry          2.5.1`
- `python          3.15.3`
- `rust            1.100.1 (symlink) (pruned in 24h)`
- `rust            1.101.0 (symlink)`
- `zig             0.17.1`

## Cargo Binaries (15)

- `ast-grep`
- `cargo-audit`
- `cargo-install-update`
- `cargo-install-update-config`
- `cargo-leptos`
- `cargo-sqlx`
- `just`
- `kelora`
- `sg`
- `sgrep`
- `sqlx`
- `synapse_mcp`
- `tdd-guard-rust`
- `trunk`
- `tuxedo`

## UV Tools (8)

- `arc-canteen`
- `aristotlelib`
- `graphifyy`
- `internetarchive`
- `pre-commit`
- `prime`
- `python-lsp-server`
- `sshuttle`

## Enabled System Units (39)

- `auditd.service`
- `bluetooth.service`
- `clamav-freshclam.service`
- `docker.service`
- `earlyoom.service`
- `fstrim.timer`
- `getty@.service`
- `iwd.service`
- `libvirtd-admin.socket`
- `libvirtd-ro.socket`
- `libvirtd.service`
- `libvirtd.socket`
- `lightdm.service`
- `nftables.service`
- `nix-daemon.socket`
- `remote-fs.target`
- `snapd.apparmor.service`
- `snapd.service`
- `snapd.socket`
- `sshd.service`
- `systemd-network-generator.service`
- `systemd-networkd-wait-online.service`
- `systemd-networkd.service`
- `systemd-networkd.socket`
- `systemd-resolved.service`
- `systemd-timesyncd.service`
- `systemd-userdbd.socket`
- `tailscaled.service`
- `var-lib-snapd-snap-bare-5.mount`
- `var-lib-snapd-snap-core22-3177.mount`
- `var-lib-snapd-snap-discord-327.mount`
- `var-lib-snapd-snap-discord-328.mount`
- `var-lib-snapd-snap-gnome\x2d42\x2d2204-263.mount`
- `var-lib-snapd-snap-gtk\x2dcommon\x2dthemes-1535.mount`
- `var-lib-snapd-snap-snapd-28332.mount`
- `virtlockd-admin.socket`
- `virtlockd.socket`
- `virtlogd-admin.socket`
- `virtlogd.socket`

## Enabled User Units (6)

- `gnome-keyring-daemon.socket`
- `p11-kit-server.socket`
- `pipewire-pulse.socket`
- `pipewire.socket`
- `wireplumber.service`
- `xdg-user-dirs.service`

## Agent Harness Packages (pi)

- `git:github.com/DietrichGebert/ponytail`
- `git:github.com/eko24ive/pi-ask`
- `npm:@ff-labs/pi-fff`
- `npm:@tungthedev/pi-extensions`
- `npm:@upstash/context7-pi`
- `npm:@yeliu84/pi-model-router`
- `npm:pi-sandbox`
- `npm:pi-web-access`
- `npm:vim-motions-pi`

