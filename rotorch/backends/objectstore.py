"""Object storage access key / secret key adapter."""

import secrets

from rotorch.backends.base import Backend, BackendError, ConflictError


class ObjectStoreBackend(Backend):
    name = "objectstore"
    value_prefix = "AK"

    def generate_value(self, step_id: str) -> str:
        access_key = f"AK{secrets.token_hex(8).upper()}"
        secret_key = secrets.token_urlsafe(18)
        return f"{access_key}/{secret_key}"

    def apply(self, step, idempotency_key, value=None):
        try:
            return super().apply(step, idempotency_key, value)
        except ConflictError as exc:
            raise BackendError(
                f"objectstore: 409 Conflict while applying {step.step_id}"
            ) from exc
