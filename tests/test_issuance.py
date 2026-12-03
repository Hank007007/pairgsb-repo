"""Baseline tests for meshca: the ordinary, well-formed issuance path."""

from __future__ import annotations

import datetime as _dt

import pytest
from cryptography import x509
from cryptography.x509.oid import ExtendedKeyUsageOID

from meshca.api import IssuanceRequest, MeshCA
from meshca.csr import parse_csr, validate_csr
from meshca.errors import RegistrationError
from meshca.registry import match
from meshca.store import RegistrationEntry, Registry
from meshca.policy import DEFAULT_SVID_TTL
from helpers import load_certificate, make_ca, make_csr, make_signer


def build_service(*entries):
    registry = Registry()
    for entry in entries:
        registry.add_entry(entry)
    ca_key, ca_cert = make_ca()
    signer = make_signer(ca_key, ca_cert)
    return MeshCA(registry, signer), registry


def ledger_entry(**overrides):
    fields = dict(
        entry_id="ledger",
        selectors=("unix:uid=1001",),
        spiffe_id="spiffe://example.org/payments/ledger",
        dns_names=("ledger.payments.svc",),
    )
    fields.update(overrides)
    return RegistrationEntry.create(**fields)


def test_single_selector_single_entry_matches():
    service, registry = build_service(ledger_entry())
    result = match(["unix:uid=1001"], registry)
    assert result.entry.entry_id == "ledger"
    assert result.matched_selectors == ("unix:uid=1001",)


def test_issue_with_matching_spiffe_id():
    service, _ = build_service(ledger_entry())
    request = IssuanceRequest(
        csr_der=make_csr(),
        selectors=("unix:uid=1001",),
        spiffe_id="spiffe://example.org/payments/ledger",
    )
    issued = service.issue(request)
    assert issued.spiffe_id == "spiffe://example.org/payments/ledger"
    assert issued.entry_id == "ledger"

    certificate = load_certificate(issued.certificate_der())
    assert certificate.subject != certificate.issuer


def test_csr_without_extra_extensions_is_accepted():
    csr = parse_csr(make_csr())
    validated = validate_csr(csr)
    assert validated.requested_extensions == ()
    assert validated.key_type == "ec-p256"


def test_default_ttl_applies():
    service, _ = build_service(ledger_entry())
    request = IssuanceRequest(
        csr_der=make_csr(),
        selectors=("unix:uid=1001",),
        spiffe_id="spiffe://example.org/payments/ledger",
    )
    issued = service.issue(request)
    assert issued.ttl == DEFAULT_SVID_TTL

    certificate = load_certificate(issued.certificate_der())
    lifetime = certificate.not_valid_after_utc - certificate.not_valid_before_utc
    assert lifetime > DEFAULT_SVID_TTL
    assert lifetime < DEFAULT_SVID_TTL + _dt.timedelta(minutes=5)


def test_issued_certificate_is_signed_by_the_ca():
    service, _ = build_service(ledger_entry())
    issued = service.issue(
        IssuanceRequest(
            csr_der=make_csr(),
            selectors=("unix:uid=1001",),
            spiffe_id="spiffe://example.org/payments/ledger",
        )
    )
    assert issued.chain[0].subject == service.signer.certificate.subject


def test_disabled_entries_are_ignored():
    registry = Registry()
    registry.add_entry(ledger_entry(enabled=False))
    with pytest.raises(RegistrationError) as excinfo:
        match(["unix:uid=1001"], registry)
    assert excinfo.value.code == "no_match"


def test_unknown_selectors_do_not_match():
    service, registry = build_service(ledger_entry())
    with pytest.raises(Exception) as excinfo:
        match(["k8s:ns=payments"], registry)
    assert excinfo.value.code == "no_match"


def test_extended_key_usage_contains_server_auth():
    service, _ = build_service(ledger_entry())
    issued = service.issue(
        IssuanceRequest(
            csr_der=make_csr(),
            selectors=("unix:uid=1001",),
            spiffe_id="spiffe://example.org/payments/ledger",
        )
    )
    certificate = load_certificate(issued.certificate_der())
    eku = certificate.extensions.get_extension_for_class(x509.ExtendedKeyUsage).value
    assert ExtendedKeyUsageOID.SERVER_AUTH in eku
