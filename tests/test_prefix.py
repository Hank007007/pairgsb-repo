import pytest

from sparqseal.prefix import qualify
from sparqseal.errors import CompileError


def test_qualify_known_prefix():
    assert qualify("ex:host") == "<http://example.org/host>"


def test_qualify_xsd_prefix():
    assert qualify("xsd:string") == "<http://www.w3.org/2001/XMLSchema#string>"


def test_qualify_unknown_prefix_is_rejected():
    with pytest.raises(CompileError):
        qualify("nope:host")
