"""编译入口的现有回归测试。

覆盖的都是最基本的一条直线：单列等值、单列排序、常量分页，以及
LIKE 转义函数的独立单测。
"""

import pytest

from cw.api import compile_query
from cw.build.predicate import escape_like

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
    }
}


def test_single_column_equality():
    sql, params = compile_query(
        {
            "view": "sales.orders",
            "where": {"type": "cmp", "field": "tenant", "op": "=", "value": "acme"},
        },
        VIEWS,
    )
    assert '"tenant"' in sql
    assert " FROM " in sql
    assert params == ["acme"]


def test_order_by_plain_column():
    sql, _ = compile_query(
        {
            "view": "sales.orders",
            "select": ["id"],
            "order": [{"field": "id", "dir": "asc"}],
        },
        VIEWS,
    )
    assert 'ORDER BY "id"' in sql


def test_limit_ten():
    sql, params = compile_query(
        {"view": "sales.orders", "select": ["id"], "limit": 10},
        VIEWS,
    )
    assert sql.endswith("LIMIT 10")
    assert params == []


def test_escape_like():
    assert escape_like("100%") == "100\\%"
    assert escape_like("a_b") == "a\\_b"
    assert escape_like("a\\b") == "a\\\\b"
