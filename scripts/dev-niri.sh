#!/usr/bin/env bash
set -euo pipefail

case ${WAYLAND_DISPLAY:-} in
    /*) host_display=$WAYLAND_DISPLAY ;;
    *) host_display=${XDG_RUNTIME_DIR:-}/${WAYLAND_DISPLAY:-} ;;
esac
if [[ ! -S $host_display ]]; then
    echo 'Run this script from an active Wayland session.' >&2
    exit 1
fi

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
make dev

preview=$(mktemp -d)
job=
cleanup() {
    if [[ -n $job ]]; then
        kill -TERM -- "-$job" 2>/dev/null || true
        wait "$job" 2>/dev/null || true
    fi
    rm -rf -- "$preview"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
mkdir -m 700 -- "$preview/run"

printf 'Preview log: %s/dms.log\n' "$preview"
# Give the nested compositor and its children their own process group for cleanup.
set -m
# shellcheck disable=SC2016
env -u DISPLAY -u WAYLAND_SOCKET -u NIRI_SOCKET -u DMS_SOCKET -u NOTIFY_SOCKET \
    WAYLAND_DISPLAY="$host_display" \
    XDG_RUNTIME_DIR="$preview/run" \
    XDG_CONFIG_HOME="$preview/config" \
    XDG_DATA_HOME="$preview/data" \
    XDG_CACHE_HOME="$preview/cache" \
    XDG_STATE_HOME="$preview/state" \
    dbus-run-session -- niri -c /dev/null -- \
        sh -c 'exec "$2" run -c "$3" >"$1" 2>&1' sh \
        "$preview/dms.log" "$PWD/core/bin/dms" "$PWD/quickshell" &
job=$!
wait "$job"
