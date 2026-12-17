#!/usr/bin/env bash
set -euo pipefail

for bin in sway wayvnc foot dbus-run-session; do
    if ! command -v "$bin" >/dev/null; then
        printf 'Required command not found: %s\n' "$bin" >&2
        exit 1
    fi
done

runtime=$(mktemp -d /tmp/dux-headless.XXXXXXXX)
job=
cleanup() {
    if [[ -n $job ]]; then
        kill -TERM -- "-$job" 2>/dev/null || true
        wait "$job" 2>/dev/null || true
    fi
    rm -rf -- "$runtime"
}
trap cleanup EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

cat > "$runtime/sway.conf" <<'EOF'
xwayland disable
exec wayvnc -C /dev/null "unix:$XDG_RUNTIME_DIR/vnc.sock"
exec foot
bindsym Mod4+Return exec foot
EOF

printf 'VNC socket: %s/vnc.sock\n' "$runtime"
# Keep the compositor and its clients in a separate process group for cleanup.
set -m
env -u DISPLAY -u WAYLAND_DISPLAY -u WAYLAND_SOCKET -u SWAYSOCK -u NIRI_SOCKET -u NOTIFY_SOCKET \
    XDG_RUNTIME_DIR="$runtime" XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=sway \
    WLR_BACKENDS=headless WLR_LIBINPUT_NO_DEVICES=1 WLR_RENDERER="${WLR_RENDERER:-pixman}" \
    dbus-run-session -- sway -c "$runtime/sway.conf" &
job=$!
wait "$job"
