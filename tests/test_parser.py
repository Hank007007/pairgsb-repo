import pytest

from jsonsieve import JsonNumber, ParseError, parse_json
from jsonsieve.parser import ParsedObject


def test_flat_object_preserves_member_order():
    pairs = parse_json(b'{"zeta": 1, "alpha": 2, "mid": 3}')
    assert [key for key, _ in pairs] == ["zeta", "alpha", "mid"]
    assert [value.text for _, value in pairs] == ["1", "2", "3"]


def test_nested_object_is_returned_as_parsed_object():
    pairs = parse_json(b'{"user": {"name": "ada", "active": true}}')
    assert len(pairs) == 1
    key, value = pairs[0]
    assert key == "user"
    assert isinstance(value, ParsedObject)
    assert value.keys() == ["name", "active"]
    assert value.get("active") is True


def test_array_elements_keep_order_and_types():
    pairs = parse_json(b'{"tags": ["b", "a", null, 7]}')
    (_, values), = pairs
    assert values[:2] == ["b", "a"]
    assert values[2] is None
    assert isinstance(values[3], JsonNumber)
    assert values[3].text == "7"


@pytest.mark.parametrize(
    "raw, expected",
    [
        (b'{"a": "line\\nbreak"}', "line\nbreak"),
        (b'{"a": "quote\\"inside"}', 'quote"inside'),
        (b'{"a": "\\u00e9t\\u00e9"}', "été"),
        (b'{"a": "\\ud83d\\ude00"}', "\U0001f600"),
    ],
)
def test_string_escapes_are_resolved(raw, expected):
    (_, value), = parse_json(raw)
    assert value == expected


def test_numbers_are_kept_as_literals():
    pairs = parse_json(b'{"i": -12, "f": 1.5, "e": 2e3}')
    values = {key: value for key, value in pairs}
    assert values["i"] == JsonNumber("-12", False)
    assert values["f"] == JsonNumber("1.5", True)
    assert values["e"] == JsonNumber("2e3", True)


@pytest.mark.parametrize(
    "raw",
    [
        b"{} trailing",
        b'{"a": }',
        b'{"a" 1}',
        b'{"a": 01}',
        b'{"a": "unterminated}',
    ],
)
def test_malformed_documents_raise_parse_error(raw):
    with pytest.raises(ParseError):
        parse_json(raw)


def test_non_utf8_payload_is_rejected():
    with pytest.raises(ParseError):
        parse_json(b'{"a": "\xff"}')
