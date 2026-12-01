"""编译入口。

把一份前端查询 IR 与租户配置的视图定义合起来，产出目标库的 SQL 文本与
绑定参数。整个流程是：解析视图 → 标识符 → 条件 → 排序 → 分页 → 由方言
渲染参数。
"""

from datetime import datetime, timezone

from .build.ident import quote_ident, split_qualified
from .build.order import build_order
from .build.params import ParamList
from .build.predicate import build_predicate
from .dialect import base as dialect_base
from .dialect import mysql as _mysql  # noqa: F401  (导入即登记方言)
from .dialect import postgres as _postgres  # noqa: F401
from .errors import CompileError


class _Context:
    """一次编译过程中在构建阶段之间传递的状态。"""

    def __init__(self, dialect, view):
        self.dialect = dialect
        self.view = view
        self.params = ParamList(dialect)
        self.select = []


def _timestamp_value(context, value):
    """时间右值整理成参数文本。"""
    if isinstance(value, datetime):
        moment = value
    elif isinstance(value, str):
        try:
            moment = datetime.fromisoformat(value)
        except ValueError as exc:
            raise CompileError(f"invalid timestamp value: {value!r}") from exc
    else:
        raise CompileError(f"invalid timestamp value: {value!r}")
    if moment.tzinfo is None:
        moment = moment.replace(tzinfo=timezone.utc)
    return moment.astimezone(timezone.utc).isoformat()


_VALUE_CHECKS = {
    "int": lambda value: isinstance(value, int) and not isinstance(value, bool),
    "number": lambda value: isinstance(value, (int, float))
    and not isinstance(value, bool),
    "text": lambda value: isinstance(value, str),
}


def _normalize_value(context, declared, field, value):
    """按列的声明类型整理单个右值；类型不符属于编译失败。"""
    if value is None:
        return None
    if declared == "timestamp":
        return _timestamp_value(context, value)
    check = _VALUE_CHECKS.get(declared)
    if check is not None and not check(value):
        raise CompileError(
            f"value for {field!r} does not match declared type {declared!r}"
        )
    return value


def _normalize_condition(context, node, view):
    """按列声明类型整理条件树里的右值。"""
    if not isinstance(node, dict):
        return node
    kind = node.get("type")
    if kind in ("and", "or"):
        clone = dict(node)
        children = node.get("children") or []
        clone["children"] = [
            _normalize_condition(context, child, view) for child in children
        ]
        return clone

    clone = dict(node)
    field = node.get("field")
    if not isinstance(field, str):
        return clone
    declared = view["columns"].get(field)
    if declared is None:
        return clone
    if "value" not in node:
        return clone

    value = node["value"]
    if isinstance(value, list):
        clone["value"] = [
            _normalize_value(context, declared, field, item) for item in value
        ]
    else:
        clone["value"] = _normalize_value(context, declared, field, value)
    return clone


def _resolve_view(query, views):
    name = query.get("view")
    if not isinstance(name, str) or not name:
        raise CompileError("query needs a view name")
    spec = views.get(name)
    if spec is None:
        raise CompileError(f"unknown view: {name!r}")
    if not isinstance(spec.get("columns"), dict) or not spec["columns"]:
        raise CompileError(f"view {name!r} has no column map")
    select = spec.get("select") or list(spec["columns"])
    order = spec.get("order") or list(select)
    return {"name": name, "columns": spec["columns"], "select": select, "order": order}


def compile_query(query, views, dialect="postgres"):
    """把查询 IR 编译成 ``(sql, params)``。

    ``views`` 是 ``{视图名: 视图定义}`` 的映射，``dialect`` 是方言名。
    """
    if not isinstance(query, dict):
        raise CompileError("query must be an object")

    target = dialect_base.get(dialect)
    view = _resolve_view(query, views)
    context = _Context(target, view)

    source = split_qualified(view["name"], target)

    select = query.get("select") or view["select"]
    if not isinstance(select, list):
        raise CompileError("select must be a list")
    context.select = select
    select_sql = ", ".join(quote_ident(alias, target) for alias in select)

    where = query.get("where")
    condition = None
    if where is not None:
        condition = _normalize_condition(context, where, view)
    predicate = build_predicate(condition, context)

    order = query.get("order")
    order_keys = build_order(order, context) if order else []

    sql = f"SELECT {select_sql} FROM {source} WHERE {predicate}"
    if order_keys:
        sql += " ORDER BY " + ", ".join(order_keys)

    limit = query.get("limit")
    offset = query.get("offset")
    for label, number in (("limit", limit), ("offset", offset)):
        if number is not None and (
            isinstance(number, bool) or not isinstance(number, int) or number < 0
        ):
            raise CompileError(f"{label} must be a non-negative integer")
    if limit is None and offset is not None:
        raise CompileError("offset requires limit")
    if limit is not None:
        sql += " " + target.render_limit(limit, offset)

    return sql, context.params.values
