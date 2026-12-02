"""Webhook signing secret adapter."""

import secrets

from rotorch.backends.base import Backend


class WebhookBackend(Backend):
    name = "webhook"
    value_prefix = "whsec"

    def generate_value(self, step_id: str) -> str:
        return f"whsec_{secrets.token_urlsafe(24)}"
