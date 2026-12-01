"""Credential registry backed by SQLite with an in-process cache."""

from __future__ import annotations

import sqlite3
from datetime import datetime, timezone
from typing import Any, Mapping, Optional

_FORBIDDEN_KEY_TOKENS = ("private", "secret", "seed")


class CredentialError(ValueError):
    """Raised when a registration cannot be accepted."""


def _now() -> str:
    return datetime.now(timezone.utc).isoformat(timespec="seconds")


def _contains_secret(value: Any) -> bool:
    if isinstance(value, Mapping):
        return any(
            any(token in str(key).lower() for token in _FORBIDDEN_KEY_TOKENS)
            or _contains_secret(item)
            for key, item in value.items()
        )
    return False


class CredentialRegistry:
    def __init__(self, db_path: str = ":memory:"):
        self._db_path = db_path
        self._conn = sqlite3.connect(db_path)
        self._conn.row_factory = sqlite3.Row
        self._cache: dict[tuple[str, str], dict] = {}
        self._conn.execute(
            """
            CREATE TABLE IF NOT EXISTS credentials (
                rp_id           TEXT NOT NULL,
                credential_id   TEXT NOT NULL,
                user_handle     TEXT NOT NULL,
                public_key      TEXT NOT NULL,
                sign_count      INTEGER NOT NULL DEFAULT 0,
                discoverable    INTEGER NOT NULL DEFAULT 0,
                backup_eligible INTEGER NOT NULL DEFAULT 0,
                backup_state    INTEGER NOT NULL DEFAULT 0,
                suspended       INTEGER NOT NULL DEFAULT 0,
                created_at      TEXT NOT NULL,
                deleted         INTEGER NOT NULL DEFAULT 0,
                PRIMARY KEY (rp_id, credential_id)
            )
            """
        )
        self._conn.commit()

    # -- writes ---------------------------------------------------------

    def register(self, record: Mapping[str, Any]) -> dict:
        if not isinstance(record, Mapping):
            raise CredentialError("record must be a mapping")
        if _contains_secret(record):
            raise CredentialError("record must not contain private key material")

        credential_id = record.get("credential_id")
        rp_id = record.get("rp_id")
        user_handle = record.get("user_handle")
        public_key = record.get("public_key")
        if not credential_id or not rp_id:
            raise CredentialError("credential_id and rp_id are required")
        if user_handle is None:
            raise CredentialError("user_handle is required")
        if public_key is None:
            raise CredentialError("public_key is required")

        stored = {
            "rp_id": rp_id,
            "credential_id": credential_id,
            "user_handle": user_handle,
            "public_key": public_key,
            "sign_count": int(record.get("sign_count", 0) or 0),
            "discoverable": bool(record.get("discoverable", False)),
            "backup_eligible": bool(record.get("backup_eligible", False)),
            "backup_state": bool(record.get("backup_state", False)),
            "suspended": bool(record.get("suspended", False)),
            "created_at": record.get("created_at") or _now(),
        }
        with self._conn:
            existing = self._conn.execute(
                "SELECT deleted FROM credentials "
                "WHERE rp_id = ? AND credential_id = ?",
                (rp_id, credential_id),
            ).fetchone()
            if existing is not None:
                if existing["deleted"]:
                    raise CredentialError("credential is tombstoned")
                raise CredentialError("duplicate credential")

            if stored["discoverable"]:
                conflict = self._conn.execute(
                    "SELECT 1 FROM credentials "
                    "WHERE rp_id = ? AND user_handle = ? "
                    "AND discoverable = 1 AND deleted = 0 LIMIT 1",
                    (rp_id, user_handle),
                ).fetchone()
                if conflict is not None:
                    raise CredentialError("duplicate discoverable credential")

            self._conn.execute(
                """
                INSERT INTO credentials
                    (rp_id, credential_id, user_handle, public_key, sign_count,
                     discoverable, backup_eligible, backup_state, suspended,
                     created_at)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                """,
                (
                    stored["rp_id"],
                    stored["credential_id"],
                    stored["user_handle"],
                    stored["public_key"],
                    stored["sign_count"],
                    int(stored["discoverable"]),
                    int(stored["backup_eligible"]),
                    int(stored["backup_state"]),
                    int(stored["suspended"]),
                    stored["created_at"],
                ),
            )
        self._cache[(rp_id, credential_id)] = stored
        return dict(stored)

    def delete(self, rp_id: str, credential_id: str) -> bool:
        cur = self._conn.execute(
            "UPDATE credentials SET deleted = 1 "
            "WHERE rp_id = ? AND credential_id = ? AND deleted = 0",
            (rp_id, credential_id),
        )
        self._conn.commit()
        self._cache.pop((rp_id, credential_id), None)
        return cur.rowcount > 0

    def update_counter(self, rp_id: str, credential_id: str, counter: int) -> None:
        self._conn.execute(
            "UPDATE credentials SET sign_count = ? "
            "WHERE rp_id = ? AND credential_id = ? AND deleted = 0",
            (int(counter), rp_id, credential_id),
        )
        self._conn.commit()
        self._cache.pop((rp_id, credential_id), None)

    def mark_suspended(self, rp_id: str, credential_id: str) -> None:
        self._conn.execute(
            "UPDATE credentials SET suspended = 1 "
            "WHERE rp_id = ? AND credential_id = ? AND deleted = 0",
            (rp_id, credential_id),
        )
        self._conn.commit()
        self._cache.pop((rp_id, credential_id), None)

    # -- reads ----------------------------------------------------------

    def get(self, rp_id: str, credential_id: str) -> Optional[dict]:
        key = (rp_id, credential_id)
        cached = self._cache.get(key)
        if cached is not None:
            return dict(cached)
        row = self._conn.execute(
            "SELECT * FROM credentials "
            "WHERE rp_id = ? AND credential_id = ? AND deleted = 0",
            (rp_id, credential_id),
        ).fetchone()
        if row is None:
            self._cache.pop(key, None)
            return None
        record = self._row_to_dict(row)
        self._cache[key] = record
        return dict(record)

    @staticmethod
    def _row_to_dict(row: sqlite3.Row) -> dict:
        return {
            "rp_id": row["rp_id"],
            "credential_id": row["credential_id"],
            "user_handle": row["user_handle"],
            "public_key": row["public_key"],
            "sign_count": row["sign_count"],
            "discoverable": bool(row["discoverable"]),
            "backup_eligible": bool(row["backup_eligible"]),
            "backup_state": bool(row["backup_state"]),
            "suspended": bool(row["suspended"]),
            "created_at": row["created_at"],
        }

    def close(self) -> None:
        self._conn.close()
