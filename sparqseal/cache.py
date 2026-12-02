"""进程内结果缓存。"""

from sparqseal.compile import DEFAULT_DATASET


def cache_key(filters, dataset: str = DEFAULT_DATASET) -> str:
    """由数据集与过滤条件生成规范化缓存键。"""
    normalized_filters = tuple(
        (item.entity_type, item.property, item.operator, item.value, item.datatype)
        for item in filters
    )
    canonical_filters = tuple(sorted(repr(item) for item in normalized_filters))
    return repr((dataset, canonical_filters))


class ResultCache:
    """简单的进程内映射，保存端点返回的结果集。"""

    def __init__(self):
        self._entries: dict[str, object] = {}

    def get(self, key: str):
        return self._entries.get(key)

    def put(self, key: str, value) -> None:
        self._entries[key] = value

    def clear(self) -> None:
        self._entries.clear()

    def __len__(self) -> int:
        return len(self._entries)
