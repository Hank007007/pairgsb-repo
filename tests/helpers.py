"""Test helpers: deterministic clock and token issuance."""

from __future__ import annotations

from chainmint.tokens import TokenSigner

SIGNING_KEY = b"test-signing-key-0123456789"


class FakeClock:
    def __init__(self, start: float = 1_700_000_000.0) -> None:
        self.now = start

    def __call__(self) -> float:
        return self.now

    def advance(self, seconds: float) -> None:
        self.now += seconds


def issue_token(
    signer: TokenSigner,
    clock: FakeClock,
    *,
    sub: str = "user-1",
    aud="chainmint",
    scope: str = "db:read:orders",
    ttl: int = 600,
    act=None,
    client_id: str = "svc-a",
) -> str:
    claims = {
        "sub": sub,
        "aud": aud,
        "scope": scope,
        "client_id": client_id,
        "iat": clock.now,
        "exp": clock.now + ttl,
        "iss": signer.issuer,
    }
    if act is not None:
        claims["act"] = act
    return signer.mint(claims)
