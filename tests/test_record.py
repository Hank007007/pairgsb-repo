import pytest

from typethaw import LimitExceeded, PayloadError, Record
from typethaw.budget import Budget
from typethaw.record import parse_record
from tests.helpers import (
    encode_varint,
    field_bytes,
    field_compressed,
    field_fixed64,
    field_record,
    field_varint,
)


def test_parse_flat_record():
    payload = field_varint(1, 42) + field_bytes(2, b"hello")
    record = parse_record(payload, Budget())
    assert record.get(1) == 42
    assert record.get(2) == b"hello"
    assert len(record) == 2


def test_parse_fixed_width_field():
    payload = field_fixed64(7, 2**40 + 3)
    record = parse_record(payload, Budget())
    assert record.get(7) == 2**40 + 3


def test_parse_nested_record():
    child = field_varint(10, 1) + field_bytes(11, b"inner")
    payload = field_varint(1, 5) + field_record(2, child)
    record = parse_record(payload, Budget())
    assert record.get(1) == 5
    nested = record.get(2)
    assert isinstance(nested, Record)
    assert nested.get(10) == 1
    assert nested.get(11) == b"inner"


def test_parse_two_sibling_nested_records():
    payload = field_record(1, field_varint(1, 1)) + field_record(
        2, field_varint(2, 2)
    )
    record = parse_record(payload, Budget())
    assert record.get(1).get(1) == 1
    assert record.get(2).get(2) == 2


def test_parse_compressed_block():
    child = field_varint(1, 7) + field_bytes(2, b"compressed")
    payload = field_compressed(3, child)
    record = parse_record(payload, Budget(), check_ratio=True)
    inner = record.get(3)
    assert inner.get(1) == 7
    assert inner.get(2) == b"compressed"


def test_parse_record_empty_payload():
    record = parse_record(b"", Budget())
    assert len(record) == 0


def test_element_limit_is_exceeded_by_wide_record():
    payload = b"".join(field_varint(i, i) for i in range(1, 101))
    with pytest.raises(LimitExceeded):
        parse_record(payload, Budget(max_elements=10))


def test_unknown_field_kind_is_rejected():
    payload = field_varint(1, 1)[:1] + b"\x09" + b"\x00"
    with pytest.raises(PayloadError):
        parse_record(payload, Budget())


def test_byte_string_running_past_end_is_rejected():
    payload = encode_varint(1) + encode_varint(1) + encode_varint(10) + b"abc"
    with pytest.raises(PayloadError):
        parse_record(payload, Budget())
