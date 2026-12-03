"""Tiny TCP helper used by the network sinks."""

from __future__ import annotations

import socket


def send_line(host: str, port: int, payload: bytes, timeout: float = 5.0) -> None:
    """Open a TCP connection, send *payload* and close it again."""
    with socket.create_connection((host, port), timeout=timeout) as sock:
        sock.sendall(payload)


def send_to_collector(collector, payload: bytes) -> None:
    """Deliver *payload* to *collector*.

    A collector is any object with a ``send(payload: bytes)`` method.  The
    in-memory test collector in ``tests/`` follows this protocol.
    """
    collector.send(payload)
