"""Email delivery channel."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from .. import store


def send(tenant_id: str, template: str, context: Mapping[str, Any]) -> str:
    """Render *template* for *tenant_id* and return the message body."""

    return store.render_message(tenant_id, template, context)
