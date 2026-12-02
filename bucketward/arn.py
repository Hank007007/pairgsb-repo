"""ARN parsing and pattern matching."""

from __future__ import annotations

import re
from dataclasses import dataclass


@dataclass(frozen=True)
class Arn:
    partition: str
    service: str
    region: str
    account: str
    resource: str

    @property
    def raw(self) -> str:
        return "arn:{}:{}:{}:{}:{}".format(
            self.partition, self.service, self.region, self.account, self.resource
        )


def parse_arn(value: str) -> Arn:
    """Split an ARN into its six fields.

    The resource field may itself contain colons, so only the first five
    separators are significant.
    """
    if not isinstance(value, str):
        raise TypeError("ARN must be a string")
    parts = value.split(":", 5)
    if len(parts) != 6 or parts[0] != "arn":
        raise ValueError("not an ARN: {!r}".format(value))
    return Arn(
        partition=parts[1],
        service=parts[2],
        region=parts[3],
        account=parts[4],
        resource=parts[5],
    )


def arn_account(value: str | None) -> str | None:
    """Return the account component of an ARN, or None when it is empty."""
    if not value:
        return None
    try:
        account = parse_arn(value).account
    except (TypeError, ValueError):
        return None
    return account or None


def wildcard_to_regex(pattern: str) -> str:
    """Translate a wildcard pattern into a regular expression source."""
    pieces = []
    for char in pattern:
        if char == "*":
            pieces.append(".*")
        elif char == "?":
            pieces.append(".")
        else:
            pieces.append(re.escape(char))
    return "".join(pieces)


def match_resource(pattern: str, resource: str) -> bool:
    """Return whether ``resource`` is covered by ``pattern``."""
    if not isinstance(pattern, str) or not isinstance(resource, str):
        return False
    try:
        return re.fullmatch(wildcard_to_regex(pattern), resource) is not None
    except re.error:
        return False


def match_action(pattern: str, action: str) -> bool:
    """Return whether an action name is covered by a policy action pattern."""
    return match_resource(pattern, action)
