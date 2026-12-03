"""Shared fixtures: a fake server and a client bound to it."""

import pytest

from caskwire.client import Client
from caskwire.wire.pool import ConnectionPool

from support.fakeserver import start_server


@pytest.fixture()
def server():
    srv = start_server()
    try:
        yield srv
    finally:
        srv.shutdown()
        srv.server_close()


@pytest.fixture()
def pool(server):
    p = ConnectionPool(host="127.0.0.1", port=server.server_address[1], max_size=4)
    try:
        yield p
    finally:
        p.close()


@pytest.fixture()
def client(pool):
    return Client("acme", pool)
