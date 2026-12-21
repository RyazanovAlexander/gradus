#!/bin/sh
# Starts code-server in the course's container (DECISIONS.md, entry 35), in place of the base's
# entrypoint.sh, which runs fixuid and sudo: the user's data in the home, a tmpfs, with gradus's
# settings and keys, and clangd's settings, copied in at each start, and the shell's files of
# /etc/skel — its prompt with the user and the folder, ls in colours —, which the tmpfs over the
# home hides; the configuration file of the image, read-only; no password, since only gradus's
# bridge reaches the socket, of mode 600 on a tmpfs inside the container; no telemetry, no check of
# updates, no Workspace Trust, no proxy of ports; the course's workspace/ opened; and the grace of a
# reconnection 300 seconds, not three hours, so that the extension host and the language server of
# a page gone do not live as long.
set -eu
mkdir -p "$HOME/data/User"
cp /etc/gradus-ide/settings.json /etc/gradus-ide/keybindings.json "$HOME/data/User/"
mkdir -p "$HOME/.config/clangd"
cp /etc/gradus-ide/clangd.yaml "$HOME/.config/clangd/config.yaml"
for file in .bashrc .profile .bash_logout; do
    [ -e "$HOME/$file" ] || cp "/etc/skel/$file" "$HOME/$file"
done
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
