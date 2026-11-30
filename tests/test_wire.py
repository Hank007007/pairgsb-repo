from __future__ import annotations

from gatecert import wire
from gatecert.ca import issue_certificate
from gatecert.cert import parse_certificate

VALID_AFTER = 1_700_000_000
VALID_BEFORE = 1_700_003_600


def test_certificate_blob_is_wire_shaped(ca):
    blob = issue_certificate(ca, "k", ["alice"], VALID_AFTER, VALID_BEFORE, serial=11)
    reader = wire.Reader(blob)

    assert reader.read_text() == wire.CERT_KEY_TYPE
    reader.read_bytes()  # nonce
    reader.read_bytes()  # certified key
    assert reader.read_u64() == 11
    assert reader.read_u32() == wire.USER_CERT
    assert reader.read_text() == "k"
    assert reader.read_string_list() == ["alice"]


def test_option_list_layout(ca):
    blob = issue_certificate(
        ca,
        "k",
        ["alice"],
        VALID_AFTER,
        VALID_BEFORE,
        serial=12,
        critical_options={"force-command": "uptime"},
    )
    reader = wire.Reader(blob)
    for _ in range(3):
        reader.read_bytes()
    reader.read_u64()
    reader.read_u32()
    reader.read_text()
    reader.read_string_list()
    reader.read_u64()
    reader.read_u64()

    pairs = reader.read_options()

    assert len(pairs) == 1
    assert pairs[0][0] == "force-command"
    assert pairs[0][1] == b"uptime"
