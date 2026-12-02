"""条件编译：把搜索条件变成一条 SPARQL SELECT。"""

from dataclasses import dataclass

from sparqseal import iri, literal, policy, prefix
from sparqseal.errors import CompileError

DEFAULT_DATASET = "http://example.org/dataset/default"

QUERY_BYTE_BUDGET = 1024

RDF_TYPE = "http://www.w3.org/1999/02/22-rdf-syntax-ns#type"

_FUNCTION_FORM = frozenset({"CONTAINS", "STRSTARTS"})


@dataclass(frozen=True)
class Filter:
    """一条搜索条件。"""

    entity_type: str
    property: str
    operator: str
    value: object
    datatype: str | None = None


def _reference(name: str) -> str:
    """把属性或类型名写成 IRI 引用。"""
    if "://" in name:
        return iri.encode(name)
    return prefix.qualify(name)


def _encode_literal(value: object, datatype: str | None) -> str:
    text = literal.encode_value(value)
    if datatype:
        text += "^^<" + datatype + ">"
    return text


def _raw_size(item: Filter) -> int:
    """条件在进入编译前的字符规模，用于预算估算。"""
    size = len(str(item.value)) + len(item.property) + len(item.operator)
    if item.entity_type:
        size += len(item.entity_type)
    if item.datatype:
        size += len(item.datatype)
    return size


def compile_filter(item: Filter) -> str | None:
    """把一条条件编译为 FILTER 子句；无值时返回 None。"""
    if item.value is None:
        return None

    operator = policy.resolve_comparator(item.operator)
    prop = _reference(item.property)
    value = _encode_literal(item.value, item.datatype)

    if operator in _FUNCTION_FORM:
        expression = f"{operator}(STR(?o), {value})"
    else:
        expression = f"?o {operator} {value}"
    return f"FILTER (?p = {prop} && {expression})"


def compile_query(filters, dataset: str = DEFAULT_DATASET) -> str:
    """编译条件序列，返回一条 SELECT 查询文本。"""
    type_patterns: list[str] = []
    clauses: list[str] = []
    raw_size = len(dataset)
    seen_types: set[str] = set()

    for item in filters:
        if item.entity_type and item.entity_type not in seen_types:
            seen_types.add(item.entity_type)
            type_patterns.append(
                "    ?s " + _reference(RDF_TYPE) + " " + _reference(item.entity_type) + " ."
            )
        clause = compile_filter(item)
        if clause is not None:
            clauses.append("    " + clause)
        raw_size += _raw_size(item)

    if raw_size > QUERY_BYTE_BUDGET:
        raise CompileError(
            f"query exceeds budget: {raw_size} > {QUERY_BYTE_BUDGET} characters"
        )

    lines = [
        "SELECT ?s ?p ?o",
        "WHERE {",
        "  GRAPH " + iri.encode(dataset) + " {",
        "    ?s ?p ?o .",
    ]
    lines.extend(type_patterns)
    lines.extend(clauses)
    lines.extend(["  }", "}"])
    return "\n".join(lines) + "\n"
