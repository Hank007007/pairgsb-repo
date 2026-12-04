"""Single-table queries against the gate."""

from rowgate import Gate, Policy, Session


def test_select_returns_only_own_tenant(connection, policy_path):
    gate = Gate(connection, Policy.load(policy_path))
    session = Session(tenant="acme", role="viewer")

    rows = gate.query("SELECT id, total FROM orders ORDER BY id", session)

    assert [row[0] for row in rows] == [1, 2]
    assert all(row[1] in (10.0, 20.0) for row in rows)


def test_select_honours_where_clause(connection, policy_path):
    gate = Gate(connection, Policy.load(policy_path))
    session = Session(tenant="globex", role="viewer")

    rows = gate.query(
        "SELECT id, total FROM orders WHERE total > 25 ORDER BY id", session
    )

    assert rows == [(3, 30.0)]


def test_tenant_column_is_text(connection, policy_path):
    gate = Gate(connection, Policy.load(policy_path))
    session = Session(tenant="globex", role="viewer")

    rows = gate.query("SELECT name FROM users WHERE id = 2", session)

    assert rows == [("Bob",)]


def test_update_only_touches_own_tenant(connection, policy_path):
    gate = Gate(connection, Policy.load(policy_path))
    session = Session(tenant="acme", role="viewer")

    affected = gate.query("UPDATE orders SET total = 0 WHERE id = 3", session)

    assert affected == 0
    remaining = connection.execute(
        "SELECT total FROM orders WHERE id = 3"
    ).fetchone()[0]
    assert remaining == 30.0


def test_audit_records_original_tenant(connection, policy_path):
    gate = Gate(connection, Policy.load(policy_path))
    session = Session(tenant="acme", role="viewer")

    gate.query("SELECT id FROM orders ORDER BY id", session)

    assert len(gate.audit_log) == 1
    assert gate.audit_log[0]["tenant"] == "acme"
    assert gate.audit_log[0]["policy_version"] == 1
