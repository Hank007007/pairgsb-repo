"""Versioned pepper keyring."""

from __future__ import annotations

from dataclasses import dataclass, field


class PepperError(LookupError):
    """Raised when pepper material cannot be resolved."""


@dataclass
class Keyring:
    """A set of pepper secrets indexed by opaque version identifiers."""

    keys: dict[str, bytes] = field(default_factory=dict)
    current: str = ""

    def get(self, version: str | None) -> bytes:
        """Return the pepper secret for ``version``.

        Resolution is by exact key id, as required by ``hash-policy.md``
        4.2: a named id that the keyring does not contain (and a missing id)
        is a configuration error. The current key is never substituted for
        an id recorded in a stored value.
        """
        if version is None or version not in self.keys:
            raise PepperError(
                f"pepper key id {version!r} is not available in the keyring"
            )
        return self.keys[version]

    def add(self, version: str, secret: bytes, *, make_current: bool = False) -> None:
        """Register ``secret`` under ``version``."""
        if not version:
            raise ValueError("pepper version must be a non-empty string")
        if not secret:
            raise ValueError("pepper secret must be non-empty")
        self.keys[version] = secret
        if make_current or not self.current:
            self.current = version

    def rotate(self, version: str, secret: bytes) -> None:
        """Add a new version and make it current."""
        self.add(version, secret, make_current=True)

    def versions(self) -> tuple[str, ...]:
        return tuple(self.keys)

    @classmethod
    def from_mapping(
        cls, mapping: dict[str, bytes | str], current: str
    ) -> "Keyring":
        keys = {
            version: secret.encode("utf-8") if isinstance(secret, str) else secret
            for version, secret in mapping.items()
        }
        keyring = cls(keys=keys, current=current)
        if current not in keys:
            raise ValueError(f"current pepper version {current!r} is not in the keyring")
        return keyring
