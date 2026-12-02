"""编译期策略：IRI、datatype、比较符的可接受集合。"""

from sparqseal.errors import CompileError

XSD_NAMESPACE = "http://www.w3.org/2001/XMLSchema#"

_DATATYPE_LOCAL_NAMES = (
    "string",
    "boolean",
    "integer",
    "int",
    "long",
    "decimal",
    "double",
    "dateTime",
    "date",
    "time",
    "anyURI",
)

ALLOWED_DATATYPES = frozenset(XSD_NAMESPACE + name for name in _DATATYPE_LOCAL_NAMES)

COMPARATORS = {
    "=": "=",
    "!=": "!=",
    "<": "<",
    "<=": "<=",
    ">": ">",
    ">=": ">=",
    "CONTAINS": "CONTAINS",
    "STARTS_WITH": "STRSTARTS",
}

_SCHEMES = ("http://", "https://")
_HOST_CHARS = set(
    "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-.:[]"
)
_FORBIDDEN_CHARS = set('<>"{}|^`\\')


def validate_iri(value: str) -> str:
    """确认 value 可作为绝对 IRI 嵌入查询，返回原值。"""
    if not isinstance(value, str) or not value:
        raise CompileError("IRI must be a non-empty string")
    if not value.startswith(_SCHEMES):
        raise CompileError(f"IRI must use an http(s) scheme: {value!r}")

    remainder = value.split("://", 1)[1]
    host = remainder
    for delimiter in ("/", "?", "#"):
        host = host.split(delimiter, 1)[0]
    if not host:
        raise CompileError(f"IRI has an empty host: {value!r}")
    if not set(host) <= _HOST_CHARS:
        raise CompileError(f"IRI has an invalid host: {value!r}")

    for ch in value:
        codepoint = ord(ch)
        if (
            ch in _FORBIDDEN_CHARS
            or ch.isspace()
            or codepoint < 0x20
            or codepoint == 0x7F
            or 0x80 <= codepoint <= 0x9F
        ):
            raise CompileError(f"IRI contains a forbidden character: {value!r}")
    return value


def normalize_datatype(datatype: str) -> str:
    """把 xsd:foo 展开为完整 IRI，其他形式原样返回。"""
    if not isinstance(datatype, str):
        raise CompileError(f"invalid datatype: {datatype!r}")
    if datatype.startswith("xsd:"):
        return XSD_NAMESPACE + datatype[len("xsd:"):]
    return datatype


def is_allowed_datatype(datatype: str) -> bool:
    """判断 datatype 是否在白名单内。"""
    if not isinstance(datatype, str) or not datatype:
        return False
    return normalize_datatype(datatype) in ALLOWED_DATATYPES


def resolve_comparator(operator: str) -> str:
    """返回比较符对应的 SPARQL 运算符或函数名。"""
    try:
        return COMPARATORS[operator]
    except KeyError:
        raise CompileError(f"unsupported comparator: {operator!r}") from None
