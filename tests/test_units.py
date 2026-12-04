"""Unit tests for the supporting pieces."""

from rowgate import Policy, Session, parser
from rowgate.cache import RewriteCache
from rowgate.rewrite import inject, render
from rowgate.session import qualify_role


def test_policy_exposes_version_and_rules(policy_path):
    policy = Policy.load(policy_path)

    assert policy.version == 1
    assert policy.table_policy("orders").tenant_column == "tenant_id"
    assert policy.table_policy("audit_log").restricted is True


def test_session_stores_namespaced_role():
    session = Session(tenant="acme", role="admin")

    assert session.role == "role:admin"
    assert qualify_role("role:admin") == "role:admin"
    assert session.role_name() == "admin"


def test_can_bypass_rejects_unlisted_role():
    session = Session(tenant="acme", role="viewer")

    assert session.can_bypass(("admin", "support")) is False


def test_cache_stores_and_returns_results(policy_path):
    policy = Policy.load(policy_path)
    cache = RewriteCache()
    result = inject(parser.parse("SELECT id FROM orders"), Session("acme", "viewer"), policy)

    key = cache.key("SELECT id FROM orders", Session("acme", "viewer"), policy)
    cache.put(key, result)

    assert cache.get(key) is result
    assert len(cache) == 1


def test_parser_produces_table_ref():
    statement = parser.parse("SELECT id FROM orders WHERE id = 1")

    assert isinstance(statement, parser.Select)
    assert statement.from_.name == "orders"
    assert len(statement.columns) == 1


def test_render_round_trips_simple_select():
    statement = parser.parse("SELECT id FROM orders WHERE id = 1")

    assert render(statement) == "SELECT id FROM orders WHERE id = 1"
