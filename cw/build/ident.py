"""标识符的拆分与引用。

视图名、列名与排序键都从这里经过。所有段在校验之后加引号，点分名字整体
作为一个 SQL 片段返回。
"""

from ..errors import CompileError

_QUOTE = '"'


def quote_ident(part, dialect=None):
    """把单个标识符段写成带引号的 SQL 片段。"""
    if not isinstance(part, str):
        raise CompileError("identifier must be a string")
    if " " in part or ";" in part:
        raise CompileError(f"illegal identifier: {part!r}")
    if dialect is not None:
        return dialect.quote(part)
    return _QUOTE + part + _QUOTE


def split_qualified(name, dialect=None):
    """把点分标识符拆段、逐段引用后重新拼接。"""
    if not isinstance(name, str):
        raise CompileError("identifier must be a string")
    parts = name.split(".")
    return ".".join(quote_ident(part, dialect) for part in parts)
