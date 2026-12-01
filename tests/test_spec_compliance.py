"""三份规范（sql-safety / query-ir / dialects）的合规测试。

覆盖：OR 组括号、IN 参数化、LIKE 转义与 ESCAPE、空条件树、占位符与
参数同一性、排序键白名单、分页数值、标识符词法与引号、方言名、
timestamp 归一化、右值类型检查。部分用例用 sqlite3 实际执行生成的
SQL（MySQL 方言的 ``?`` 占位符与 sqlite3 兼容）。
"""

import sqlite3

import pytest

from cw.api import compile_query
from cw.build.ident import quote_ident, split_qualified
from cw.dialect import base as dialect_base
from cw.dialect import mysql as _mysql  # noqa: F401
from cw.dialect import postgres as _postgres  # noqa: F401
from cw.errors import CompileError

VIEWS = {
    "sales.orders": {
        "columns": {
            "id": "int",
            "tenant": "text",
            "status": "text",
            "amount": "number",
            "created_at": "timestamp",
        },
        "select": ["id", "tenant", "status", "amount", "created_at"],
        "order": ["id", "amount", "created_at"],
    },
    "orders": {
        "columns": {
            "id": "int",
            "tenant": "text",
            "status": "text",
            "amount": "number",
        },
        "select": ["id", "tenant", "status", "amount"],
        "order": ["id", "amount"],
    },
}

ROWS = [
    (1, "acme", "paid", 10.0),
    (2, "acme", "other", 20.0),
    (3, "evil", "paid", 30.0),
]


def run_sqlite(sql, params, rows=ROWS):
    conn = sqlite3.connect(":memory:")
    conn.execute(
        "CREATE TABLE orders (id INTEGER, tenant TEXT, status TEXT, amount REAL)"
    )
    conn.executemany("INSERT INTO orders VALUES (?, ?, ?, ?)", rows)
    try:
        return conn.execute(sql, params).fetchall()
    finally:
        conn.close()


# --- 布尔树 ---------------------------------------------------------------


def test_or_group_gets_parentheses():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "and",
                "children": [
                    {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
                    {
                        "type": "or",
                        "children": [
                            {"type": "cmp", "field": "status", "op": "=", "value": "a"},
                            {"type": "cmp", "field": "status", "op": "=", "value": "b"},
                        ],
                    },
                ],
            },
        },
        VIEWS,
    )
    assert '"tenant" = $1 AND ("status" = $2 OR "status" = $3)' in sql


def test_or_group_does_not_leak_other_tenants():
    query = {
        "view": "orders",
        "select": ["id"],
        "where": {
            "type": "and",
            "children": [
                {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
                {
                    "type": "or",
                    "children": [
                        {"type": "cmp", "field": "status", "op": "=", "value": "paid"},
                        {
                            "type": "cmp",
                            "field": "status",
                            "op": "=",
                            "value": "shipped",
                        },
                    ],
                },
            ],
        },
    }
    sql, params = compile_query(query, VIEWS, "mysql")
    assert run_sqlite(sql, params) == [(1,)]


def test_single_condition_has_no_extra_parens():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "where": {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
        },
        VIEWS,
    )
    assert 'WHERE "tenant" = $1' in sql
    assert "(" not in sql.split("WHERE", 1)[1]


def test_empty_where_renders_true():
    for where in (None, {"type": "and", "children": []}, {"type": "or", "children": []}):
        sql, params = compile_query(
            {"view": "orders", "select": ["id"], "where": where}, VIEWS, "mysql"
        )
        assert "WHERE TRUE" in sql
        assert not sql.rstrip().endswith("WHERE")
        assert run_sqlite(sql, params) == [(1,), (2,), (3,)]


# --- IN -------------------------------------------------------------------


def test_in_values_are_bound_params():
    sql, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "cmp",
                "field": "status",
                "op": "in",
                "value": ["paid", "shipped"],
            },
        },
        VIEWS,
    )
    assert '"status" IN ($1, $2)' in sql
    assert "paid" not in sql
    assert params == ["paid", "shipped"]


def test_in_value_with_quote_stays_out_of_sql():
    sneaky = "pa'id"
    sql, params = compile_query(
        {
            "view": "orders",
            "select": ["id"],
            "where": {
                "type": "cmp",
                "field": "status",
                "op": "in",
                "value": [sneaky],
            },
        },
        VIEWS,
        "mysql",
    )
    assert sneaky not in sql
    assert params == [sneaky]
    rows = [(1, "acme", "pa'id", 10.0), (2, "acme", "paid", 20.0)]
    assert run_sqlite(sql, params, rows) == [(1,)]


def test_in_empty_list_fails():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "where": {
                    "type": "cmp",
                    "field": "status",
                    "op": "in",
                    "value": [],
                },
            },
            VIEWS,
        )


# --- LIKE -----------------------------------------------------------------


def test_like_escapes_wildcards_and_emits_escape_clause():
    sql, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "cmp",
                "field": "tenant",
                "op": "like",
                "value": "100%",
            },
        },
        VIEWS,
    )
    assert params == ["%100\\%%"]
    assert "LIKE $1 ESCAPE '\\'" in sql


def test_like_mysql_escape_clause():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "where": {"type": "cmp", "field": "tenant", "op": "like", "value": "a"},
        },
        VIEWS,
        "mysql",
    )
    assert "ESCAPE '\\\\'" in sql


def test_like_percent_does_not_act_as_wildcard():
    query = {
        "view": "orders",
        "select": ["id"],
        "where": {"type": "cmp", "field": "status", "op": "like", "value": "100%"},
    }
    sql, params = compile_query(query, VIEWS, "mysql")
    # sqlite 的字符串字面量不处理反斜杠转义，把 MySQL 形态换成单反斜杠再执行。
    sql = sql.replace("ESCAPE '\\\\'", "ESCAPE '\\'")
    rows = [(1, "acme", "100%", 10.0), (2, "acme", "100x", 20.0)]
    assert run_sqlite(sql, params, rows) == [(1,)]


# --- 参数与占位符 ----------------------------------------------------------


def test_postgres_placeholders_are_numbered():
    sql, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "and",
                "children": [
                    {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
                    {"type": "cmp", "field": "status", "op": "=", "value": "paid"},
                ],
            },
        },
        VIEWS,
    )
    assert '"tenant" = $1 AND "status" = $2' in sql
    assert params == ["acme", "paid"]


def test_same_value_reuse_depends_on_dialect():
    query = {
        "view": "sales.orders",
        "where": {
            "type": "and",
            "children": [
                {"type": "cmp", "field": "tenant", "op": "=", "value": "x"},
                {"type": "cmp", "field": "status", "op": "=", "value": "x"},
            ],
        },
    }
    sql, params = compile_query(query, VIEWS, "postgres")
    assert sql.count("$1") == 2
    assert params == ["x"]

    sql, params = compile_query(query, VIEWS, "mysql")
    assert sql.count("?") == 2
    assert params == ["x", "x"]


def test_int_and_string_are_not_the_same_value():
    sql, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "and",
                "children": [
                    {"type": "cmp", "field": "amount", "op": ">=", "value": 1},
                    {"type": "cmp", "field": "tenant", "op": "=", "value": "1"},
                ],
            },
        },
        VIEWS,
    )
    assert '"amount" >= $1 AND "tenant" = $2' in sql
    assert params == [1, "1"]


# --- ORDER BY -------------------------------------------------------------


def test_order_direction_injection_fails():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "select": ["id"],
                "order": [{"field": "id", "dir": "ASC; DROP TABLE x"}],
            },
            VIEWS,
        )


def test_order_field_must_be_allowed():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "select": ["id"],
                "order": [{"field": "tenant", "dir": "asc"}],
            },
            VIEWS,
        )


def test_order_field_may_come_from_view_order_list():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "select": ["id"],
            "order": [{"field": "created_at", "dir": "desc", "nulls": "first"}],
        },
        VIEWS,
    )
    assert 'ORDER BY "created_at" DESC NULLS FIRST' in sql


def test_order_nulls_must_be_first_or_last():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "select": ["id"],
                "order": [{"field": "id", "dir": "asc", "nulls": "whenever"}],
            },
            VIEWS,
        )


# --- LIMIT / OFFSET -------------------------------------------------------


@pytest.mark.parametrize("bad", ["10", -1, True, 1.5])
def test_limit_accepts_only_non_negative_int(bad):
    with pytest.raises(CompileError):
        compile_query({"view": "sales.orders", "select": ["id"], "limit": bad}, VIEWS)


def test_offset_without_limit_fails():
    with pytest.raises(CompileError):
        compile_query({"view": "sales.orders", "select": ["id"], "offset": 5}, VIEWS)


def test_limit_offset_rendering():
    sql, _ = compile_query(
        {"view": "sales.orders", "select": ["id"], "limit": 10, "offset": 40}, VIEWS
    )
    assert sql.endswith("LIMIT 10 OFFSET 40")


# --- 标识符 ----------------------------------------------------------------


@pytest.mark.parametrize("bad", ["a-b", "a b", "a;b", "", "a..b", "a.b.c.d"])
def test_split_qualified_rejects_illegal_names(bad):
    with pytest.raises(CompileError):
        split_qualified(bad, dialect_base.get("postgres"))


def test_quote_ident_doubles_dialect_quote():
    postgres = dialect_base.get("postgres")
    mysql = dialect_base.get("mysql")
    assert quote_ident('we"ird', postgres) == '"we""ird"'
    assert quote_ident("we`ird", mysql) == "`we``ird`"


def test_quote_ident_rejects_foreign_quote_char():
    with pytest.raises(CompileError):
        quote_ident("we`ird", dialect_base.get("postgres"))
    with pytest.raises(CompileError):
        quote_ident('we"ird', dialect_base.get("mysql"))


def test_mysql_output_uses_backticks():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "select": ["id"],
            "where": {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
        },
        VIEWS,
        "mysql",
    )
    assert "`tenant` = ?" in sql
    assert '"' not in sql


# --- 方言名 ----------------------------------------------------------------


def test_dialect_name_is_case_insensitive():
    sql, _ = compile_query({"view": "sales.orders", "select": ["id"]}, VIEWS, "MySQL")
    assert "`id`" in sql


def test_unknown_dialect_fails():
    with pytest.raises(CompileError):
        compile_query({"view": "sales.orders", "select": ["id"]}, VIEWS, "sqlite")


# --- 右值类型与 timestamp ---------------------------------------------------


def test_timestamp_value_normalized_to_utc():
    _, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "cmp",
                "field": "created_at",
                "op": ">=",
                "value": "2024-05-01T12:00:00+08:00",
            },
        },
        VIEWS,
    )
    assert params == ["2024-05-01T04:00:00+00:00"]


def test_timestamp_without_timezone_is_utc():
    _, params = compile_query(
        {
            "view": "sales.orders",
            "where": {
                "type": "cmp",
                "field": "created_at",
                "op": ">=",
                "value": "2024-05-01T12:00:00",
            },
        },
        VIEWS,
    )
    assert params == ["2024-05-01T12:00:00+00:00"]


def test_int_column_rejects_string_value():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "where": {"type": "cmp", "field": "id", "op": "=", "value": "abc"},
            },
            VIEWS,
        )


def test_int_column_rejects_bool_value():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "where": {"type": "cmp", "field": "id", "op": "=", "value": True},
            },
            VIEWS,
        )


def test_unknown_column_fails():
    with pytest.raises(CompileError):
        compile_query(
            {
                "view": "sales.orders",
                "where": {"type": "cmp", "field": "secret", "op": "=", "value": 1},
            },
            VIEWS,
        )
