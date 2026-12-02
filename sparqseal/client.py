"""端点客户端：编译、查缓存、发查询、解析结果。"""

import json
import urllib.parse
import urllib.request

from sparqseal.cache import ResultCache, cache_key
from sparqseal.compile import DEFAULT_DATASET, compile_query

DEFAULT_ENDPOINT = "http://localhost:3030/ds/query"

_default_cache = ResultCache()


def _http_transport(query: str) -> list[dict[str, str]]:
    """把查询发往端点，返回扁平化的结果行。"""
    body = urllib.parse.urlencode({"query": query}).encode("utf-8")
    request = urllib.request.Request(
        DEFAULT_ENDPOINT,
        data=body,
        headers={
            "Content-Type": "application/x-www-form-urlencoded",
            "Accept": "application/sparql-results+json",
        },
    )
    with urllib.request.urlopen(request) as response:
        payload = json.loads(response.read().decode("utf-8"))
    variables = payload["head"]["vars"]
    return [
        {name: binding[name]["value"] for name in variables if name in binding}
        for binding in payload["results"]["bindings"]
    ]


def search(filters, dataset: str = DEFAULT_DATASET, *, transport=None, cache=None):
    """执行一次搜索，命中缓存时直接返回已保存的结果行。"""
    query = compile_query(filters, dataset)
    key = cache_key(filters, dataset)

    store = _default_cache if cache is None else cache
    cached = store.get(key)
    if cached is not None:
        return cached

    rows = (transport or _http_transport)(query)
    store.put(key, rows)
    return rows
