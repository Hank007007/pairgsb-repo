"""Existing coverage for the authorization endpoint's happy path."""

from __future__ import annotations

from urllib.parse import parse_qs, urlsplit

from conftest import make_client

CHALLENGE = "a" * 43


def _query(location: str) -> dict[str, list[str]]:
    return parse_qs(urlsplit(location).query)


def test_confidential_client_gets_a_code_after_consent(call):
    client = make_client()
    first = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid profile",
            "state": "xyz",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
        },
    )
    assert first.status_code == 200
    assert "<form" in first.body

    second = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid profile",
            "state": "xyz",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
            "consent": "approve",
        },
        method="POST",
    )
    assert second.status_code == 302
    query = _query(second.location)
    assert "code" in query


def test_exact_redirect_uri_is_accepted(call):
    client = make_client(redirect_uris=("https://app.example.com/cb",))
    response = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
        },
    )
    assert response.status_code == 200


def test_scope_equal_to_registration_is_accepted(call):
    client = make_client(scopes=("openid", "profile", "email"))
    response = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid profile email",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
        },
    )
    assert response.status_code == 200


def test_valid_s256_challenge_length_is_accepted(call):
    client = make_client()
    for length in (43, 64):
        response = call(
            client,
            {
                "client_id": client.client_id,
                "redirect_uri": "https://app.example.com/cb",
                "scope": "openid",
                "code_challenge": "a" * length,
                "code_challenge_method": "S256",
            },
        )
        assert response.status_code == 200


def test_first_time_user_sees_consent(call, consent_store):
    client = make_client()
    response = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
        },
    )
    assert response.status_code == 200
    assert "consent" in response.body


def test_user_who_already_consented_is_not_prompted(call, consent_store):
    client = make_client()
    consent_store.save(("u-1", client.client_id), {"openid", "profile"})
    response = call(
        client,
        {
            "client_id": client.client_id,
            "redirect_uri": "https://app.example.com/cb",
            "scope": "openid profile",
            "code_challenge": CHALLENGE,
            "code_challenge_method": "S256",
        },
    )
    assert response.status_code == 302
    assert "code" in _query(response.location)
