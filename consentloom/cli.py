"""Command-line front end for exercising the authorization endpoint.

Usage::

    python -m consentloom.cli \
        --client-id web-app \
        --redirect-uri https://app.example.com/cb \
        --scope "openid profile" \
        --state abc \
        --code-challenge <43..128 char base64url> \
        --code-challenge-method S256 \
        --user u-1001

The command loads the client registry and consent records, runs the
endpoint once against a synthetic request and prints the resulting
response in a small human-readable form.
"""

from __future__ import annotations

import argparse
import base64
import json
import sys
from datetime import datetime, timezone
from pathlib import Path

from .audit import AuditLog
from .authorize import AuthorizeContext, AuthorizeRequest, handle_authorize
from .clients import load_clients
from .consent import ConsentStore, load_consents

ROOT = Path(__file__).resolve().parent.parent
DATA = ROOT / "data"


def _session_header(user: str, auth_time: str) -> str:
    payload = json.dumps({"user_id": user, "auth_time": auth_time}).encode("utf-8")
    return base64.urlsafe_b64encode(payload).decode("ascii").rstrip("=")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="consentloom")
    parser.add_argument("--clients", default=str(DATA / "clients.json"))
    parser.add_argument("--consents", default=str(DATA / "consents.json"))
    parser.add_argument("--client-id", required=True)
    parser.add_argument("--redirect-uri", required=True)
    parser.add_argument("--scope", default="")
    parser.add_argument("--state", default="")
    parser.add_argument("--code-challenge", default="")
    parser.add_argument("--code-challenge-method", default="")
    parser.add_argument("--prompt", default="")
    parser.add_argument("--max-age", default=None)
    parser.add_argument("--user", default="")
    parser.add_argument("--auth-time", default=None)
    parser.add_argument("--method", default="GET", choices=["GET", "POST"])
    parser.add_argument("--consent", default=None, choices=["approve"])
    return parser


def main(argv: list[str] | None = None) -> int:
    args = build_parser().parse_args(argv)

    clients = load_clients(args.clients)
    store = ConsentStore()
    load_consents(args.consents, store)

    params = {
        "client_id": args.client_id,
        "redirect_uri": args.redirect_uri,
        "scope": args.scope,
        "state": args.state,
        "code_challenge": args.code_challenge,
        "code_challenge_method": args.code_challenge_method,
        "response_type": "code",
    }
    if args.prompt:
        params["prompt"] = args.prompt
    if args.max_age is not None:
        params["max_age"] = args.max_age
    if args.consent:
        params["consent"] = args.consent

    headers: dict[str, str] = {}
    if args.user:
        auth_time = args.auth_time or datetime.now(timezone.utc).isoformat()
        headers["X-Consentloom-Session"] = _session_header(args.user, auth_time)

    request = AuthorizeRequest(params=params, headers=headers, method=args.method)
    context = AuthorizeContext(clients=clients, consent=store, audit=AuditLog(stream=sys.stderr))
    response = handle_authorize(request, context)

    print(f"status: {response.status_code}")
    for name, value in response.headers.items():
        print(f"{name}: {value}")
    if response.body:
        print()
        print(response.body)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
