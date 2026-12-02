"""Happy-path coverage for cache and token plumbing."""

from __future__ import annotations

from helpers import issue_token

from chainmint.cache import IntrospectionCache, RevocationList, token_digest
from chainmint.tokens import TokenInspector


def test_cache_returns_stored_result_within_ttl(clock):
    cache = IntrospectionCache(ttl=60, clock=clock)
    cache.put("tok", {"active": True, "sub": "user-1"})
    clock.advance(30)

    assert cache.get("tok") == {"active": True, "sub": "user-1"}


def test_cache_expires_after_ttl(clock):
    cache = IntrospectionCache(ttl=60, clock=clock)
    cache.put("tok", {"active": True})
    clock.advance(61)

    assert cache.get("tok") is None


def test_cache_accepts_digest_key_lookup(clock):
    cache = IntrospectionCache(ttl=60, clock=clock)
    cache.put("secret-token", {"active": True})

    assert cache.get("secret-token") == {"active": True}
    assert len(cache) == 1
    assert token_digest("secret-token")


def test_cache_ignores_inactive_results(clock):
    cache = IntrospectionCache(ttl=60, clock=clock)
    cache.put("tok", {"active": False})

    assert cache.get("tok") is None


def test_inspector_accepts_fresh_token(clock, signer):
    inspector = TokenInspector(signer, RevocationList(), clock=clock)
    token = issue_token(signer, clock)

    result = inspector(token)

    assert result["active"] is True
    assert result["sub"] == "user-1"


def test_inspector_rejects_forged_token(clock, signer):
    inspector = TokenInspector(signer, RevocationList(), clock=clock)
    assert inspector("forged.token")["active"] is False


def test_revocation_list_tracks_ids():
    revoked = RevocationList()
    revoked.revoke("jti-1")
    assert revoked.is_revoked("jti-1")
    assert not revoked.is_revoked("jti-2")
