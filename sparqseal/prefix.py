"""前缀名处理。"""

from sparqseal.errors import CompileError

PREFIXES = {
    "ex": "http://example.org/",
    "rdf": "http://www.w3.org/1999/02/22-rdf-syntax-ns#",
    "xsd": "http://www.w3.org/2001/XMLSchema#",
}


def qualify(name: str) -> str:
    """把 prefix:local 形式展开成完整 IRI 引用。"""
    prefix, sep, local = name.partition(":")
    if not sep or prefix not in PREFIXES:
        raise CompileError(f"unknown prefix: {name!r}")
    return "<" + PREFIXES[prefix] + local + ">"
