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
    if not isinstance(name, str) or not name:
        raise CompileError(f"invalid IRI or prefixed name: {name!r}")
    if "://" in name:
        return iri.encode(policy.validate_iri(name))
    return prefix.qualify(name)


def _encode_literal(value: object, datatype: str | None) -> str:
    text = literal.encode_value(value)
    if datatype:
        if not policy.is_allowed_datatype(datatype):
            raise CompileError(f"unsupported datatype: {datatype!r}")
        text += "^^<" + policy.normalize_datatype(datatype) + ">"
    return text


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
    seen_types: set[str] = set()
    dataset_ref = iri.encode(policy.validate_iri(dataset))

    for item in filters:
        if item.entity_type and item.entity_type not in seen_types:
            seen_types.add(item.entity_type)
            type_patterns.append(
                "    ?s " + _reference(RDF_TYPE) + " " + _reference(item.entity_type) + " ."
            )
        clause = compile_filter(item)
        if clause is not None:
            clauses.append("    " + clause)

    lines = [
        "SELECT ?s ?p ?o",
        "WHERE {",
        "  GRAPH " + dataset_ref + " {",
        "    ?s ?p ?o .",
    ]
    lines.extend(type_patterns)
    lines.extend(clauses)
    lines.extend(["  }", "}"])
    query = "\n".join(lines) + "\n"

    byte_size = len(query.encode("utf-8"))
    if byte_size > QUERY_BYTE_BUDGET:
        raise CompileError(
            f"query exceeds budget: {byte_size} > {QUERY_BYTE_BUDGET} bytes"
        )
    return query
