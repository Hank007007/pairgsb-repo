"""Round-trip tests for the scalar and container opcodes."""

import datetime
import decimal
import pickle

import pytest

from pkg.intake.loader import load_blob

PROTOCOLS = [0, 1, 2, 3, 4, 5]


@pytest.mark.parametrize("protocol", PROTOCOLS)
@pytest.mark.parametrize(
    "value",
    [
        None,
        True,
        False,
        0,
        1,
        -17,
        2 ** 80,
        -(2 ** 80),
        3.5,
        -0.125,
        "plain text",
        "unicode: é中文",
        b"raw-bytes",
        [1, 2, 3],
        (1, 2, 3),
        (),
        {1, 2, 3},
        frozenset([4, 5]),
        {"a": 1, "b": [1, 2], "c": None},
    ],
)
def test_scalar_round_trip(protocol, value, settings):
    blob = pickle.dumps(value, protocol=protocol)
    assert load_blob(blob, settings=settings) == value


@pytest.mark.parametrize("protocol", PROTOCOLS)
def test_nested_structure_round_trip(protocol, settings):
    value = {
        "users": [
            {"name": "ada", "age": 36, "tags": ["math", "logic"]},
            {"name": "alan", "age": 41, "tags": ["crypto"]},
        ],
        "count": 2,
        "ratio": 0.5,
        "blob": b"\x00\x01\x02",
    }
    blob = pickle.dumps(value, protocol=protocol)
    assert load_blob(blob, settings=settings) == value


@pytest.mark.parametrize("protocol", PROTOCOLS)
def test_decimal_round_trip(protocol, settings):
    value = decimal.Decimal("12.375")
    blob = pickle.dumps(value, protocol=protocol)
    result = load_blob(blob, settings=settings)
    assert result == value
    assert isinstance(result, decimal.Decimal)


@pytest.mark.parametrize("protocol", PROTOCOLS)
def test_date_round_trip(protocol, settings):
    value = datetime.date(2024, 2, 29)
    blob = pickle.dumps(value, protocol=protocol)
    result = load_blob(blob, settings=settings)
    assert result == value
    assert type(result) is datetime.date


@pytest.mark.parametrize("protocol", PROTOCOLS)
def test_model_round_trip(protocol, settings, models):
    user = models.User()
    user.name = "ada"
    user.age = 36
    blob = pickle.dumps(user, protocol=protocol)
    result = load_blob(blob, settings=settings)
    assert type(result) is models.User
    assert result.name == "ada"
    assert result.age == 36


@pytest.mark.parametrize("protocol", PROTOCOLS)
def test_model_in_container_round_trip(protocol, settings, models):
    order = models.Order()
    order.total = decimal.Decimal("9.99")
    blob = pickle.dumps({"orders": [order], "n": 1}, protocol=protocol)
    result = load_blob(blob, settings=settings)
    assert result["n"] == 1
    assert type(result["orders"][0]) is models.Order
    assert result["orders"][0].total == decimal.Decimal("9.99")


def test_shared_reference_is_restored(settings):
    shared = [1, 2]
    blob = pickle.dumps([shared, shared], protocol=4)
    result = load_blob(blob, settings=settings)
    assert result[0] is result[1]
