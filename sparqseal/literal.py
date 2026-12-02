"""字面量编码。

把调用方给出的字符串值编码成可嵌入 SPARQL 查询的双引号字面量。
"""

_ESCAPES = {
    "\\": "\\\\",
    '"': '\\"',
    "\n": "\\n",
    "\r": "\\r",
    "\t": "\\t",
}


def escape_literal(value: str) -> str:
    """返回可放进双引号字面量内部的文本。"""
    return "".join(_ESCAPES.get(ch, ch) for ch in value)


def encode_value(value: object) -> str:
    """把值编码为带双引号的字面量。"""
    return '"' + escape_literal(str(value)) + '"'
