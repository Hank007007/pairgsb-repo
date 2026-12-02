"""进程内结果缓存。"""


def cache_key(filters) -> str:
    """由过滤条件生成缓存键。"""
    return repr(tuple(filters))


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
