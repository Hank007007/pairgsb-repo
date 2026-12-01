"""条件树的渲染。

比较节点负责取列名、取右值并按操作符产出片段；布尔节点负责组合。
右值的参数化统一交给 :class:`cw.build.params.ParamList`。
"""

from ..errors import CompileError
from .ident import quote_ident

_COMPARISONS = {
    "=": "=",
    "!=": "<>",
    "<": "<",
    "<=": "<=",
    ">": ">",
    ">=": ">=",
}

_LIKE_ESCAPE_CHARS = ("\\", "%", "_")


def escape_like(value):
    """把 LIKE 模式里的通配字符转义。"""
    if not isinstance(value, str):
        raise CompileError("LIKE pattern must be a string")
    out = []
    for ch in value:
        if ch in _LIKE_ESCAPE_CHARS:
            out.append("\\")
        out.append(ch)
    return "".join(out)


def _cmp(node, ctx):
    field = node.get("field")
    op = node.get("op")
    if not isinstance(field, str) or not field:
        raise CompileError("comparison node needs a field")
    if field not in ctx.view["columns"]:
        raise CompileError(f"unknown column: {field!r}")
    column = quote_ident(field, ctx.dialect)

    if op in _COMPARISONS:
        if "value" not in node:
            raise CompileError(f"comparison {op!r} needs a value")
        marker = ctx.params.add(node["value"])
        return f"{column} {_COMPARISONS[op]} {marker}"

    if op == "in":
        values = node.get("value")
        if not isinstance(values, list) or not values:
            raise CompileError("IN needs a non-empty list of values")
        markers = ", ".join(ctx.params.add(item) for item in values)
        return f"{column} IN ({markers})"

    if op == "like":
        value = node.get("value")
        pattern = "%" + escape_like(value) + "%"
        marker = ctx.params.add(pattern)
        escape = ctx.dialect.like_escape_clause()
        return f"{column} LIKE {marker} {escape}"

    raise CompileError(f"unknown operator: {op!r}")


def build_predicate(node, ctx):
    """把一个条件节点渲染成 SQL 布尔表达式。"""
    if node is None:
        return "TRUE"

    if not isinstance(node, dict):
        raise CompileError("condition node must be an object")

    kind = node.get("type")
    if kind in ("and", "or"):
        children = node.get("children") or []
        rendered = [build_predicate(child, ctx) for child in children]
        if not rendered:
            return "TRUE"
        if len(rendered) == 1:
            return rendered[0]
        if kind == "and":
            return " AND ".join(rendered)
        return "(" + " OR ".join(rendered) + ")"

    return _cmp(node, ctx)
