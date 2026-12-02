from sparqseal.cache import ResultCache, cache_key
from sparqseal.compile import Filter


def test_same_filters_share_key():
    a = [Filter("ex:host", "ex:hostname", "=", "web-01")]
    b = [Filter("ex:host", "ex:hostname", "=", "web-01")]
    assert cache_key(a) == cache_key(b)


def test_different_values_differ_in_key():
    a = [Filter("ex:host", "ex:hostname", "=", "web-01")]
    b = [Filter("ex:host", "ex:hostname", "=", "web-02")]
    assert cache_key(a) != cache_key(b)


def test_cache_returns_stored_value():
    cache = ResultCache()
    key = cache_key([Filter("ex:host", "ex:hostname", "=", "web-01")])
    assert cache.get(key) is None
    cache.put(key, [{"s": "a"}])
    assert cache.get(key) == [{"s": "a"}]
    assert len(cache) == 1
    cache.clear()
    assert len(cache) == 0
