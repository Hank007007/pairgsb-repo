"""前缀名处理。"""

from sparqseal.errors import CompileError

PREFIXES = {
    "ex": "http://example.org/",
    "rdf": "http://www.w3.org/1999/02/22-rdf-syntax-ns#",
    "xsd": "http://www.w3.org/2001/XMLSchema#",
}

_LOCAL_FORBIDDEN = set(':/?#><{}"|^`\\')
_LOCAL_ALLOWED_PUNCTUATION = set("_-.~%")


def _valid_local_part(local: str) -> bool:
    if not local or local.startswith(".") or local.endswith("."):
        return False

    for ch in local:
        codepoint = ord(ch)
        if ch in _LOCAL_FORBIDDEN or ch.isspace():
            return False
        if codepoint < 0x20 or codepoint == 0x7F or 0x80 <= codepoint <= 0x9F:
            return False
        if ch.isascii() and not (
            ch.isalnum() or ch in _LOCAL_ALLOWED_PUNCTUATION
        ):
            return False
    return True


def qualify(name: str) -> str:
    """把 prefix:local 形式展开成完整 IRI 引用。"""
    if not isinstance(name, str):
        raise CompileError(f"invalid prefixed name: {name!r}")
    prefix, sep, local = name.partition(":")
    if not sep or prefix not in PREFIXES:
        raise CompileError(f"unknown prefix: {name!r}")
    if not _valid_local_part(local):
        raise CompileError(f"invalid prefixed name local part: {name!r}")
    return "<" + PREFIXES[prefix] + local + ">"
