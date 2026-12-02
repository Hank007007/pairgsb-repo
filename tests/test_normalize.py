import pytest

from jsonsieve import Normalizer, coerce_number, parse_json
from jsonsieve.normalize import canonical_key


def test_normalizer_keeps_member_order():
    document = Normalizer().normalize(parse_json(b'{"b": 1, "a": 2}'))
    assert list(document) == ["b", "a"]


def test_normalizer_coerces_nested_values():
    document = Normalizer().normalize(
        parse_json(b'{"user": {"age": 41, "score": 9.5, "tags": ["x", 2]}}')
    )
    assert document == {"user": {"age": 41, "score": 9.5, "tags": ["x", 2]}}
    assert isinstance(document["user"]["age"], int)
    assert isinstance(document["user"]["score"], float)


def test_normalizer_applies_nfkc_to_keys_only():
    document = Normalizer().normalize(parse_json('{"ａｂ": "ａｂ"}'.encode()))
    assert document == {"ab": "ａｂ"}


def test_canonical_key_is_nfkc():
    assert canonical_key("ａ") == "a"
    assert canonical_key("é") == "é"


@pytest.mark.parametrize(
    "literal, expected, kind",
    [
        ("42", 42, int),
        ("-7", -7, int),
        ("2.5", 2.5, float),
        ("1e3", 1000.0, float),
        ("3.0", 3.0, float),
    ],
)
def test_coerce_number_basic(literal, expected, kind):
    value = coerce_number(parse_json(f'{{"n": {literal}}}'.encode())[0][1])
    assert value == expected
    assert type(value) is kind
