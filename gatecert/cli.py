"""Command line entry points for the signing service and the bastion hook."""

from __future__ import annotations

import argparse
import base64
import json
import sys
from typing import Optional, Sequence

from . import audit
from .authorize import authorize_login
from .ca import CA, ca_key_id, encode_ca_private_key, issue_certificate
from .cert import parse_certificate
from .hosts import load_host_policy
from .revoke import Krl

EXIT_ALLOW = 0
EXIT_DENY = 1
EXIT_USAGE = 2


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="gatecert")
    sub = parser.add_subparsers(dest="command", required=True)

    issue = sub.add_parser("issue", help="issue a short-lived user certificate")
    issue.add_argument("--ca-key", required=True, help="CA private key file")
    issue.add_argument("--ca-name", default="default", help="CA environment name")
    issue.add_argument("--key-id", required=True)
    issue.add_argument("--principal", action="append", default=[])
    issue.add_argument("--valid-after", type=int, required=True)
    issue.add_argument("--valid-before", type=int, required=True)
    issue.add_argument("--serial", type=int, default=None)
    issue.add_argument("--option", action="append", default=[], metavar="NAME=VALUE")
    issue.add_argument("--extension", action="append", default=[])
    issue.add_argument("--comment", default="")
    issue.add_argument("--out", default="-")

    check = sub.add_parser("check", help="authorize a certificate against a host policy")
    check.add_argument("--cert", required=True, help="certificate blob (base64 or path)")
    check.add_argument("--policy", required=True, help="host policy JSON")
    check.add_argument("--krl", default=None, help="revocation list JSON")
    check.add_argument("--source-ip", default=None)
    check.add_argument("--audit-stream", default=None, help="append audit lines here")

    keyid = sub.add_parser("key-id", help="print the CA key id for a CA private key")
    keyid.add_argument("--ca-key", required=True)
    keyid.add_argument("--ca-name", default="default")

    gen = sub.add_parser("gen-ca", help="generate a CA private key")
    gen.add_argument("--out", required=True)

    return parser


def _load_ca(path: str, name: str) -> CA:
    from .ca import load_ca_private_key

    return load_ca_private_key(path, name)


def _decode_blob(data: bytes) -> bytes:
    stripped = data.strip()
    if stripped.startswith(b"-----BEGIN"):
        stripped = b"".join(
            line.strip()
            for line in stripped.splitlines()
            if not line.startswith(b"-----")
        )
    if stripped.startswith(b"ssh-ed25519-cert"):
        stripped = stripped.split(None, 1)[1]
    try:
        return base64.b64decode(stripped, validate=True)
    except (ValueError, base64.binascii.Error):
        return data


def _read_cert(value: str) -> bytes:
    if value == "-":
        return _decode_blob(sys.stdin.buffer.read())
    try:
        with open(value, "rb") as handle:
            return _decode_blob(handle.read())
    except OSError:
        return _decode_blob(value.encode("ascii"))


def _parse_pairs(values: Sequence[str]) -> dict[str, str]:
    pairs: dict[str, str] = {}
    for item in values:
        name, sep, value = item.partition("=")
        pairs[name] = value if sep else ""
    return pairs


def cmd_issue(args: argparse.Namespace) -> int:
    ca = _load_ca(args.ca_key, args.ca_name)
    try:
        blob = issue_certificate(
            ca,
            args.key_id,
            args.principal,
            args.valid_after,
            args.valid_before,
            serial=args.serial,
            critical_options=_parse_pairs(args.option),
            extensions=args.extension,
            comment=args.comment,
        )
    except ValueError as exc:
        sys.stderr.write(f"gatecert: cannot issue certificate: {exc}\n")
        return EXIT_USAGE
    encoded = base64.b64encode(blob).decode("ascii")
    if args.out == "-":
        sys.stdout.write(encoded + "\n")
    else:
        with open(args.out, "w", encoding="ascii") as handle:
            handle.write(encoded + "\n")
    return 0


def cmd_check(args: argparse.Namespace) -> int:
    certificate = parse_certificate(_read_cert(args.cert))
    policy = load_host_policy(args.policy)
    krl = Krl()
    if args.krl:
        with open(args.krl, "r", encoding="utf-8") as handle:
            krl = Krl.from_json(handle.read())

    stream = None
    if args.audit_stream:
        stream = open(args.audit_stream, "a", encoding="utf-8")
    try:
        decision = authorize_login(
            certificate,
            policy,
            krl,
            source_ip=args.source_ip,
            stream=stream,
        )
    finally:
        if stream is not None:
            stream.close()

    sys.stdout.write(decision.audit + "\n")
    return EXIT_ALLOW if decision.allowed else EXIT_DENY


def cmd_key_id(args: argparse.Namespace) -> int:
    ca = _load_ca(args.ca_key, args.ca_name)
    sys.stdout.write(ca_key_id(ca.public_key_blob) + "\n")
    return 0


def cmd_gen_ca(args: argparse.Namespace) -> int:
    from cryptography.hazmat.primitives import serialization
    from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

    key = Ed25519PrivateKey.generate()
    raw = key.private_bytes(
        serialization.Encoding.Raw,
        serialization.PrivateFormat.Raw,
        serialization.NoEncryption(),
    )
    ca = CA.from_private_bytes("default", raw)
    with open(args.out, "wb") as handle:
        handle.write(encode_ca_private_key(ca))
    return 0


def main(argv: Optional[Sequence[str]] = None) -> int:
    parser = _build_parser()
    args = parser.parse_args(argv)
    handlers = {
        "issue": cmd_issue,
        "check": cmd_check,
        "key-id": cmd_key_id,
        "gen-ca": cmd_gen_ca,
    }
    return handlers[args.command](args)


if __name__ == "__main__":  # pragma: no cover
    raise SystemExit(main())
