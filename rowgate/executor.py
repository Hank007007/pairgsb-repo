"""Statement execution against SQLite."""

from __future__ import annotations

import sqlite3
from typing import Any, Optional


class ExecutionError(Exception):
    """Raised when a statement cannot be executed."""


def execute(connection: sqlite3.Connection, sql: str, params: Optional[list] = None):
    """Execute ``sql`` with ``params`` and return the rows (or row count).

    For statements that produce rows, a list of tuples is returned.  For
    statements that do not, the number of affected rows is returned.
    """
    cursor = connection.cursor()
    try:
        cursor.execute(sql, list(params or []))
        if cursor.description is not None:
            return cursor.fetchall()
        connection.commit()
        return cursor.rowcount
    finally:
        cursor.close()
