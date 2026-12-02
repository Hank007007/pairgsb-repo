import pytest

from sparqseal import policy
from sparqseal.errors import CompileError


def test_validate_iri_accepts_absolute_https_iri():
    value = "https://data.example.org/ns#hostname"
    assert policy.validate_iri(value) == value


def test_validate_iri_accepts_plain_http_iri():
    value = "http://example.org/asset/1"
    assert policy.validate_iri(value) == value


def test_validate_iri_rejects_relative_path():
    with pytest.raises(CompileError):
        policy.validate_iri("/asset/1")


def test_validate_iri_rejects_non_http_scheme():
    with pytest.raises(CompileError):
        policy.validate_iri("ftp://example.org/asset")


def test_resolve_comparator_maps_symbols():
    assert policy.resolve_comparator("=") == "="
    assert policy.resolve_comparator(">=") == ">="


def test_resolve_comparator_maps_starts_with():
    assert policy.resolve_comparator("STARTS_WITH") == "STRSTARTS"


def test_allowed_datatype_accepts_full_iri():
    assert policy.is_allowed_datatype("http://www.w3.org/2001/XMLSchema#date")


def test_allowed_datatype_accepts_prefixed_name():
    assert policy.is_allowed_datatype("xsd:integer")


def test_allowed_datatype_rejects_unknown():
    assert not policy.is_allowed_datatype("xsd:secret")
