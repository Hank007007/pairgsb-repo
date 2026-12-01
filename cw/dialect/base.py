"""方言的公共定义与登记表。

方言对象是渲染阶段唯一知道「目标库长什么样」的地方：标识符怎么引、
占位符怎么写、LIKE 的 ESCAPE 子句长什么样、LIMIT/OFFSET 怎么写。
"""

from ..errors import CompileError

_DIALECTS = {}


class Dialect:
    """一种目标库方言。子类实现四个渲染钩子。"""

    name = ""
    quote_char = ""
    reuse_params = False

    def quote(self, part):
        """给单个标识符段加引号。"""
        quote = self.quote_char
        return quote + part.replace(quote, quote * 2) + quote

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
    """按名字取方言；名字大小写不敏感，未登记的名字按编译失败处理。"""
    if isinstance(name, str):
        dialect = _DIALECTS.get(name.lower())
        if dialect is not None:
            return dialect
    raise CompileError(f"unknown dialect: {name!r}")


def names():
    return sorted(_DIALECTS)
