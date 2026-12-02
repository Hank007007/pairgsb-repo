import pytest

from sparqseal import policy
from sparqseal.cache import ResultCache, cache_key
from sparqseal.client import search
from sparqseal.compile import (
    DEFAULT_DATASET,
    QUERY_BYTE_BUDGET,
    Filter,
    compile_query,
)
from sparqseal.errors import CompileError
from sparqseal.literal import escape_literal

WAREHOUSE = "http://example.org/dataset/warehouse"


def test_literal_escapes_every_character_required_by_spec():
    assert escape_literal(r"C:\temp") == "C:\\\\temp"
    assert escape_literal('say "hi"') == 'say \\"hi\\"'
    assert escape_literal("line\nbreak") == "line\\nbreak"
    assert escape_literal("carriage\rreturn") == "carriage\\rreturn"
    assert escape_literal("tab\there") == "tab\\there"
    assert escape_literal("漢字") == "漢字"


def test_single_quote_is_not_escaped():
    assert escape_literal("it's fine") == "it's fine"


def test_compiled_literals_stay_on_one_line_and_preserve_backslashes():
    query = compile_query([Filter("ex:host", "ex:name", "=", r"C:\temp")])
    assert r'?o = "C:\\temp"' in query

    newline_query = compile_query([Filter("ex:host", "ex:note", "=", "left\nright")])
    assert r'?o = "left\nright"' in newline_query
    assert '"left\nright"' not in newline_query

    control_query = compile_query(
        [Filter("ex:host", "ex:note", "=", "a\rb\tc")]
    )
    assert r'?o = "a\rb\tc"' in control_query


@pytest.mark.parametrize(
    "property_name",
    [
        "http://evil.example/x> ?s ?p ?o . FILTER(true",
        "https://evil.example/x{ ?s ?p ?o . FILTER(true",
        r"http://evil.example/x\ ?s ?p ?o . FILTER(true",
        "ftp://example.org/x",
    ],
)
def test_unsafe_full_iri_properties_are_rejected(property_name):
    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", property_name, "=", "x")])


@pytest.mark.parametrize(
    "dataset",
    [
        "ftp://example.org/d",
        "http://example.org/d> ?s ?p ?o . FILTER(true",
        "http://example.org/d\n",
    ],
)
def test_unsafe_datasets_are_rejected(dataset):
    with pytest.raises(CompileError):
        compile_query([], dataset=dataset)


def test_compile_calls_policy_validate_iri(monkeypatch):
    seen = []
    original = policy.validate_iri

    def spy(value):
        seen.append(value)
        return original(value)

    monkeypatch.setattr(policy, "validate_iri", spy)

    property_iri = "https://data.example.org/ns#hostname"
    dataset = "https://data.example.org/dataset"
    compile_query(
        [Filter("ex:host", property_iri, "=", "web-01")],
        dataset=dataset,
    )

    assert dataset in seen
    assert property_iri in seen


@pytest.mark.parametrize(
    "property_name",
    [
        "ex:a> ?s ?p ?o . FILTER(true",
        "ex:a b",
        "ex:/x",
        "ex:a:b",
        "ex:.a",
        "ex:a.",
        "ex:",
        "ex:a#b",
        r"ex:a\b",
    ],
)
def test_unsafe_prefixed_name_local_parts_are_rejected(property_name):
    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", property_name, "=", "x")])


@pytest.mark.parametrize(
    "property_name",
    ["ex:a-b.c~d%e", "ex:_x", "ex:-x", "ex:资产"],
)
def test_valid_prefixed_name_local_parts_are_accepted(property_name):
    query = compile_query([Filter("ex:host", property_name, "=", "x")])
    assert query.count("SELECT") == 1


@pytest.mark.parametrize(
    "datatype",
    ["xsd:secret", "http://evil.example/datatype", "xsd:"],
)
def test_datatypes_outside_the_whitelist_are_rejected(datatype):
    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", "ex:count", "=", "1", datatype=datatype)])


def test_prefixed_whitelisted_datatype_is_expanded():
    query = compile_query(
        [Filter("ex:host", "ex:count", "=", "1", datatype="xsd:integer")]
    )
    assert '"1"^^<http://www.w3.org/2001/XMLSchema#integer>' in query


def test_empty_datatype_adds_no_datatype_suffix():
    query = compile_query(
        [Filter("ex:host", "ex:name", "=", "x", datatype="")]
    )
    assert '"x"' in query
    assert "^^<" not in query


def test_budget_counts_escaped_utf8_bytes_not_input_characters():
    assert len(compile_query([]).encode("utf-8")) <= QUERY_BYTE_BUDGET

    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", "ex:name", "=", "汉" * 800)])

    with pytest.raises(CompileError):
        compile_query([Filter("ex:host", "ex:name", "=", "\\" * 800)])


def test_cache_key_includes_dataset():
    filters = [Filter("ex:host", "ex:hostname", "=", "web-01")]
    assert cache_key(filters, DEFAULT_DATASET) != cache_key(filters, WAREHOUSE)


def test_cache_key_does_not_depend_on_filter_order():
    first = Filter("ex:host", "ex:hostname", "=", "web-01")
    second = Filter("ex:host", "ex:os", "=", "linux")
    dataset = DEFAULT_DATASET

    assert cache_key([first, second], dataset) == cache_key(
        [second, first], dataset
    )


def test_search_does_not_share_results_across_datasets():
    class RecordingTransport:
        def __init__(self):
            self.queries = []

        def __call__(self, query):
            self.queries.append(query)
            return [{"s": query}]

    transport = RecordingTransport()
    cache = ResultCache()
    filters = [Filter("ex:host", "ex:hostname", "=", "web-01")]

    default_rows = search(
        filters, dataset=DEFAULT_DATASET, transport=transport, cache=cache
    )
    warehouse_rows = search(
        filters, dataset=WAREHOUSE, transport=transport, cache=cache
    )

    assert len(transport.queries) == 2
    assert default_rows != warehouse_rows
    assert f"GRAPH <{WAREHOUSE}>" in transport.queries[1]

    search(filters, dataset=DEFAULT_DATASET, transport=transport, cache=cache)
    assert len(transport.queries) == 2
