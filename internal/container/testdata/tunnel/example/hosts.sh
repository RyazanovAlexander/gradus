#!/bin/sh
# The example of the kit of the tests that widens its boundary (DECISIONS.md, entry 44): as the
# learner's uid, a user namespace and a network namespace of its own, in which that uid is root of
# that network alone; there, the loopback up, a veth pair with an address on each side, and a TUN
# made on the container's /dev/net/tun. It fails at the first step the boundary refuses.
set -eu
unshare -Urn sh -eu -c '
    test "$(id -u)" = 0
    ip link set lo up
    ip link add left type veth peer name right
    ip addr add 10.0.0.1/24 dev left
    ip addr add 10.0.0.2/24 dev right
    ip link set left up
    ip link set right up
    ip tuntap add dev tun0 mode tun
    ip addr add 10.0.1.1/24 dev tun0
    ip -brief link show
    ip -brief link show left | grep -q "^left@right"
    ip -brief link show tun0 | grep -q "^tun0"
'
# Outside, the container's own network is as it was: the loopback alone.
test "$(ip -brief link show | wc -l)" = 1
echo "a network of the learner's own, with veth and TUN"
