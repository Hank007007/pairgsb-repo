"""标识符的拆分与引用。

视图名、列名与排序键都从这里经过。所有段在校验之后加引号，点分名字整体
作为一个 SQL 片段返回。
"""

import re

from ..errors import CompileError

_QUOTE = '"'
_SEGMENT = re.compile(r"[A-Za-z_][A-Za-z0-9_$]*")
_MAX_PARTS = 3


def quote_ident(part, dialect=None):
    """把单个标识符段写成带引号的 SQL 片段。"""
    if not isinstance(part, str):
        raise CompileError("identifier must be a string")
    quote = dialect.quote_char if dialect is not None else _QUOTE
    # 本方言的引号字符允许出现在段内（输出时双写），先剥掉再做词法校验。
    if _SEGMENT.fullmatch(part.replace(quote, "")) is None:
        raise CompileError(f"illegal identifier: {part!r}")
    if dialect is not None:
        return dialect.quote(part)
    return quote + part.replace(quote, quote * 2) + quote


def split_qualified(name, dialect=None):
    """把点分标识符拆段、逐段引用后重新拼接。"""
    if not isinstance(name, str):
        raise CompileError("identifier must be a string")
    parts = name.split(".")
    if not 1 <= len(parts) <= _MAX_PARTS:
        raise CompileError(f"illegal identifier: {name!r}")
    return ".".join(quote_ident(part, dialect) for part in parts)
