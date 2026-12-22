import threading
from collections.abc import Iterator
from pathlib import Path
from typing import cast

import pytest
from netlab import Lab, available
from scapy.layers.inet import IP, TCP
from scapy.utils import rdpcap

from echo import send, serve


def test_echo_on_the_loopback() -> None:
    """The server sends back what the client sent, on the container's own loopback."""
    with serve("127.0.0.1", 0) as server:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        reply, _ = send("127.0.0.1", server.server_address[1], "hello")
        server.shutdown()
    assert reply == "hello"


@pytest.fixture
def lab() -> Iterator[Lab]:
    """A network of the test's own: two hosts, a and b, on one link, 10.0.0.0/24, whose
    every packet waits 20 ms each way."""
    if not available():
        pytest.skip(
            "this machine refuses the container a user namespace, so no network of a lesson"
        )
    with Lab() as lab:
        a, b = lab.host("a"), lab.host("b")
        lab.link(a, b, "10.0.0.1/24", "10.0.0.2/24")
        a.netem("eth0", "delay", "20ms")
        b.netem("eth0", "delay", "20ms")
        yield lab


def test_echo_between_two_hosts(lab: Lab) -> None:
    """The client on a reaches the server on b across the link, in two delays and more."""
    a, b = lab.hosts["a"], lab.hosts["b"]
    _ = b.popen(["python", "echo.py", "serve", "10.0.0.2", "7000"])
    reply, took = a.run(
        "python", "echo.py", "send", "10.0.0.2", "7000", "hello"
    ).stdout.split(" ", 1)
    assert reply == "hello"
    assert float(took.removesuffix(" ms\n")) >= 40


def test_the_capture_shows_the_handshake(lab: Lab, tmp_path: Path) -> None:
    """What crosses b's interface starts with TCP's handshake: SYN, SYN-ACK, ACK."""
    a, b = lab.hosts["a"], lab.hosts["b"]
    _ = b.popen(["python", "echo.py", "serve", "10.0.0.2", "7000"])
    _ = a.run("python", "echo.py", "send", "10.0.0.2", "7000", "warm up")
    with b.capture("eth0", tmp_path / "echo.pcap", "tcp", "port", "7000") as path:
        _ = a.run("python", "echo.py", "send", "10.0.0.2", "7000", "hello")
    # The capture may open on the last packets of the first connection, which close it late.
    flags = [
        (cast(str, p[IP].src), str(cast(object, p[TCP].flags)))
        for p in rdpcap(str(path))
        if p.haslayer(TCP)
    ]
    start = flags.index(("10.0.0.1", "S"))
    assert flags[start : start + 3] == [
        ("10.0.0.1", "S"),
        ("10.0.0.2", "SA"),
        ("10.0.0.1", "A"),
    ]
