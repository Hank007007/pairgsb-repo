"""Parameter floor, target parameters and defaults for password hashing."""

from __future__ import annotations

from dataclasses import dataclass, field

# Parameters used for every newly generated scrypt hash. Values are kept as
# strings because they are loaded from deployment configuration.
TARGET_PARAMS: dict[str, str] = {"ln": "15", "r": "8", "p": "1"}

# Minimum acceptable parameters. Values are integers.
MINIMUM_PARAMS: dict[str, int] = {"ln": 14, "r": 8, "p": 1}

# Minimum acceptable iteration count for historical pbkdf2_sha256 values.
MINIMUM_ITERATIONS = 200_000


@dataclass(frozen=True)
class Policy:
    """Hashing policy: what to produce now and what is still acceptable."""

    target_params: dict[str, str] = field(default_factory=lambda: dict(TARGET_PARAMS))
    minimum_params: dict[str, int] = field(default_factory=lambda: dict(MINIMUM_PARAMS))
    minimum_iterations: int = MINIMUM_ITERATIONS

    def minimum_ok(self, params: dict[str, int]) -> bool:
        """Return whether ``params`` meet the configured floor.

        Scrypt maps use the ``ln``/``r``/``p`` floor in :attr:`minimum_params`.
        A historical ``pbkdf2_sha256`` map carries ``iterations`` and is
        checked against :attr:`minimum_iterations` (hash-policy.md 3.4).
        """
        if "iterations" in params:
            return int(params["iterations"]) >= self.minimum_iterations
        for name, floor in self.minimum_params.items():
            if name not in params:
                return False
            if int(params[name]) < int(floor):
                return False
        return True


DEFAULT_POLICY = Policy()


def target_scrypt_params(policy: Policy | None = None) -> dict[str, int]:
    """The current scrypt parameters as integers."""
    source = (policy or DEFAULT_POLICY).target_params
    return {name: int(source[name]) for name in ("ln", "r", "p")}
