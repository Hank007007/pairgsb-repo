"""Tests over the checked-in certificate and policy vectors."""

from __future__ import annotations

import base64
import os

from gatecert.cert import parse_certificate, verify_ca_signature
from gatecert.hosts import load_host_policy

HERE = os.path.dirname(os.path.abspath(__file__))
CERT_DIR = os.path.join(HERE, os.pardir, "testdata", "certs")
POLICY_DIR = os.path.join(HERE, os.pardir, "testdata", "policies")


def _load(name: str) -> bytes:
    with open(os.path.join(CERT_DIR, name), "r", encoding="ascii") as handle:
        body = "".join(line.strip() for line in handle if not line.startswith("-"))
    return base64.b64decode(body)


def test_vectors_parse():
    for name in ("alice-user-cert.pem", "bob-user-cert.pem", "svc-deploy-cert.pem"):
        certificate = parse_certificate(_load(name))
        assert certificate.principals


def test_alice_vector_fields():
    certificate = parse_certificate(_load("alice-user-cert.pem"))
    assert certificate.key_id == "alice@corp.example"
    assert certificate.principals == ["alice"]
    assert certificate.critical_options == {}


def test_alice_vector_signed_by_the_ca_web01_trusts():
    certificate = parse_certificate(_load("alice-user-cert.pem"))
    policy = load_host_policy(os.path.join(POLICY_DIR, "web01.json"))

    assert verify_ca_signature(certificate, policy.allowed_cas) is True
