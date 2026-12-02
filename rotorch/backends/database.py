"""Database account password adapter."""

from rotorch.backends.base import Backend


class DatabaseBackend(Backend):
    name = "database"
    value_prefix = "db"

    def generate_value(self, step_id: str) -> str:
        # Database passwords are opaque high-entropy strings.
        return super().generate_value(step_id)
