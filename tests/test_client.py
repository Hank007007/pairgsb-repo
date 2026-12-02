from sparqseal.cache import ResultCache
from sparqseal.client import search
from sparqseal.compile import Filter


class RecordingTransport:
    """记录收到的查询文本，按数据集返回固定行。"""

    def __init__(self):
        self.queries = []

    def __call__(self, query):
        self.queries.append(query)
        return [{"s": "row"}]


def test_search_returns_transport_rows():
    transport = RecordingTransport()
    rows = search([Filter("ex:host", "ex:hostname", "=", "web-01")], transport=transport)
    assert rows == [{"s": "row"}]
    assert len(transport.queries) == 1


def test_search_reuses_cached_result():
    transport = RecordingTransport()
    cache = ResultCache()
    filters = [Filter("ex:host", "ex:hostname", "=", "web-01")]

    search(filters, transport=transport, cache=cache)
    search(filters, transport=transport, cache=cache)

    assert len(transport.queries) == 1
