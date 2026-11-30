from __future__ import annotations

import datetime

from gatecert.ca import issue_certificate
from gatecert.cert import parse_certificate

VALID_AFTER = 1_700_000_000
VALID_BEFORE = 1_700_003_600


def test_issue_and_parse_round_trip(ca):
    blob = issue_certificate(
        ca,
        "alice@example",
        ["alice"],
        VALID_AFTER,
        VALID_BEFORE,
    )

    certificate = parse_certificate(blob)

    assert certificate.key_id == "alice@example"
    assert certificate.principals == ["alice"]
    assert isinstance(certificate.serial, int)


def test_issued_certificate_has_no_critical_options(ca):
    blob = issue_certificate(
        ca,
        "bob@example",
        ["bob"],
        VALID_AFTER,
        VALID_BEFORE,
    )

    certificate = parse_certificate(blob)

    assert certificate.critical_options == {}


def test_validity_window_is_preserved_as_instants(ca):
    blob = issue_certificate(ca, "carol@example", ["carol"], VALID_AFTER, VALID_BEFORE)
    certificate = parse_certificate(blob)

    after = certificate.valid_after
    before = certificate.valid_before
    assert isinstance(after, datetime.datetime)
    assert isinstance(before, datetime.datetime)
    assert before > after
    assert (before - after) == datetime.timedelta(seconds=VALID_BEFORE - VALID_AFTER)


def test_parse_rejects_non_certificate_blob():
    import pytest

    from gatecert.wire import WireError

    with pytest.raises(WireError):
        parse_certificate(b"not a certificate")
