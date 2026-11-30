"""Structured audit logging for authorization decisions."""

from __future__ import annotations

import json
import sys
from typing import IO, Optional


def audit_line(
    *,
    decision: str,
    reason: str,
    host: str,
    key_id: str,
    serial: int,
    ca_key_id: str,
    local_account: Optional[str] = None,
    principal: Optional[str] = None,
) -> str:
    """Render one audit record as a single JSON line."""
    record = {
        "decision": decision,
        "reason": reason,
        "host": host,
        "key_id": key_id,
        "serial": serial,
        "ca_key_id": ca_key_id,
    }
    if principal is not None:
        record["principal"] = principal
    if local_account is not None:
        record["local_account"] = local_account
    return json.dumps(record, sort_keys=True)


def write_audit(line: str, stream: Optional[IO[str]] = None) -> None:
    target = stream if stream is not None else sys.stderr
    target.write(line + "\n")
    target.flush()
