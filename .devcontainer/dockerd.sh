#!/usr/bin/env bash
# Starts the dev container's own Docker daemon (DECISIONS.md, entry 35): the container of a
# course, which gradus builds and starts through Docker, is tested here, where it is developed.
# devcontainer.json runs this, as root through sudo, each time the container starts; the container
# is privileged, which a daemon inside it needs. A daemon already running is left as it is.

set -euo pipefail

if pgrep -x dockerd > /dev/null; then
    exit 0
fi

# cgroup v2 hands a container its own tree, with every process at its root. A tree whose root holds
# processes cannot give its controllers to the groups below it, which is where the daemon puts the
# containers it starts: the processes move to a group of their own first, then the root enables its
# controllers below, as moby's hack/dind does. One pid a write, so that a process that has ended
# since the list was read fails alone. VS Code may still be starting processes into the root while
# this runs, and one that lands there after the move makes the write fail, busy: the move and the
# write are tried again, a few times.
#
# All of it only where /sys/fs/cgroup is this container's own tree: this shell at the root of its
# cgroup namespace, `0::/`, or in the group `init` an earlier run of this script moved it to. A
# container started with the host's cgroup namespace sees the host's tree there instead, and moving
# its processes would move the host's: then nothing is touched and the daemon is not started.
if [[ -f /sys/fs/cgroup/cgroup.controllers ]]; then
    cgroup="$(cat /proc/self/cgroup)"
    if [[ "$cgroup" != "0::/" && "$cgroup" != "0::/init" ]]; then
        echo "dockerd.sh: /proc/self/cgroup is \"${cgroup}\", not the root of a cgroup namespace of" \
            "the container's own (0::/): /sys/fs/cgroup may be the host's, and is left as it is;" \
            "dockerd is not started" >&2
        exit 1
    fi
    mkdir -p /sys/fs/cgroup/init
    controllers="$(sed -e 's/ / +/g' -e 's/^/+/' < /sys/fs/cgroup/cgroup.controllers)"
    nested=false
    for _ in $(seq 10); do
        xargs -rn1 < /sys/fs/cgroup/cgroup.procs > /sys/fs/cgroup/init/cgroup.procs 2> /dev/null || true
        if echo "$controllers" > /sys/fs/cgroup/cgroup.subtree_control 2> /dev/null; then
            nested=true
            break
        fi
        sleep 0.5
    done
    if [[ "$nested" != true ]]; then
        echo "dockerd.sh: could not enable the cgroup controllers for nested containers," \
            "processes keep landing in the root cgroup; dockerd is not started" >&2
        exit 1
    fi
fi

# A stop of the container leaves the pid files of the last daemon in the container's own layer, /run
# being no tmpfs here, and a daemon refuses to start while a process of that pid runs, whatever it
# is now: they go first, as moby's dockerd-entrypoint does, the one of the containerd that dockerd
# starts of its own too.
find /run /var/run -iname 'docker*.pid' -delete 2> /dev/null || true
rm -f /var/run/docker/containerd/containerd.pid

# The MTU of the network the container is on, which host-network.sh made the host's own, for the
# daemon's bridge too: a build that downloads would otherwise meet the same silent truncation.
mtu=1500
interface="$(ip -o route get 1.1.1.1 2> /dev/null \
    | awk '{ for (i = 1; i < NF; i++) if ($i == "dev") { print $(i + 1); exit } }' || true)"
if [[ -n "$interface" && -r "/sys/class/net/${interface}/mtu" ]]; then
    mtu="$(cat "/sys/class/net/${interface}/mtu")"
fi

# The socket belongs to the group docker, which vscode is in (the Dockerfile).
nohup dockerd --group docker --mtu "$mtu" > /var/log/dockerd.log 2>&1 &

for _ in $(seq 60); do
    if docker info > /dev/null 2>&1; then
        exit 0
    fi
    sleep 0.5
done
echo "dockerd did not start: see /var/log/dockerd.log" >&2
exit 1
