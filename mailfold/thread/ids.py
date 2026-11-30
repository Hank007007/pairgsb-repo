"""Message-ID / References / In-Reply-To 的解析与格式化。

对外接口：

``parse_message_ids(value, limit=20)``
    从一段头部值中取出消息标识列表（不含尖括号）。

``parse_in_reply_to(value)``
    从 ``In-Reply-To`` 头部值中取出用于指回父消息的标识。

``format_references(ids, limit=20)``
    把若干标识拼成可写入 ``References`` 头部的字符串。
"""

__all__ = ["parse_message_ids", "parse_in_reply_to", "format_references"]


def parse_message_ids(value, limit=20):
    """从头部值中解析消息标识。

    参数
    ----
    value:
        头部原文，例如 ``"<a@x> <b@y>"``。``None`` 或空串返回空列表。
    limit:
        最多返回多少个标识；``None`` 表示不限制。

    返回
    ----
    标识字符串列表，元素不含尖括号。
    """
    if not value:
        return []
    text = str(value)
    chunks = text.split("<")[1:]
    ids = []
    for chunk in chunks:
        ident = chunk.split(">", 1)[0].strip()
        ids.append(ident)
    if limit is not None:
        ids = ids[:limit]
    return ids


def parse_in_reply_to(value):
    """从 ``In-Reply-To`` 头部值中取出父消息标识；没有则返回 ``None``。"""
    ids = parse_message_ids(value, limit=None)
    if not ids:
        return None
    return ids[-1]


def format_references(ids, limit=20):
    """把标识列表拼成 ``References`` 头部值。

    参数
    ----
    ids:
        标识序列。元素可以带尖括号，也可以是裸标识。
    limit:
        最多保留多少个标识；``None`` 表示不限制。

    返回
    ----
    以单个空格分隔的标识串，例如 ``"<a@x> <b@y>"``。
    """
    selected = list(ids)
    if limit is not None:
        selected = selected[:limit]
    return " ".join(str(item) for item in selected)
