"""绑定参数的收集与按方言渲染。

构建阶段把字面量交给 :class:`ParamList`，由它给出该值在 SQL 文本里的
占位符；语句拼好之后，:attr:`ParamList.values` 按绑定顺序给出参数序列。
"""


class ParamList:
    """按出现顺序收集绑定参数。"""

    def __init__(self, dialect):
        self.dialect = dialect
        self._values = []

    @property
    def values(self):
        return list(self._values)

    def __len__(self):
        return len(self._values)

    def add(self, value):
        """登记一个右值，返回它在 SQL 文本中应使用的占位符。

        方言复用编号时（PostgreSQL），同一个值再次登记会拿到原来的编号；
        否则（MySQL）每次出现都追加一个新参数。
        """
        if self.dialect.reuse_params:
            for index, existing in enumerate(self._values, 1):
                if _same_value(existing, value):
                    return self.dialect.placeholder(index)
        self._values.append(value)
        return self.dialect.placeholder(len(self._values))


def _same_value(left, right):
    """「同一个值」按类型与内容同时判定。"""
    return type(left) is type(right) and left == right
