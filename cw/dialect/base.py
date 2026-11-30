"""方言的公共定义与登记表。

方言对象是渲染阶段唯一知道「目标库长什么样」的地方：标识符怎么引、
占位符怎么写、LIKE 的 ESCAPE 子句长什么样、LIMIT/OFFSET 怎么写。
"""

_DIALECTS = {}


class Dialect:
    """一种目标库方言。子类实现四个渲染钩子。"""

    name = ""

    def quote(self, part):
        """给单个标识符段加引号。"""
        raise NotImplementedError

    def placeholder(self, index):
        """第 ``index`` 个（从 1 开始）参数的占位符文本。"""
        raise NotImplementedError

    def like_escape_clause(self):
        """LIKE 模式参数之后要写的 ESCAPE 子句。"""
        raise NotImplementedError

    def render_limit(self, limit, offset):
        """把分页参数渲染成末尾子句。"""
        raise NotImplementedError


def register(dialect):
    """登记一个方言实例。"""
    _DIALECTS[dialect.name] = dialect
    return dialect


def get(name):
    """按名字取方言。"""
    return _DIALECTS.get(name, _DIALECTS["postgres"])


def names():
    return sorted(_DIALECTS)
