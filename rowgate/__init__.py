"""rowgate — a tenant-aware SQL proxy for SQLite.

The proxy sits between application code and SQLite.  Statements are parsed,
rewritten so that each table reference is constrained to the caller's tenant,
and then executed.  Rewritten statements are cached by statement text.
"""

from __future__ import annotations

import sqlite3
from typing import Optional

from . import parser
from .cache import RewriteCache
from .executor import execute
from .policy import Policy, PolicyError, TableRule
from .rewrite import RewriteError, RewriteResult, inject
from .session import Session

__all__ = [
    "Gate",
    "Policy",
    "PolicyError",
    "RewriteError",
    "RewriteResult",
    "Session",
    "TableRule",
    "parser",
]


class Gate:
    """A facade tying a policy, a cache and a SQLite connection together."""

    def __init__(self, connection: sqlite3.Connection, policy: Policy, cache=None):
        self.connection = connection
        self.policy = policy
        self.cache = cache if cache is not None else RewriteCache()
        self.audit_log = []

    def rewrite(self, sql: str, session: Session) -> RewriteResult:
        key = self.cache.key(sql, session, self.policy)
        cached = self.cache.get(key)
        if cached is not None:
            return cached
        statement = parser.parse(sql)
        result = inject(statement, session, self.policy)
        self.cache.put(key, result)
        return result

    def query(self, sql: str, session: Session):
        result = self.rewrite(sql, session)
        self.audit_log.append(session.audit(result.sql, result.policy_version))
        return execute(self.connection, result.sql, result.params)

    def reload_policy(self) -> int:
        return self.policy.reload()
