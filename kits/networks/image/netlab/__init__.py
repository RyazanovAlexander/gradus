"""netlab: networks of a lesson's own, inside the course's container.

A Lab is a user namespace and a network namespace of the learner's uid, made by
`unshare -Urn`, in which that uid is root of that network alone. Each Host of a lab is
a network namespace more inside it, with its own interfaces, addresses, routes and
sockets; a link is a veth pair between two hosts, a switch a host with a bridge. A
program runs on a host by `nsenter` into the lab's user namespace and the host's
network, with the learner's uid kept, so that what it writes in the lesson's folder
stays the learner's. Nothing of a lab reaches the container's own network, its
loopback where the IDE lives, or the machine's.

    from netlab import Lab

    with Lab() as lab:
        a, b = lab.host("a"), lab.host("b")
        lab.link(a, b, "10.0.0.1/24", "10.0.0.2/24")
        b.netem("eth0", "delay", "20ms")
        _ = b.popen(["python", "echo.py", "serve", "10.0.0.2", "7000"])
        with b.capture("eth0", "echo.pcap"):
            print(a.run("python", "echo.py", "send", "10.0.0.2", "7000", "hi").stdout)

Every process a lab starts stays in the process group of the program that made it,
so that the limit of time of a command ends them with it, and the lab ends them
when it closes, at the end of its `with` or of the program.
"""

from __future__ import annotations

import atexit
import contextlib
import os
import signal
import subprocess
import time
from collections.abc import Sequence
from pathlib import Path
from types import TracebackType
from typing import IO, Self, final, override

__all__ = ["Capture", "Host", "Lab", "Refused", "Switch", "available"]

# How long a namespace, a capture or a program is waited for before the lab gives up.
_WAIT = 5.0

# Where a program's standard stream goes, as subprocess.Popen takes it: subprocess.PIPE,
# subprocess.DEVNULL, a file opened as text, or None, the caller's own.
type Stream = int | IO[str] | None


class Refused(RuntimeError):
    """The machine refuses the lab: its kernel, or its AppArmor, keeps user namespaces
    from the course's container."""


def available() -> bool:
    """Whether this container can make a lab: a user namespace and a network of its own."""
    try:
        done = subprocess.run(
            ["unshare", "-Urn", "true"],
            stdin=subprocess.DEVNULL,
            capture_output=True,
            timeout=_WAIT,
            check=False,
        )
    except (OSError, subprocess.TimeoutExpired):
        return False
    return done.returncode == 0


def _children(pid: int) -> list[int]:
    """The processes pid started, and theirs, deepest first."""
    found: list[int] = []
    try:
        threads = list(Path(f"/proc/{pid}/task").iterdir())
    except OSError:
        return found
    for thread in threads:
        try:
            ids = (thread / "children").read_text().split()
        except OSError:
            continue
        for child in ids:
            found.extend(_children(int(child)))
            found.append(int(child))
    return found


def _kill(process: subprocess.Popen[bytes] | subprocess.Popen[str]) -> None:
    """Ends a process and every process under it."""
    for pid in [*_children(process.pid), process.pid]:
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.kill(pid, signal.SIGKILL)
    with contextlib.suppress(subprocess.TimeoutExpired):
        _ = process.wait(timeout=_WAIT)


def _namespace(pid: int, kind: str) -> str:
    return os.readlink(f"/proc/{pid}/ns/{kind}")


def _in_networks(networks: set[str]) -> list[int]:
    """The processes whose network is one of networks: those of a lab, a daemon among them,
    which forks and leaves the group of the program that started it."""
    found: list[int] = []
    for entry in Path("/proc").iterdir():
        if not entry.name.isdigit():
            continue
        with contextlib.suppress(OSError):
            if _namespace(int(entry.name), "net") in networks:
                found.append(int(entry.name))
    return found


class Host:
    """A host of a lab: a network namespace with its own interfaces, addresses, routes
    and sockets. Its loopback is up; its interfaces are eth0, eth1… in the order of its
    links."""

    def __init__(
        self,
        name: str,
        holder: subprocess.Popen[bytes],
        started: list[subprocess.Popen[str]],
    ) -> None:
        self.name: str = name
        self.links: int = 0
        """How many links the host has: its next interface is eth{links}."""
        self._holder: subprocess.Popen[bytes] = holder
        self._started: list[subprocess.Popen[str]] = started

    @property
    def pid(self) -> int:
        """The process that holds the host's network: `nsenter -t pid -n` enters it."""
        return self._holder.pid

    def command(self, args: Sequence[str]) -> list[str]:
        """The command line that runs args on this host, for a program that starts it itself."""
        return [
            "nsenter",
            "-t",
            str(self.pid),
            "-U",
            "-n",
            "--preserve-credentials",
            *args,
        ]

    def run(
        self,
        *args: str,
        check: bool = True,
        input: str | None = None,
        timeout: float | None = 60,
    ) -> subprocess.CompletedProcess[str]:
        """Runs a command on this host until it ends, and gives its output as text; with
        check, a command that fails raises subprocess.CalledProcessError."""
        return subprocess.run(
            self.command(args),
            input=input,
            capture_output=True,
            text=True,
            timeout=timeout,
            check=check,
        )

    def popen(
        self,
        args: Sequence[str],
        *,
        stdin: Stream = subprocess.DEVNULL,
        stdout: Stream = None,
        stderr: Stream = None,
    ) -> subprocess.Popen[str]:
        """Starts a program on this host — a server, a client that runs on — and leaves it
        running; the lab ends it when it closes. Its output is the caller's, or where stdout
        and stderr send it."""
        process = subprocess.Popen(
            self.command(args), stdin=stdin, stdout=stdout, stderr=stderr, text=True
        )
        self._started.append(process)
        return process

    def ip(self, *args: str) -> str:
        """Runs `ip` on this host and gives what it printed: `host.ip("route")`."""
        return self.run("ip", *args).stdout

    def netem(self, interface: str, *args: str) -> None:
        """Delays, loses, duplicates or reorders what leaves an interface, by tc's netem:
        `host.netem("eth0", "delay", "50ms", "loss", "5%")`; with no args, removes it."""
        if args:
            _ = self.run(
                "tc", "qdisc", "replace", "dev", interface, "root", "netem", *args
            )
        else:
            _ = self.run("tc", "qdisc", "del", "dev", interface, "root", check=False)

    def capture(
        self, interface: str, path: str | os.PathLike[str], *expression: str
    ) -> Capture:
        """Records what crosses an interface of this host, by tcpdump, into a pcap file, while
        the `with` lasts; expression is tcpdump's filter, as "tcp", "port", "7000"."""
        return Capture(self, interface, Path(path), expression)

    def shell(self) -> int:
        """Opens bash on this host in the terminal, as root of the lab's network, until it
        exits: the place to try `ip`, `ping`, `tcpdump -Z root` and `ss` by hand."""
        return subprocess.call(self.command(["bash", "-i"]))

    @override
    def __repr__(self) -> str:
        return f"{type(self).__name__}({self.name!r}, pid={self.pid})"


class Switch(Host):
    """A host whose bridge, br0, joins the interfaces of its links, as a switch of
    Ethernet does: the hosts linked to it share one network."""


@final
class Capture:
    """A recording by tcpdump of what crosses an interface of a host, from the start of its
    `with` to the end, into a pcap file; the `with` gives the file's path."""

    def __init__(
        self, host: Host, interface: str, path: Path, expression: Sequence[str]
    ) -> None:
        self.host: Host = host
        self.interface: str = interface
        self.path: Path = path.absolute()
        self.expression: tuple[str, ...] = tuple(expression)
        self._process: subprocess.Popen[str] | None = None

    def __enter__(self) -> Path:
        self.path.unlink(missing_ok=True)
        # tcpdump drops its rights to its own user, which the lab's namespace has no uid
        # for, unless -Z keeps it root of the lab; --immediate-mode hands it each packet at
        # once, so that a packet before the end is in the file.
        process = subprocess.Popen(
            self.host.command(
                [
                    "tcpdump",
                    "-Z",
                    "root",
                    "--immediate-mode",
                    "-U",
                    "-n",
                    "-i",
                    self.interface,
                    "-w",
                    str(self.path),
                    *self.expression,
                ]
            ),
            stdin=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
            text=True,
        )
        deadline = time.monotonic() + _WAIT
        while not self.path.exists():
            if process.poll() is not None or time.monotonic() > deadline:
                _kill(process)
                error = process.stderr.read() if process.stderr else ""
                raise RuntimeError(
                    f"tcpdump on {self.host.name} {self.interface} did not start: {error}"
                )
            time.sleep(0.02)
        self._process = process
        return self.path

    def __exit__(
        self,
        kind: type[BaseException] | None,
        error: BaseException | None,
        trace: TracebackType | None,
    ) -> None:
        process = self._process
        if process is None:
            return
        self._process = None
        # Packets on their way to tcpdump get there before it is told to stop.
        time.sleep(0.2)
        ended = process.poll()
        if ended is None:
            process.send_signal(signal.SIGINT)
            try:
                _ = process.wait(timeout=_WAIT)
            except subprocess.TimeoutExpired:
                _kill(process)
        said = process.stderr.read() if process.stderr else ""
        if process.stderr:
            process.stderr.close()
        # tcpdump that ended by itself before it was told lost the rest of the capture: said
        # here, unless the `with` fails of its own already.
        if ended is not None and error is None:
            raise RuntimeError(
                f"tcpdump on {self.host.name} {self.interface} ended during the capture, "
                + f"exit {ended}: {said.strip()}"
            )


class Lab:
    """A network of the lesson's own: a user namespace of the learner's uid, in which hosts,
    links and switches are made. Close it, or use it in `with`; a program that ends closes
    its labs."""

    def __init__(self) -> None:
        self.hosts: dict[str, Host] = {}
        self._started: list[subprocess.Popen[str]] = []
        self._holders: list[subprocess.Popen[bytes]] = []
        self._closed: bool = False
        holder = subprocess.Popen(
            ["unshare", "-Urn", "--kill-child", "sleep", "infinity"],
            stdin=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
        )
        own = _namespace(os.getpid(), "user")
        deadline = time.monotonic() + _WAIT
        while True:
            if holder.poll() is not None:
                error = holder.stderr.read() if holder.stderr else b""
                raise Refused(f"unshare -Urn: {error.decode().strip()}")
            with contextlib.suppress(OSError):
                mapped = Path(f"/proc/{holder.pid}/uid_map").read_text().split()
                if _namespace(holder.pid, "user") != own and mapped[:1] == ["0"]:
                    break
            if time.monotonic() > deadline:
                _kill(holder)
                raise Refused("unshare -Urn made no namespace in time")
            time.sleep(0.01)
        if holder.stderr:
            holder.stderr.close()
        self._holder: subprocess.Popen[bytes] = holder
        _ = atexit.register(self.close)

    def _new(self, name: str) -> subprocess.Popen[bytes]:
        if name in self.hosts:
            raise ValueError(f"the lab has a host {name!r} already")
        process = subprocess.Popen(
            [
                "nsenter",
                "-t",
                str(self._holder.pid),
                "-U",
                "-n",
                "--preserve-credentials",
                "unshare",
                "-n",
                "--kill-child",
                "sleep",
                "infinity",
            ],
            stdin=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.PIPE,
        )
        self._holders.append(process)
        others = (_namespace(self._holder.pid, "net"), _namespace(os.getpid(), "net"))
        deadline = time.monotonic() + _WAIT
        while True:
            with contextlib.suppress(OSError):
                if _namespace(process.pid, "net") not in others:
                    if process.stderr:
                        process.stderr.close()
                    return process
            if process.poll() is not None or time.monotonic() > deadline:
                _kill(process)
                error = process.stderr.read() if process.stderr else b""
                raise RuntimeError(
                    f"the host {name!r} was not made: {error.decode().strip()}"
                )
            time.sleep(0.01)

    def host(self, name: str) -> Host:
        """A new host of the lab, with its loopback up and no other interface."""
        host = Host(name, self._new(name), self._started)
        _ = host.ip("link", "set", "lo", "up")
        self.hosts[name] = host
        return host

    def switch(self, name: str) -> Switch:
        """A new switch: a host with a bridge, br0, up, that joins the interfaces of its
        links. An address given to its side of a link goes to br0."""
        switch = Switch(name, self._new(name), self._started)
        _ = switch.ip("link", "set", "lo", "up")
        _ = switch.ip("link", "add", "br0", "type", "bridge", "forward_delay", "0")
        _ = switch.ip("link", "set", "br0", "up")
        self.hosts[name] = switch
        return switch

    def link(
        self,
        a: Host,
        b: Host,
        address_a: str | None = None,
        address_b: str | None = None,
    ) -> None:
        """Joins two hosts by a veth pair, up at both ends: the next interface of each,
        eth0, eth1…; each address, as "10.0.0.1/24", goes to its end."""
        name_a, name_b = f"eth{a.links}", f"eth{b.links}"
        _ = a.ip(
            "link",
            "add",
            name_a,
            "type",
            "veth",
            "peer",
            "name",
            name_b,
            "netns",
            str(b.pid),
        )
        a.links += 1
        b.links += 1
        for host, name, address in ((a, name_a, address_a), (b, name_b, address_b)):
            switch = isinstance(host, Switch)
            if switch:
                _ = host.ip("link", "set", name, "master", "br0")
            device = "br0" if switch else name
            # A switch's address is its bridge's, given once whatever the links that name it.
            if address is not None and f" {address}" not in host.ip(
                "-br", "address", "show", device
            ):
                _ = host.ip("address", "add", address, "dev", device)
            _ = host.ip("link", "set", name, "up")

    def close(self) -> None:
        """Ends the lab's programs, its hosts and its namespaces: every process in a network of
        the lab, a daemon that left the program's group among them."""
        if self._closed:
            return
        self._closed = True
        networks: set[str] = set()
        for holder in [self._holder, *self._holders]:
            with contextlib.suppress(OSError):
                networks.add(_namespace(holder.pid, "net"))
        for process in reversed(self._started):
            _kill(process)
        for holder in reversed(self._holders):
            _kill(holder)
        _kill(self._holder)
        for _ in range(3):
            found = _in_networks(networks)
            if not found:
                break
            for pid in found:
                with contextlib.suppress(ProcessLookupError, PermissionError):
                    os.kill(pid, signal.SIGKILL)
            time.sleep(0.05)
        atexit.unregister(self.close)

    def __enter__(self) -> Self:
        return self

    def __exit__(
        self,
        kind: type[BaseException] | None,
        error: BaseException | None,
        trace: TracebackType | None,
    ) -> None:
        self.close()
