"""Happy-path coverage for the exchange flow.

These tests exercise only requests that are expected to succeed end to end.
"""

from __future__ import annotations

import pytest
from helpers import issue_token

from chainmint.exchange import build_act
from chainmint.models import ExchangeError, ExchangeRequest
from chainmint.verify import audience_values


def test_single_hop_exchange_succeeds(service, signer, clock):
    subject = issue_token(
        signer,
        clock,
        aud=["chainmint", "svc-b"],
        scope="db:read:orders db:read:customers",
    )
    request = ExchangeRequest(
        subject_token=subject,
        requested_audience="svc-b",
        requested_scopes=["db:read:orders"],
    )

    response = service.handle_exchange(request)

    assert response.token_type == "Bearer"
    assert response.audience == "svc-b"
    assert response.expires_in == service.config.default_ttl
    assert "db:read:orders" in response.scope.split()


def test_issued_token_carries_actor_chain(service, signer, clock):
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"])
    response = service.handle_exchange(
        ExchangeRequest(subject_token=subject, requested_audience="svc-b")
    )

    assert response.act is not None
    assert response.act["sub"] == "svc-a"

    claims = service.signer.verify(response.access_token)
    assert "svc-b" in audience_values(claims["aud"])
    assert claims["act"]["sub"] == "svc-a"


def test_delegated_subject_preserves_end_user(service, signer, clock):
    """A subject token that already records one delegation hop still exchanges."""
    prior_act = {"sub": "svc-a", "iss": signer.issuer}
    subject = issue_token(
        signer,
        clock,
        aud=["chainmint", "svc-b"],
        act=prior_act,
    )

    response = service.handle_exchange(
        ExchangeRequest(subject_token=subject, requested_audience="svc-b")
    )

    claims = service.signer.verify(response.access_token)
    assert claims["sub"] == "user-1"
    assert claims["act"]["sub"] == "svc-a"


def test_actor_token_overrides_actor_identity(service, signer, clock):
    subject = issue_token(signer, clock, aud=["chainmint", "svc-b"])
    actor = issue_token(signer, clock, client_id="svc-a-delegate")
    response = service.handle_exchange(
        ExchangeRequest(
            subject_token=subject,
            requested_audience="svc-b",
            actor_token=actor,
        )
    )

    assert response.act["sub"] == "svc-a-delegate"


def test_empty_scope_request_inherits_subject_scope(service, signer, clock):
    subject = issue_token(
        signer, clock, aud=["chainmint", "svc-b"], scope="db:read:orders"
    )
    response = service.handle_exchange(
        ExchangeRequest(subject_token=subject, requested_audience="svc-b")
    )

    assert response.scope == "db:read:orders"


def test_build_act_records_actor(service):
    act = build_act(None, "svc-a", issuer=service.config.issuer)
    assert act["sub"] == "svc-a"
    assert act["iss"] == service.config.issuer


def test_unknown_token_rejected(service):
    with pytest.raises(ExchangeError) as excinfo:
        service.handle_exchange(
            ExchangeRequest(subject_token="not.a-token", requested_audience="svc-b")
        )
    assert excinfo.value.code == "invalid_token"
