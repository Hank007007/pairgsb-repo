"""Third-party API key adapter."""

import secrets

from rotorch.backends.base import Backend


class ApiKeyBackend(Backend):
    name = "apikey"
    value_prefix = "sk"

    def generate_value(self, step_id: str) -> str:
        return f"sk_{secrets.token_hex(20)}"
