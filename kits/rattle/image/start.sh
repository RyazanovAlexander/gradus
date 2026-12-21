#!/bin/sh
# Starts code-server in the course's container (DECISIONS.md, entry 35), in place of the base's
# entrypoint.sh, which runs fixuid and sudo: the user's data in the home, a tmpfs, with gradus's
# settings copied in at each start; the configuration file of the image, read-only; no password,
# since only gradus's bridge reaches the socket, of mode 600 on a tmpfs inside the container; no
# telemetry, no check of updates, no Workspace Trust, no proxy of ports; the course's workspace/
# opened; and the grace of a reconnection 300 seconds, not three hours, so that the extension host
# of a page gone does not live as long.
#
# Before it, the volume of the caches gets Bazel's caches of this image: the cache of its downloads
# and the cache of its actions, which hold Rattle's library proved, so that a lesson's first build
# takes seconds, not the minutes of its proofs. Bazel reads a cache only where it can write, so
# they are copied, once for each version of the image, into a folder of that version, behind the
# lock of the volume, which a command of Bazel waits for (/usr/local/bin/bazel): about 8 GB, a
# minute or so, in the background, while code-server starts — gradus runs no command before the
# IDE answers, and the copy takes the lock first. `current` then names that folder, and the
# folders of other versions go, Bazel's caches of the volume being one for every course of the kit:
# a container of the version before reads the new caches from its next command on, and misses no
# more than its actions' entries. A copy cut short, by a container stopped while it runs, leaves no
# folder of the version, and the next start copies again. The output bases of courses unused for
# two weeks go too — a course deleted leaves its own —, which the cache of actions gives back in
# seconds. Bazel leaves folders read-only, made writable before they go.
set -eu

# gone removes a folder of Bazel's.
gone() {
    chmod -R u+w "$1"
    rm -rf "$1"
}

(
    exec 9> /cache/bazel.lock
    flock 9
    version="$(cat /opt/rattle-bazel/version)"
    mkdir -p /cache/bazel
    if [ "$(cat /cache/bazel/current/version 2> /dev/null || true)" != "$version" ]; then
        for left in "/cache/bazel/${version}" "/cache/bazel/${version}.new"; do
            if [ -e "$left" ]; then gone "$left"; fi
        done
        mkdir "/cache/bazel/${version}.new"
        cp -R /opt/rattle-bazel/repos /opt/rattle-bazel/disk /opt/rattle-bazel/version "/cache/bazel/${version}.new/"
        mv "/cache/bazel/${version}.new" "/cache/bazel/${version}"
        ln -sfn "$version" /cache/bazel/current.new
        mv -T /cache/bazel/current.new /cache/bazel/current
    fi
    for entry in /cache/bazel/* /cache/bazel/.[!.]*; do
        case "${entry##*/}" in
            current | root | bases | "$version") ;;
            *) if [ -e "$entry" ] || [ -L "$entry" ]; then gone "$entry"; fi ;;
        esac
    done
    if [ -d /cache/bazel/bases ]; then
        find /cache/bazel/bases -mindepth 1 -maxdepth 1 -type d -mtime +13 | while read -r base; do gone "$base"; done
    fi
) &

mkdir -p "$HOME/data/User"
cp /etc/gradus-ide/settings.json "$HOME/data/User/settings.json"
exec /usr/lib/code-server/bin/code-server \
    --config /etc/gradus-ide/config.yaml \
    --auth none \
    --disable-telemetry --disable-update-check --disable-workspace-trust --disable-proxy \
    --disable-getting-started-override \
    --socket /run/ide/ide.sock --socket-mode 600 \
    --reconnection-grace-time 300 \
    --user-data-dir "$HOME/data" \
    --extensions-dir /usr/lib/gradus-ide/extensions \
    --ignore-last-opened \
    /workspace
