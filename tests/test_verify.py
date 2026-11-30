from __future__ import annotations

from gatecert.ca import issue_certificate
from gatecert.cert import parse_certificate, verify_ca_signature


def test_self_signed_certificate_verifies_against_its_own_key(ca):
    blob = issue_certificate(ca, "alice@example", ["alice"], 1_700_000_000, 1_700_003_600)
    certificate = parse_certificate(blob)

    assert verify_ca_signature(certificate, [ca.public_key_blob]) is True


def test_certificate_signature_is_bound_to_the_body(ca):
    blob = issue_certificate(ca, "alice@example", ["alice"], 1_700_000_000, 1_700_003_600)
    certificate = parse_certificate(blob)

    corrupted = parse_certificate(blob[:-64] + b"\x00" * 64)

    assert verify_ca_signature(certificate, [ca.public_key_blob]) is True
    assert verify_ca_signature(corrupted, [ca.public_key_blob]) is False
