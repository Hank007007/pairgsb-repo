"""Table policy loading for rowgate.

The policy lives in ``policies/tables.json``.  Each entry describes how a
table is isolated: which column carries the tenant, whether the table is
restricted, and which roles may read across tenants.  A ``default`` block
supplies values for fields a table entry leaves out.
"""

from __future__ import annotations

import json
from dataclasses import dataclass, field
from pathlib import Path
from typing import Any, Optional

DEFAULT_POLICY_PATH = Path(__file__).resolve().parent.parent / "policies" / "tables.json"


class PolicyError(Exception):
    """Raised when the policy file cannot be read or is malformed."""


@dataclass(frozen=True)
class TableRule:
    """The resolved rule for one table."""

    name: str
    tenant_column: Optional[str] = None
    restricted: bool = False
    cross_tenant_roles: tuple = ()


@dataclass
class Policy:
    version: int
    default: TableRule
    tables: dict = field(default_factory=dict)
    path: Optional[Path] = None

    # -- construction -----------------------------------------------------
    @classmethod
    def load(cls, path: Optional[Any] = None) -> "Policy":
        policy_path = Path(path) if path is not None else DEFAULT_POLICY_PATH
        try:
            raw = json.loads(policy_path.read_text(encoding="utf-8"))
        except (OSError, ValueError) as exc:
            raise PolicyError("cannot load policy %s: %s" % (policy_path, exc))
        version = int(raw.get("version", 1))
        default = cls._rule_from(raw.get("default", {}), name="*")
        tables = {}
        for name, entry in (raw.get("tables") or {}).items():
            merged = dict(raw.get("default", {}))
            merged.update(entry)
            tables[name.lower()] = cls._rule_from(merged, name=name)
        return cls(version=version, default=default, tables=tables, path=policy_path)

    @staticmethod
    def _rule_from(entry: dict, name: str) -> TableRule:
        roles = entry.get("cross_tenant_roles") or []
        return TableRule(
            name=name,
            tenant_column=entry.get("tenant_column"),
            restricted=bool(entry.get("restricted", False)),
            cross_tenant_roles=tuple(roles),
        )

    # -- lookup -----------------------------------------------------------
    def table_policy(self, name: str) -> TableRule:
        """Return the rule that applies to ``name``."""
        return self.tables.get(name.lower(), self.default)

    def is_registered(self, name: str) -> bool:
        return name.lower() in self.tables

    # -- reload -----------------------------------------------------------
    def reload(self) -> int:
        """Re-read the policy file and advance the version.

        Returns the new version.
        """
        fresh = Policy.load(self.path) if self.path is not None else Policy.load()
        self.default = fresh.default
        self.tables = fresh.tables
        self.version = max(fresh.version, self.version + 1)
        return self.version
