"""Command line entry point for a local end-to-end exchange.

Run ``python -m chainmint`` to mint a subject token, exchange it, and print the
issued token and its decoded claims.
"""

from __future__ import annotations

import json
import time

from .cache import IntrospectionCache, RevocationList
from .exchange import ExchangeService
from .models import ExchangeConfig, ExchangeRequest
from .tokens import TokenInspector, TokenSigner


def main() -> int:
    config = ExchangeConfig()
    signer = TokenSigner(b"local-demo-signing-key", issuer=config.issuer)
    revocations = RevocationList()
    inspector = TokenInspector(signer, revocations, clock=time.time)
    service = ExchangeService(
        config=config,
        signer=signer,
        inspector=inspector,
        cache=IntrospectionCache(ttl=config.cache_ttl, clock=time.time),
        revocations=revocations,
        clock=time.time,
    )

    now = time.time()
    subject = signer.mint(
        {
            "sub": "user-1",
            "aud": ["chainmint", "svc-b"],
            "scope": "db:read:orders db:read:customers",
            "client_id": "svc-a",
            "iat": now,
            "exp": now + 600,
        }
    )

    response = service.handle_exchange(
        ExchangeRequest(
            subject_token=subject,
            requested_audience="svc-b",
            requested_scopes=["db:read:orders"],
        )
    )

    print(json.dumps(response.as_dict(), indent=2))
    print("\ndecoded claims:")
    print(json.dumps(signer.verify(response.access_token), indent=2))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
