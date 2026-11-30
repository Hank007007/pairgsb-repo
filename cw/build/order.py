"""ORDER BY 的构建与校验。

排序键必须落在视图允许的集合里；方向与空值序只在固定取值中选择。
"""

from ..errors import CompileError
from .ident import quote_ident

_DIRECTIONS = ("ASC", "DESC")
_NULLS = ("FIRST", "LAST")


def validate_order(order, allowed):
    """检查排序键列表，返回规范化后的 ``(field, dir, nulls)`` 元组列表。"""
    if order is None:
        return []
    if not isinstance(order, list):
        raise CompileError("order must be a list")

    allowed_set = set(allowed)
    normalized = []
    for item in order:
        if not isinstance(item, dict):
            raise CompileError("order item must be an object")
        field = item.get("field")
        if not isinstance(field, str) or field not in allowed_set:
            raise CompileError(f"order field not allowed: {field!r}")

        direction = item.get("dir", "ASC")
        if not isinstance(direction, str) or direction.upper() not in _DIRECTIONS:
            raise CompileError(f"illegal order direction: {direction!r}")

        nulls = item.get("nulls")
        if nulls is not None:
            if not isinstance(nulls, str) or nulls.upper() not in _NULLS:
                raise CompileError(f"illegal nulls order: {nulls!r}")
            nulls = nulls.upper()

        normalized.append((field, direction.upper(), nulls))
    return normalized


def build_order(order, ctx):
    """把排序键列表渲染成 ``ORDER BY`` 的键列表。"""
    keys = []
    for item in order:
        if not isinstance(item, dict):
            raise CompileError("order item must be an object")
        field = item.get("field")
        if not isinstance(field, str) or not field:
            raise CompileError("order item needs a field")
        column = quote_ident(field, ctx.dialect)

        direction = item.get("dir", "ASC")
        piece = f"{column} {direction}"

        nulls = item.get("nulls")
        if nulls:
            piece += f" NULLS {nulls}"
        keys.append(piece)
    return keys
