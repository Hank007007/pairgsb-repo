"""Key namespacing with ordinary tenant and key names."""

from caskwire.keyspace import Qualify, escape_glob, validate_tenant


def test_qualify_joins_with_colon():
    assert Qualify("acme", "session") == "acme:session"


def test_qualify_keeps_nested_key():
    assert Qualify("acme", "user/profile") == "acme:user/profile"


def test_valid_tenant_names():
    assert validate_tenant("acme")
    assert validate_tenant("team_01")
    assert validate_tenant("a")


def test_escape_glob_leaves_plain_text():
    assert escape_glob("session") == "session"


def test_escape_glob_prefixes_specials():
    assert escape_glob("a*b") == "a\\*b"
    assert escape_glob("a?b") == "a\\?b"
    assert escape_glob("a[b]") == "a\\[b\\]"
    assert escape_glob("a\\b") == "a\\\\b"
