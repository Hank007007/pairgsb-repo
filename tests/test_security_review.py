"""Regressions for the security review (INC-2023-014 / INC-2024-007 family).

The baseline suites cover the happy path; these tests pin the normative
MUST behaviour in docs/registration.md and docs/svid-issuance.md that the
review found unimplemented.
"""

from __future__ import annotations

import datetime as _dt

import pytest
from cryptography import x509
from cryptography.hazmat.primitives.serialization import Encoding
from cryptography.hazmat.primitives.asymmetric import ec, ed25519
from cryptography.x509.oid import ExtendedKeyUsageOID

from meshca.api import IssuanceRequest, MeshCA
from meshca.csr import parse_csr, validate_csr
from meshca.errors import CSRValidationError, IssuanceError, RegistrationError
from meshca.policy import DEFAULT_SVID_TTL, MAX_SVID_TTL
from meshca.registry import match
from meshca.store import RegistrationEntry, Registry
from helpers import load_certificate, make_ca, make_csr, make_signer


NOW = _dt.datetime(2026, 11, 20, 9, 0, 0, tzinfo=_dt.timezone.utc)


def ledger_entry(**overrides):
    fields = dict(
        entry_id="ledger",
        selectors=("unix:uid=1001", "k8s:sa=ledger"),
        spiffe_id="spiffe://example.org/payments/ledger",
        dns_names=("ledger.payments.svc", "ledger.payments.cluster.local"),
        ttl_seconds=600,
    )
    fields.update(overrides)
    return RegistrationEntry.create(**fields)


def reporter_entry(**overrides):
    fields = dict(
        entry_id="reporter",
        selectors=("unix:uid=1001",),
        spiffe_id="spiffe://example.org/reporting/sidecar",
        dns_names=("reporter.svc",),
    )
    fields.update(overrides)
    return RegistrationEntry.create(**fields)


def build_service(*entries, trust_domain="example.org"):
    registry = Registry()
    for entry in entries:
        registry.add_entry(entry)
    ca_key, ca_cert = make_ca(trust_domain=trust_domain)
    signer = make_signer(ca_key, ca_cert, trust_domain=trust_domain)
    return MeshCA(registry, signer, clock=lambda: NOW), registry, signer


def issue(service, **overrides):
    fields = dict(
        csr_der=make_csr(),
        selectors=("unix:uid=1001", "k8s:sa=ledger"),
    )
    fields.update(overrides)
    return service.issue(IssuanceRequest(**fields))


# -- registration.md 2.3 / 3.1: conjunction, specificity, ambiguity --------


def test_partial_selector_set_does_not_match_conjunctive_entry():
    registry = Registry()
    registry.add_entry(ledger_entry())
    registry.add_entry(reporter_entry())
    result = match(["unix:uid=1001"], registry)
    assert result.entry.entry_id == "reporter"


def test_more_specific_entry_wins_regardless_of_insertion_order():
    for reverse in (False, True):
        registry = Registry()
        entries = [ledger_entry(), reporter_entry()]
        for entry in reversed(entries) if reverse else entries:
            registry.add_entry(entry)
        result = match(["unix:uid=1001", "k8s:sa=ledger"], registry)
        assert result.entry.entry_id == "ledger"


def test_equally_specific_entries_are_ambiguous():
    registry = Registry()
    registry.add_entry(
        reporter_entry(entry_id="a", selectors=("unix:uid=1001", "k8s:ns=a"))
    )
    registry.add_entry(
        ledger_entry(entry_id="b", selectors=("unix:uid=1001", "k8s:ns=b"))
    )
    with pytest.raises(RegistrationError) as excinfo:
        match(["unix:uid=1001", "k8s:ns=a", "k8s:ns=b"], registry)
    assert excinfo.value.code == "ambiguous_match"


def test_identical_selector_sets_are_ambiguous():
    registry = Registry()
    selectors = ("unix:uid=1001", "k8s:sa=ledger")
    registry.add_entry(ledger_entry(entry_id="one", selectors=selectors))
    registry.add_entry(reporter_entry(entry_id="two", selectors=selectors))
    with pytest.raises(RegistrationError) as excinfo:
        match(list(selectors), registry)
    assert excinfo.value.code == "ambiguous_match"


def test_extra_attested_selectors_never_block_a_match():
    registry = Registry()
    registry.add_entry(ledger_entry())
    result = match(
        ["unix:uid=1001", "k8s:sa=ledger", "k8s:ns=payments", "unix:gid=2002"],
        registry,
    )
    assert result.entry.entry_id == "ledger"


def test_foreign_trust_domain_entries_are_not_candidates():
    _, registry, _ = build_service(ledger_entry())
    registry.add_entry(
        reporter_entry(
            entry_id="same-domain-twin",
            selectors=("unix:uid=1001", "k8s:sa=ledger"),
        )
    )
    registry.add_entry(
        RegistrationEntry.create(
            entry_id="foreign",
            selectors=("unix:uid=1001", "k8s:sa=ledger"),
            spiffe_id="spiffe://other.org/payments/ledger",
        )
    )
    # The foreign entry must be excluded by the trust-domain filter, so
    # only the two same-domain entries remain and the request is ambiguous
    # rather than resolving to the foreign identity.
    with pytest.raises(RegistrationError) as excinfo:
        match(
            ["unix:uid=1001", "k8s:sa=ledger"],
            registry,
            trust_domain="example.org",
        )
    assert excinfo.value.code == "ambiguous_match"
    assert "foreign" not in str(excinfo.value)


def test_foreign_entry_alone_is_filtered_to_no_match():
    registry = Registry()
    registry.add_entry(
        RegistrationEntry.create(
            entry_id="foreign",
            selectors=("unix:uid=1001", "k8s:sa=ledger"),
            spiffe_id="spiffe://other.org/payments/ledger",
        )
    )
    with pytest.raises(RegistrationError) as excinfo:
        match(
            ["unix:uid=1001", "k8s:sa=ledger"],
            registry,
            trust_domain="example.org",
        )
    assert excinfo.value.code == "no_match"


# -- registration.md 4: the workload does not choose its identity ---------


@pytest.mark.parametrize(
    "requested",
    [
        "spiffe://evil.org/payments/ledger",
        "spiffe://example.org/payments",
        "spiffe://example.org/payments/ledger/extra",
        "spiffe://example.org/payments/ledger%2Fextra",
        "spiffe://example.org/payments/LEDGER",
    ],
)
def test_requested_spiffe_id_outside_entry_is_rejected(requested):
    service, _, _ = build_service(ledger_entry())
    with pytest.raises(RegistrationError) as excinfo:
        issue(service, spiffe_id=requested)
    assert excinfo.value.code == "untrusted_identity"


def test_requested_spiffe_id_matching_entry_is_signed():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service, spiffe_id="spiffe://EXAMPLE.org/payments/ledger")
    assert issued.spiffe_id == "spiffe://example.org/payments/ledger"


def test_omitted_spiffe_id_uses_entry_identity():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service)
    assert issued.spiffe_id == "spiffe://example.org/payments/ledger"


# -- registration.md 5: closed DNS allow-list -----------------------------


def test_no_requested_dns_names_returns_full_allow_list():
    service, _, _ = build_service(ledger_entry())
    assert issue(service).dns_names == (
        "ledger.payments.svc",
        "ledger.payments.cluster.local",
    )


def test_unauthorised_dns_name_is_rejected():
    service, _, _ = build_service(ledger_entry())
    with pytest.raises(RegistrationError) as excinfo:
        issue(service, dns_names=("payments-db.internal",))
    assert excinfo.value.code == "dns_name_not_allowed"


def test_dns_allow_list_match_is_case_insensitive_without_trailing_dot():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service, dns_names=("LEDGER.PAYMENTS.SVC",))
    assert issued.dns_names == (
        "ledger.payments.svc",
        "ledger.payments.cluster.local",
    )
    with pytest.raises(RegistrationError) as excinfo:
        issue(service, dns_names=("ledger.payments.svc.",))
    assert excinfo.value.code == "dns_name_not_allowed"


def test_dns_names_are_deduplicated_case_insensitively():
    service, _, _ = build_service(
        ledger_entry(dns_names=("a.svc", "A.SVC", "b.svc"))
    )
    assert issue(service).dns_names == ("a.svc", "b.svc")


def test_empty_allow_list_rejects_any_dns_request():
    service, _, _ = build_service(ledger_entry(dns_names=()))
    assert issue(service).dns_names == ()
    with pytest.raises(RegistrationError) as excinfo:
        issue(service, dns_names=("anything.svc",))
    assert excinfo.value.code == "dns_name_not_allowed"


# -- svid-issuance.md 5.3: CSR requested extensions -----------------------


def test_csr_with_san_extension_is_rejected_whole():
    service, _, _ = build_service(ledger_entry())
    san = x509.SubjectAlternativeName([x509.DNSName("payments-db.internal")])
    with pytest.raises(CSRValidationError) as excinfo:
        issue(service, csr_der=make_csr(extensions=((san, False),)))
    assert excinfo.value.code == "csr_unrequested_extension"


def test_csr_with_unknown_extension_oid_is_rejected():
    service, _, _ = build_service(ledger_entry())
    unknown = x509.UnrecognizedExtension(x509.ObjectIdentifier("1.2.3.4.5"), b"nope")
    with pytest.raises(CSRValidationError) as excinfo:
        issue(service, csr_der=make_csr(extensions=((unknown, True),)))
    assert excinfo.value.code == "csr_unrequested_extension"


def test_ed25519_csr_key_is_rejected():
    service, _, _ = build_service(ledger_entry())
    key = ed25519.Ed25519PrivateKey.generate()
    csr = (
        x509.CertificateSigningRequestBuilder()
        .subject_name(x509.Name([]))
        .sign(key, None)
        .public_bytes(Encoding.DER)
    )
    with pytest.raises(CSRValidationError) as excinfo:
        issue(service, csr_der=csr)
    assert excinfo.value.code == "csr_unsupported_key"


def test_tampered_csr_signature_is_rejected():
    der = bytearray(make_csr())
    der[-1] ^= 0xFF
    with pytest.raises(CSRValidationError) as excinfo:
        validate_csr(parse_csr(bytes(der)))
    assert excinfo.value.code == "csr_bad_signature"


# -- svid-issuance.md 3 / 4: certificate layout ---------------------------


def test_san_carries_one_uri_and_only_authorised_dns_names():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service)
    cert = load_certificate(issued.certificate_der())
    san = cert.extensions.get_extension_for_class(x509.SubjectAlternativeName).value
    assert san.get_values_for_type(x509.UniformResourceIdentifier) == [
        "spiffe://example.org/payments/ledger"
    ]
    assert san.get_values_for_type(x509.DNSName) == [
        "ledger.payments.svc",
        "ledger.payments.cluster.local",
    ]
    assert {type(name) for name in san} <= {
        x509.DNSName,
        x509.UniformResourceIdentifier,
    }


def test_eku_contains_both_server_and_client_auth():
    service, _, _ = build_service(ledger_entry())
    cert = load_certificate(issue(service).certificate_der())
    eku = cert.extensions.get_extension_for_class(x509.ExtendedKeyUsage).value
    assert ExtendedKeyUsageOID.SERVER_AUTH in eku
    assert ExtendedKeyUsageOID.CLIENT_AUTH in eku


def test_key_usage_and_basic_constraints_are_fixed():
    service, _, _ = build_service(ledger_entry())
    cert = load_certificate(issue(service).certificate_der())
    usage = cert.extensions.get_extension_for_class(x509.KeyUsage)
    assert usage.critical is True
    assert usage.value.digital_signature is True
    for flag in (
        "content_commitment",
        "key_encipherment",
        "data_encipherment",
        "key_agreement",
        "key_cert_sign",
        "crl_sign",
    ):
        assert getattr(usage.value, flag) is False
    constraints = cert.extensions.get_extension_for_class(x509.BasicConstraints)
    assert constraints.critical is True
    assert constraints.value.ca is False


def test_certificate_carries_the_csr_public_key():
    service, _, _ = build_service(ledger_entry())
    key = ec.generate_private_key(ec.SECP256R1())
    issued = issue(service, csr_der=make_csr(key=key))
    cert = load_certificate(issued.certificate_der())
    assert cert.public_key().public_numbers() == key.public_key().public_numbers()


def test_chain_contains_the_signing_certificate():
    service, _, signer = build_service(ledger_entry())
    issued = issue(service)
    assert issued.chain == (signer.certificate,)


def test_reported_values_equal_certificate_values():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service)
    cert = load_certificate(issued.certificate_der())
    san = cert.extensions.get_extension_for_class(x509.SubjectAlternativeName).value
    assert san.get_values_for_type(x509.UniformResourceIdentifier) == [
        issued.spiffe_id
    ]
    assert tuple(san.get_values_for_type(x509.DNSName)) == issued.dns_names


# -- svid-issuance.md 2: lifetime -----------------------------------------


def test_entry_ttl_is_applied_to_result_and_certificate():
    service, _, _ = build_service(ledger_entry())
    issued = issue(service)
    assert issued.ttl == _dt.timedelta(seconds=600)
    cert = load_certificate(issued.certificate_der())
    assert cert.not_valid_after_utc - NOW == _dt.timedelta(seconds=600)
    assert cert.not_valid_before_utc == NOW - _dt.timedelta(minutes=1)
    assert cert.not_valid_after_utc - cert.not_valid_before_utc == _dt.timedelta(
        seconds=660
    )


def test_request_can_shorten_but_not_extend_ttl():
    service, _, _ = build_service(ledger_entry())
    assert issue(service, ttl_seconds=120).ttl == _dt.timedelta(seconds=120)
    assert issue(service, ttl_seconds=1200).ttl == _dt.timedelta(seconds=600)


def test_default_ttl_applies_without_entry_override():
    service, _, _ = build_service(ledger_entry(ttl_seconds=None))
    assert issue(service).ttl == DEFAULT_SVID_TTL


def test_ttl_below_one_minute_is_rejected():
    service, _, _ = build_service(ledger_entry(ttl_seconds=None))
    with pytest.raises(IssuanceError) as excinfo:
        issue(service, ttl_seconds=30)
    assert excinfo.value.code == "ttl_out_of_range"


def test_ttl_is_clamped_to_the_24_hour_ceiling():
    service, _, _ = build_service(ledger_entry(ttl_seconds=30 * 24 * 3600))
    assert issue(service).ttl == MAX_SVID_TTL


def test_signer_rejects_configured_ceiling_above_24_hours():
    ca_key, ca_cert = make_ca()
    with pytest.raises(IssuanceError) as excinfo:
        make_signer(
            ca_key,
            ca_cert,
            max_ttl=MAX_SVID_TTL + _dt.timedelta(seconds=1),
        )
    assert excinfo.value.code == "ttl_out_of_range"
