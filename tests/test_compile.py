import pytest

from sparqseal.compile import DEFAULT_DATASET, Filter, compile_query
from sparqseal.errors import CompileError


def test_query_is_single_select_over_default_dataset():
    query = compile_query([])
    assert query.count("SELECT") == 1
    assert f"GRAPH <{DEFAULT_DATASET}>" in query
    assert "?s ?p ?o" in query


def test_query_uses_requested_dataset():
    query = compile_query([], dataset="http://example.org/dataset/warehouse")
    assert "GRAPH <http://example.org/dataset/warehouse>" in query


def test_single_filter_lands_in_filter_clause():
    query = compile_query(
        [Filter("ex:host", "ex:hostname", "=", "web-01")]
    )
    assert 'FILTER (?p = <http://example.org/hostname> && ?o = "web-01")' in query
    assert "?s <http://www.w3.org/1999/02/22-rdf-syntax-ns#type> <http://example.org/host>" in query


def test_multiple_filters_are_conjoined():
    query = compile_query(
        [
            Filter("ex:host", "ex:hostname", "=", "web-01"),
            Filter("ex:host", "ex:os", "STARTS_WITH", "linux"),
        ]
    )
    assert query.count("FILTER") == 2
    assert "UNION" not in query


def test_contains_operator_uses_function_form():
    query = compile_query([Filter("ex:host", "ex:hostname", "CONTAINS", "web")])
    assert 'CONTAINS(STR(?o), "web")' in query


def test_none_value_contributes_no_clause():
    query = compile_query([Filter("ex:host", "ex:hostname", "=", None)])
    assert "FILTER" not in query


def test_full_iri_property_is_used_directly():
    query = compile_query(
        [Filter("ex:host", "https://data.example.org/ns#hostname", "=", "web-01")]
    )
    assert "<https://data.example.org/ns#hostname>" in query


def test_datatype_is_attached_to_literal():
    query = compile_query(
        [
            Filter(
                "ex:host",
                "ex:cpu_count",
                ">",
                "8",
                datatype="http://www.w3.org/2001/XMLSchema#integer",
            )
        ]
    )
    assert '"8"^^<http://www.w3.org/2001/XMLSchema#integer>' in query


def test_unknown_comparator_is_rejected():
    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", "ex:hostname", "~=", "web-01")])
