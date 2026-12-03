"""Facade behaviour against the fake server: single tenant, plain keys."""

import pytest

from caskwire.client import Client
from caskwire.errors import CacheError
from caskwire.store import Store
from caskwire.wire import encode, reader
from caskwire.wire.pool import ConnectionPool


def test_set_then_get(client, server):
    assert client.set("session", "alpha") == "OK"
    assert client.get("session") == b"alpha"
    assert b"acme:session" in server.store.data


def test_get_missing_returns_none(client):
    assert client.get("nobody") is None


def test_delete_removes_key(client, server):
    client.set("session", "alpha")
    assert client.delete("session") == 1
    assert client.get("session") is None


def test_mget_returns_values_in_order(client):
    client.set("a", "1")
    client.set("b", "2")
    assert client.mget(["a", "b", "c"]) == [b"1", b"2", None]


def test_mget_empty_list(client):
    assert client.mget([]) == []


def test_scan_returns_tenant_keys(client):
    client.set("a", "1")
    client.set("b", "2")
    cursor, keys = client.scan("*")
    assert cursor == 0
    assert sorted(keys) == [b"acme:a", b"acme:b"]


def test_delete_many_empty_list(client):
    assert client.delete_many([]) == 0


def test_delete_many_returns_integer(client):
    client.set("a", "1")
    assert isinstance(client.delete_many(["a"]), int)


def test_counter_increments(client):
    assert client.counter("hits", 60) == 1
    assert client.counter("hits", 60) == 2


def test_counter_is_stored_under_tenant_prefix(client, server):
    client.counter("hits", 60)
    assert b"acme:hits" in server.store.data


def test_get_error_becomes_cache_error(client, server):
    server.store.errors[b"acme:session"] = "WRONGTYPE Operation against a key holding the wrong kind of value"
    with pytest.raises(CacheError) as info:
        client.get("session")
    assert isinstance(info.value, CacheError)
    assert info.value.code


def test_connections_are_reused(pool, server):
    store = Store(pool)
    store.set("acme", "a", "1")
    before = len(server.store.received)
    store.get("acme", "a")
    assert len(server.store.received) == before + 1


def test_pool_reuses_a_single_connection(pool):
    first = pool.acquire()
    pool.release(first)
    second = pool.acquire()
    assert first is second
    pool.release(second)


def test_pool_close_drains_idle(pool):
    first = pool.acquire()
    pool.release(first)
    pool.close()
    assert pool._idle == []


def test_pool_respects_max_size(server):
    pool = ConnectionPool(host="127.0.0.1", port=server.server_address[1], max_size=0)
    first = pool.acquire()
    pool.release(first)
    assert pool._idle == []
