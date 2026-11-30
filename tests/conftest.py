"""Shared fixtures for the consentloom test suite."""

from __future__ import annotations

import base64
import json
from datetime import datetime, timezone

import pytest

from consentloom.audit import AuditLog
from consentloom.authorize import AuthorizeContext, AuthorizeRequest, handle_authorize
from consentloom.clients import Client
from consentloom.consent import ConsentStore


class MemoryStream:
    """A writable text stream that keeps the written lines."""

    def __init__(self) -> None:
        self.lines: list[str] = []

    def write(self, text: str) -> int:
        if text:
            self.lines.extend(text.splitlines())
        return len(text)

    def flush(self) -> None:
        return None


def make_client(
    client_id: str = "test-client",
    *,
    type: str = "confidential",
    redirect_uris: tuple[str, ...] = ("https://app.example.com/cb",),
    scopes: tuple[str, ...] = ("openid", "profile"),
    require_pkce: bool = True,
) -> Client:
    return Client(
        client_id=client_id,
        type=type,
        redirect_uris=redirect_uris,
        scopes=scopes,
        require_pkce=require_pkce,
    )


def session_header(user_id: str = "u-1", auth_time: str | None = None) -> dict[str, str]:
    auth_time = auth_time or datetime.now(timezone.utc).isoformat()
    payload = json.dumps({"user_id": user_id, "auth_time": auth_time}).encode("utf-8")
    raw = base64.urlsafe_b64encode(payload).decode("ascii").rstrip("=")
    return {"X-Consentloom-Session": raw}


@pytest.fixture
def stream() -> MemoryStream:
    return MemoryStream()


@pytest.fixture
def audit(stream: MemoryStream) -> AuditLog:
    return AuditLog(stream=stream)


@pytest.fixture
def consent_store() -> ConsentStore:
    return ConsentStore()


@pytest.fixture
def call(audit, consent_store, stream):
    """Return a helper that runs one authorization request."""

    def _call(client: Client, params: dict[str, str], **kwargs):
        request = AuthorizeRequest(
            params=params,
            headers=kwargs.get("headers", session_header()),
            method=kwargs.get("method", "GET"),
        )
        context = AuthorizeContext(
            clients={client.client_id: client},
            consent=consent_store,
            audit=audit,
            now=kwargs.get("now", lambda: 1_800_000_000.0),
        )
        return handle_authorize(request, context)

    return _call


@pytest.fixture
def consent_events(stream: MemoryStream):
    def _events() -> list[dict]:
        return [json.loads(line) for line in stream.lines if line.strip()]

    return _events
