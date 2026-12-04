"""Test fixtures and helpers."""

import sqlite3

import pytest


TENANT_A = "acme"
TENANT_B = "globex"


@pytest.fixture
def connection():
    conn = sqlite3.connect(":memory:")
    conn.executescript(
        """
        CREATE TABLE orders (
            id INTEGER PRIMARY KEY,
            tenant_id TEXT NOT NULL,
            user_id INTEGER NOT NULL,
            total REAL NOT NULL
        );
        CREATE TABLE users (
            id INTEGER PRIMARY KEY,
            tenant_id TEXT NOT NULL,
            name TEXT NOT NULL
        );
        CREATE TABLE audit_log (
            id INTEGER PRIMARY KEY,
            tenant_id TEXT NOT NULL,
            message TEXT NOT NULL
        );
        CREATE TABLE settings (
            key TEXT PRIMARY KEY,
            value TEXT NOT NULL
        );
        """
    )
    conn.executemany(
        "INSERT INTO users (id, tenant_id, name) VALUES (?, ?, ?)",
        [(1, TENANT_A, "Alice"), (2, TENANT_B, "Bob")],
    )
    conn.executemany(
        "INSERT INTO orders (id, tenant_id, user_id, total) VALUES (?, ?, ?, ?)",
        [
            (1, TENANT_A, 1, 10.0),
            (2, TENANT_A, 1, 20.0),
            (3, TENANT_B, 2, 30.0),
        ],
    )
    conn.executemany(
        "INSERT INTO audit_log (id, tenant_id, message) VALUES (?, ?, ?)",
        [(1, TENANT_A, "a"), (2, TENANT_B, "b")],
    )
    conn.execute("INSERT INTO settings (key, value) VALUES ('theme', 'dark')")
    conn.commit()
    yield conn
    conn.close()


@pytest.fixture
def policy_path(tmp_path):
    path = tmp_path / "tables.json"
    path.write_text(
        """
{
  "version": 1,
  "default": {
    "tenant_column": null,
    "restricted": false,
    "cross_tenant_roles": []
  },
  "tables": {
    "orders": {
      "tenant_column": "tenant_id",
      "restricted": false,
      "cross_tenant_roles": ["admin"]
    },
    "users": {
      "tenant_column": "tenant_id",
      "restricted": false,
      "cross_tenant_roles": ["admin"]
    },
    "audit_log": {
      "tenant_column": "tenant_id",
      "restricted": true,
      "cross_tenant_roles": ["admin"]
    }
  }
}
""",
        encoding="utf-8",
    )
    return path
