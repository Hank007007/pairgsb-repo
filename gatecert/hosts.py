"""Host policy loading and principal mapping."""

from __future__ import annotations

import base64
import json
import re
from dataclasses import dataclass, field
from typing import Any, Optional, Pattern


@dataclass
class HostPolicy:
    """The authorization policy a target host applies to presented certs."""

    host: str
    allowed_cas: list[bytes] = field(default_factory=list)
    allow_principals: list[str] = field(default_factory=list)
    deny_principals: list[str] = field(default_factory=list)
    principal_map: list[tuple[Pattern[str], str]] = field(default_factory=list)
    principal_patterns: bool = False
    allow_options: dict[str, list[str]] = field(default_factory=dict)
    require_extensions: list[str] = field(default_factory=list)


def _decode_ca(value: str) -> bytes:
    text = value.strip()
    if text.startswith("ssh-ed25519 "):
        _, b64 = text.split(None, 1)
        return base64.b64decode(b64)
    return base64.b64decode(text)


def _compile_mapping(entries: Any) -> list[tuple[Pattern[str], str]]:
    compiled: list[tuple[Pattern[str], str]] = []
    if not entries:
        return compiled
    for item in entries:
        if isinstance(item, dict):
            pattern = item["pattern"]
            account = item.get("account", item.get("local", ""))
        else:
            pattern, account = item
        compiled.append((re.compile(pattern), account))
    return compiled


def load_host_policy(path: str) -> HostPolicy:
    """Load a host policy document from ``path``.

    Host policies are JSON documents maintained by each owning team; see
    ``docs/host-policy.md`` for the schema.
    """
    with open(path, "r", encoding="utf-8") as handle:
        raw = json.load(handle)

    allowed_cas = [_decode_ca(item) for item in raw.get("allowed_cas", [])]
    allow_principals = list(raw.get("allow_principals", []))
    deny_principals = list(raw.get("deny_principals", []))
    principal_map = _compile_mapping(raw.get("principal_map", []))
    allow_options = {
        str(name): [str(v) for v in values]
        for name, values in raw.get("allow_options", {}).items()
    }
    principal_patterns = bool(raw.get("principal_patterns", False))
    require_extensions = list(raw.get("require_extensions", []))

    return HostPolicy(
        host=str(raw.get("host", "")),
        allowed_cas=allowed_cas,
        allow_principals=allow_principals,
        deny_principals=deny_principals,
        principal_map=principal_map,
        principal_patterns=principal_patterns,
        allow_options=allow_options,
        require_extensions=require_extensions,
    )


def map_principal(policy: HostPolicy, principal: str) -> Optional[str]:
    """Map a certificate principal to a local account name.

    Rules are anchored to the whole principal and the first matching rule
    wins.  Returns ``None`` when no rule in ``policy.principal_map`` maps
    the principal.
    """
    for pattern, target in policy.principal_map:
        match = pattern.fullmatch(principal)
        if match is None:
            continue
        if "$0" in target:
            return match.expand(target.replace("$0", r"\g<0>"))
        try:
            return match.expand(target)
        except (re.error, IndexError):
            return target
    return None
