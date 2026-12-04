"""Tests for the exchange endpoint on the normal path."""

from __future__ import annotations

from exchangectl.jwtutil import decode_unverified

from .helpers import CI_KID, IDP_KID, RUNNER_KID


def test_single_trusted_issuer_exchanges_successfully(service, mint):
    subject = mint(kid=CI_KID, sub="ci-runner", scope="build:read", ttl=3000)
    actor = mint(kid=IDP_KID, sub="alice", scope="build:read", ttl=3000)

    result = service.exchange(
        "deploy-bot",
        {
            "subject_token": subject,
            "actor_token": actor,
            "requested_scope": "build:read",
            "audience": "https://build.internal",
            "requested_ttl": 300,
        },
    )

    claims = decode_unverified(result.access_token)
    assert claims["sub"] == "ci-runner"
    assert claims["iss"] == "https://actchain.internal"
    assert result.expires_in == 300


def test_request_scope_already_matches_subject(service, mint):
    subject = mint(
        kid=CI_KID,
        sub="ci-runner",
        scope="deploy:write artifacts:read",
        ttl=3000,
    )
    actor = mint(
        kid=IDP_KID,
        sub="alice",
        scope="deploy:write artifacts:read",
        ttl=3000,
    )

    result = service.exchange(
        "deploy-bot",
        {
            "subject_token": subject,
            "actor_token": actor,
            "requested_scope": "deploy:write artifacts:read",
            "audience": "https://deploy.internal",
            "requested_ttl": 300,
        },
    )

    assert result.scope == ("artifacts:read", "deploy:write")
    signed_scope = decode_unverified(result.access_token)["scope"]
    assert set(signed_scope.split()) == {"artifacts:read", "deploy:write"}


def test_request_without_actor_for_client_that_allows_it(service, mint):
    subject = mint(kid=RUNNER_KID, sub="runner-17", scope="release:publish", ttl=3000)

    result = service.exchange(
        "release-runner",
        {
            "subject_token": subject,
            "requested_scope": "release:publish",
            "audience": "https://deploy.internal",
            "requested_ttl": 200,
        },
    )

    claims = decode_unverified(result.access_token)
    assert "act" not in claims
    assert result.expires_in == 200


def test_single_requested_audience_is_echoed(service, mint):
    subject = mint(kid=IDP_KID, sub="collector", scope="audit:read", ttl=3000)

    result = service.exchange(
        "audit-collector",
        {
            "subject_token": subject,
            "requested_scope": "audit:read",
            "audience": "https://audit.internal",
            "requested_ttl": 100,
        },
    )

    assert result.audience == ("https://audit.internal",)
    assert decode_unverified(result.access_token)["aud"] == ["https://audit.internal"]


def test_requested_ttl_below_policy_max_ttl_is_respected(service, mint):
    subject = mint(kid=CI_KID, sub="ci-runner", scope="build:read", ttl=3000)
    actor = mint(kid=IDP_KID, sub="alice", scope="build:read", ttl=3000)

    result = service.exchange(
        "deploy-bot",
        {
            "subject_token": subject,
            "actor_token": actor,
            "requested_scope": "build:read",
            "audience": "https://build.internal",
            "requested_ttl": 120,
        },
    )

    assert result.expires_in == 120
