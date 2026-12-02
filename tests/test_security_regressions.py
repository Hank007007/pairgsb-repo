"""Regression tests for the grey-environment security findings.

Each test maps to a scenario in docs/exchange.md that the happy-path suite
does not cover.  The pre-existing tests are intentionally left untouched.
"""

from __future__ import annotations

import pytest
from helpers import issue_token

from chainmint.cache import IntrospectionCache
from chainmint.exchange import ExchangeService
from chainmint.models import ExchangeError, ExchangeRequest
from chainmint.tokens import TokenInspector
from chainmint.verify import audience_matches, chain_depth


def exchange(token, audience="svc-b", scopes=None):
    return ExchangeRequest(
        subject_token=token,
        requested_audience=audience,
        requested_scopes=scopes or [],
    )


def service_from(config, signer, inspector, cache, revocations, clock):
    return ExchangeService(
        config=config,
        signer=signer,
        inspector=inspector,
        cache=cache,
        revocations=revocations,
        clock=clock,
    )


# --- Section 5: scope degradation -----------------------------------------

def test_resource_scope_does_not_cover_a_different_resource(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read:orders"
    )

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject, scopes=["db:read:users"]))
    assert excinfo.value.code == "invalid_scope"


def test_preview_scopes_does_not_report_uncovered_resource(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read:orders"
    )

    assert service.preview_scopes(subject, ["db:read:users"]) == []
    assert service.preview_scopes(subject, ["db:read:orders"]) == ["db:read:orders"]


def test_resource_grant_does_not_cover_coarse_request(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read:orders"
    )

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject, scopes=["db:read"]))
    assert excinfo.value.code == "invalid_scope"


def test_issued_scope_is_the_requested_subset_not_a_union(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read db:write"
    )

    response = service.handle_exchange(exchange(subject, scopes=["db:read:orders"]))

    assert response.scope.split() == ["db:read:orders"]
    assert "db:write" not in response.scope.split()


def test_coarse_grant_covers_resource_request(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read"
    )

    response = service.handle_exchange(exchange(subject, scopes=["db:read:orders"]))

    assert response.scope == "db:read:orders"


def test_one_uncovered_scope_rejects_the_whole_request(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read:orders"
    )

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(
            exchange(subject, scopes=["db:read:orders", "db:read:users"])
        )
    assert excinfo.value.code == "invalid_scope"


# --- Section 4: audience rules ---------------------------------------------

def test_wildcard_does_not_match_extra_labels():
    assert not audience_matches("svc-b.*", "svc-b.api.v2")


def test_wildcard_does_not_match_bare_prefix():
    assert not audience_matches("svc-b.*", "svc-b")


def test_wildcard_matches_single_label():
    assert audience_matches("svc-b.*", "svc-b.api")
    assert audience_matches("svc-b.*", "svc-b.worker")


def test_audience_matching_is_case_sensitive():
    assert not audience_matches("svc-b.*", "SVC-B.API")
    assert not audience_matches("svc-b", "SVC-B")


def test_audience_matching_does_not_trim_whitespace():
    assert not audience_matches("svc-b.*", " svc-b.api ")
    assert not audience_matches("svc-b", " svc-b ")


def test_subject_without_self_audience_is_rejected(service, signer, clock):
    subject = issue_token(signer, clock, aud=["svc-b"])

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject))
    assert excinfo.value.code == "invalid_audience"


def test_requested_audience_must_be_in_subject_aud(service, signer, clock):
    subject = issue_token(signer, clock, aud=["chainmint", "svc-c"])

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject, audience="svc-b"))
    assert excinfo.value.code == "invalid_audience"


def test_string_aud_claim_is_treated_like_a_list(service, signer, clock):
    subject = issue_token(signer, clock, aud="chainmint")

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject))
    assert excinfo.value.code == "invalid_audience"


def test_uppercase_requested_audience_is_rejected(service, signer, clock):
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"])

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject, audience="SVC-B"))
    assert excinfo.value.code == "invalid_audience"


# --- Section 6: delegation chain -------------------------------------------

def test_each_hop_nests_the_previous_act_claim(service, signer, clock):
    token = issue_token(signer, clock, aud=["chainmint", "svc-b"])

    for expected_depth in range(1, service.config.max_chain_depth + 1):
        response = service.handle_exchange(exchange(token))
        claims = signer.verify(response.access_token)
        assert chain_depth(claims["act"]) == expected_depth
        token = response.access_token


def test_chain_at_the_limit_is_rejected(service, signer, clock):
    act = None
    for _ in range(service.config.max_chain_depth):
        act = {"sub": "svc-a", "iss": signer.issuer, "act": act}
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"], act=act)

    assert chain_depth(act) == service.config.max_chain_depth
    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject))
    assert excinfo.value.code == "chain_too_deep"


def test_fourth_hop_is_rejected_end_to_end(service, signer, clock):
    token = issue_token(signer, clock, aud=["chainmint", "svc-b"])
    for _ in range(service.config.max_chain_depth):
        token = service.handle_exchange(exchange(token)).access_token

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(token))
    assert excinfo.value.code == "chain_too_deep"


# --- Section 7: introspection caching --------------------------------------

def test_cache_entry_expires_with_the_token_exp_even_inside_ttl(
    config, signer, revocations, clock
):
    cache = IntrospectionCache(ttl=config.cache_ttl, clock=clock)
    inspector = TokenInspector(signer, revocations, clock=clock)
    service = service_from(config, signer, inspector, cache, revocations, clock)
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"], ttl=30)

    service.handle_exchange(exchange(subject))
    clock.advance(31)

    assert cache.get(subject) is None
    assert len(cache) == 0
    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject))
    assert excinfo.value.code == "invalid_token"


def test_revoked_token_is_rejected_even_while_cached_positive(
    config, signer, revocations, clock
):
    cache = IntrospectionCache(ttl=config.cache_ttl, clock=clock)
    inspector = TokenInspector(signer, revocations, clock=clock)
    service = service_from(config, signer, inspector, cache, revocations, clock)
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"])

    service.handle_exchange(exchange(subject))
    assert len(cache) == 1

    revocations.revoke(signer.verify(subject)["jti"])

    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(exchange(subject))
    assert excinfo.value.code == "invalid_token"
    assert len(cache) == 0
    assert inspector(subject)["active"] is False


def test_inactive_introspection_is_not_cached(config, signer, revocations, clock):
    cache = IntrospectionCache(ttl=config.cache_ttl, clock=clock)
    inspector = TokenInspector(signer, revocations, clock=clock)
    service = service_from(config, signer, inspector, cache, revocations, clock)

    with pytest.raises(ExchangeError):
        service.handle_exchange(exchange("forged.token"))

    assert len(cache) == 0
