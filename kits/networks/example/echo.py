"""The example of the networks kit: a lesson's task, a TCP server that echoes what it
reads, and its client, solved, and the tests that check them as the tutor checks a
solution, by pytest — on the loopback and between two hosts of a network of the
lesson's own.

    python echo.py serve 10.0.0.2 7000
    python echo.py send 10.0.0.2 7000 hello
"""

import socket
import socketserver
import sys
import time
from typing import override


class Echo(socketserver.StreamRequestHandler):
    """Sends back each line it reads, until the client closes."""

    @override
    def handle(self) -> None:
        for line in self.rfile:
            _ = self.wfile.write(line)


class Server(socketserver.ThreadingTCPServer):
    """A TCP server of Echo, a thread for each client, that a new start binds again at
    once."""

    allow_reuse_address: bool = True
    daemon_threads: bool = True


def serve(host: str, port: int) -> Server:
    """A server of Echo bound to host and port and listening; port 0 takes a free one."""
    return Server((host, port), Echo)


def send(host: str, port: int, text: str, wait: float = 5.0) -> tuple[str, float]:
    """Sends a line to the server and gives the line it sent back and the time the
    round trip took, in seconds. Connects again until wait has passed, as the server
    may still be starting."""
    deadline = time.monotonic() + wait
    while True:
        try:
            connection = socket.create_connection((host, port), timeout=wait)
            break
        except OSError:
            if time.monotonic() > deadline:
                raise
            time.sleep(0.05)
    with connection, connection.makefile("rwb") as stream:
        start = time.monotonic()
        _ = stream.write(text.encode() + b"\n")
        stream.flush()
        reply = stream.readline().decode().rstrip("\n")
        return reply, time.monotonic() - start


def main(args: list[str]) -> None:
    match args:
        case ["serve", host, port]:
            with serve(host, int(port)) as server:
                server.serve_forever()
        case ["send", host, port, text]:
            reply, took = send(host, int(port), text)
            print(f"{reply} {took * 1000:.1f} ms")
        case _:
            sys.exit("usage: echo.py serve HOST PORT | echo.py send HOST PORT TEXT")


if __name__ == "__main__":
    main(sys.argv[1:])
