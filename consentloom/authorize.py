"""The ``/authorize`` endpoint.

The endpoint receives a request that has already passed through the login
middleware.  It resolves the client, validates the redirect URI, narrows
the requested scope, checks PKCE, decides between an immediate grant, a
consent screen and a re-authentication round-trip, and finally mints an
authorization code.
"""

from __future__ import annotations

import html
import time
from dataclasses import dataclass, field
from typing import Callable, Mapping
from urllib.parse import parse_qsl, urlencode, urlsplit, urlunsplit

from .audit import AuditLog
from .clients import Client
from .consent import ConsentStore, needs_consent, record
from .grants import ScopeError, issue_code, parse_scope
from .pkce import check_challenge
from .sessions import auth_age, current_session

__all__ = ["AuthorizeRequest", "AuthorizeContext", "AuthorizeResponse", "handle_authorize"]


@dataclass(frozen=True)
class AuthorizeRequest:
    """An inbound authorization request.

    ``params`` holds the merged query/body parameters.  ``headers`` is the
    inbound header mapping handed over by the login middleware.
    """

    params: Mapping[str, str] = field(default_factory=dict)
    headers: Mapping[str, str] | None = None
    method: str = "GET"


@dataclass
class AuthorizeContext:
    """Per-deployment collaborators for the endpoint."""

    clients: Mapping[str, Client]
    consent: ConsentStore
    audit: AuditLog
    now: Callable[[], float] = time.time


@dataclass
class AuthorizeResponse:
    """The endpoint's answer: a redirect or a locally rendered page."""

    status_code: int
    headers: dict[str, str] = field(default_factory=dict)
    body: str = ""

    @property
    def location(self) -> str | None:
        return self.headers.get("Location")


def _redirect(location: str) -> AuthorizeResponse:
    return AuthorizeResponse(status_code=302, headers={"Location": location})


def _page(status_code: int, title: str, detail: str) -> AuthorizeResponse:
    body = (
        "<!doctype html><html><head><meta charset=\"utf-8\">"
        f"<title>{html.escape(title)}</title></head>"
        f"<body><h1>{html.escape(title)}</h1>"
        f"<p>{html.escape(detail)}</p></body></html>"
    )
    return AuthorizeResponse(
        status_code=status_code,
        headers={"Content-Type": "text/html; charset=utf-8"},
        body=body,
    )


def _with_query(base: str, **params: str | None) -> str:
    parts = urlsplit(base)
    query = parse_qsl(parts.query, keep_blank_values=True)
    query.extend((key, value) for key, value in params.items() if value is not None)
    return urlunsplit((parts.scheme, parts.netloc, parts.path, urlencode(query), parts.fragment))


def _consent_form(
    params: Mapping[str, str],
    client: Client,
    granted: list[str],
) -> AuthorizeResponse:
    hidden: list[str] = []
    for name in (
        "client_id",
        "redirect_uri",
        "state",
        "code_challenge",
        "code_challenge_method",
        "prompt",
        "max_age",
        "response_type",
    ):
        value = params.get(name)
        if value is not None:
            hidden.append(
                f'<input type="hidden" name="{html.escape(name)}" '
                f'value="{html.escape(value)}">'
            )
    hidden.append(
        f'<input type="hidden" name="scope" value="{html.escape(" ".join(granted))}">'
    )
    hidden.append('<input type="hidden" name="consent" value="approve">')

    body = (
        "<!doctype html><html><head><meta charset=\"utf-8\">"
        "<title>Authorize application</title></head><body>"
        f"<h1>{html.escape(client.client_id)} is requesting access</h1>"
        f"<p>Scopes: {html.escape(' '.join(granted) or '(none)')}</p>"
        '<form method="post" action="/authorize">'
        + "".join(hidden)
        + '<button type="submit">Allow</button>'
        "</form></body></html>"
    )
    return AuthorizeResponse(
        status_code=200,
        headers={"Content-Type": "text/html; charset=utf-8"},
        body=body,
    )


def handle_authorize(request: AuthorizeRequest, ctx: AuthorizeContext) -> AuthorizeResponse:
    """Process one authorization request and return the endpoint response."""
    params = dict(request.params)
    client_id = params.get("client_id", "")
    client = ctx.clients.get(client_id)

    if client is None:
        ctx.audit.write(
            action="authorize",
            client_id=client_id or None,
            decision="unknown_client",
            granted=False,
        )
        return _page(400, "Unknown client", "The requested client is not registered.")

    redirect_uri = params.get("redirect_uri", "")
    state = params.get("state", "")
    prompts = set((params.get("prompt") or "").split())

    if not client.uri_matches(redirect_uri):
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="invalid_redirect_uri",
            granted=False,
        )
        return _page(
            400,
            "Invalid redirect URI",
            "The redirect URI does not match the client registration.",
        )

    raw_scope = params.get("scope", "")
    try:
        granted = list(parse_scope(raw_scope, client.scopes))
    except ScopeError:
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="invalid_scope",
            granted=False,
        )
        return _redirect(
            _with_query(redirect_uri, error="invalid_scope", state=state or None)
        )

    challenge = params.get("code_challenge") or None
    method = params.get("code_challenge_method") or None
    if challenge:
        pkce_ok = check_challenge(challenge, method)
    else:
        pkce_ok = not client.require_pkce

    if not pkce_ok:
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="invalid_pkce",
            granted=False,
        )
        return _redirect(
            _with_query(redirect_uri, error="invalid_request", state=state or None)
        )

    session = current_session(request.headers)
    if session is None:
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="login_required",
            granted=False,
        )
        if "none" in prompts:
            return _redirect(
                _with_query(redirect_uri, error="login_required", state=state or None)
            )
        return _redirect("/login")

    reauth = "login" in prompts
    max_age_raw = params.get("max_age")
    if max_age_raw is not None:
        try:
            max_age = int(max_age_raw)
            age = auth_age(session, now=ctx.now())
        except (TypeError, ValueError):
            reauth = True
        else:
            if max_age <= 0 or age > max_age:
                reauth = True

    if reauth:
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="login_required",
            granted=False,
            user_id=session.user_id,
        )
        if "none" in prompts:
            return _redirect(
                _with_query(redirect_uri, error="login_required", state=state or None)
            )
        return _redirect("/login")

    approving = request.method.upper() == "POST" and params.get("consent") == "approve"
    if approving:
        record(ctx.consent, session.user_id, client.client_id, granted)
        entry = issue_code(
            client_id=client.client_id,
            user_id=session.user_id,
            redirect_uri=redirect_uri,
            scope=" ".join(granted),
            code_challenge=challenge or "",
            code_challenge_method=method or "",
        )
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="granted",
            granted=True,
            user_id=session.user_id,
        )
        return _redirect(_with_query(redirect_uri, code=entry.code, state=state or None))

    if "consent" in prompts or needs_consent(
        ctx.consent, session.user_id, client.client_id, granted
    ):
        ctx.audit.write(
            action="authorize",
            client_id=client.client_id,
            decision="consent_required",
            granted=False,
            user_id=session.user_id,
        )
        if "none" in prompts:
            return _redirect(
                _with_query(redirect_uri, error="consent_required", state=state or None)
            )
        return _consent_form(params, client, granted)

    entry = issue_code(
        client_id=client.client_id,
        user_id=session.user_id,
        redirect_uri=redirect_uri,
        scope=" ".join(granted),
        code_challenge=challenge or "",
        code_challenge_method=method or "",
    )
    ctx.audit.write(
        action="authorize",
        client_id=client.client_id,
        decision="granted",
        granted=True,
        user_id=session.user_id,
    )
    return _redirect(_with_query(redirect_uri, code=entry.code, state=state or None))
