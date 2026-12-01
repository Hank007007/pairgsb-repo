"""Message-ID / References / In-Reply-To 的解析与格式化。

对外接口：

``parse_message_ids(value, limit=20)``
    从一段头部值中取出消息标识列表（不含尖括号）。

``parse_message_id(value)``
    解析单个 ``Message-ID`` 头；不合规时返回 ``None``。

``parse_in_reply_to(value)``
    从 ``In-Reply-To`` 头部值中取出用于指回父消息的第一个标识。

``format_references(ids, limit=20)``
    把若干标识拼成可写入 ``References`` 头部的字符串。

解析与拼装口径见 ``docs/threading.md`` §2 与 §5：收信侧与出站侧共用本模块，
compose 层不得自行切分或拼接标识串。
"""

__all__ = [
    "parse_message_ids",
    "parse_message_id",
    "parse_in_reply_to",
    "format_references",
]


def _iter_bracketed(text):
    """按出现顺序产出每个完整 ``<...>`` 对内部、已 trim 的内容。

    一个标识从 ``<`` 开始，到其后第一个配对的 ``>`` 结束；若找到配对
    ``>`` 之前输入结束（未闭合的 ``<``），该片段及其后内容整段丢弃
    （threading.md §2.1 第 4 条）。尖括号之外的内容天然被跳过。
    """
    search_from = 0
    while True:
        open_pos = text.find("<", search_from)
        if open_pos == -1:
            return
        close_pos = text.find(">", open_pos + 1)
        if close_pos == -1:
            return
        yield text[open_pos + 1:close_pos].strip()
        search_from = close_pos + 1


def parse_message_ids(value, limit=20):
    """从头部值中解析消息标识。

    参数
    ----
    value:
        头部原文，例如 ``"<a@x> <b@y>"``。``None`` 或空串返回空列表。
    limit:
        最多返回多少个标识；默认 ``20``，超过时保留**最后** ``limit`` 个
        （越靠近当前邮件的祖先越重要，见 §2.1 第 7 条）；``None`` 表示不限制。

    返回
    ----
    标识字符串列表，元素不含尖括号、不含首尾空白；空标识与未闭合片段已丢弃。
    """
    if value is None:
        return []
    text = str(value)
    ids = [ident for ident in _iter_bracketed(text) if ident]
    if limit is None:
        return ids
    if limit <= 0:
        return []
    return ids[-limit:]


def parse_message_id(value):
    """解析单个 ``Message-ID`` 头（§2.2 第 1 条）。

    必须恰好有一对成对的 ``<`` ``>`` 且尖括号内非空；否则视为没有可用身份，
    返回 ``None``。
    """
    if value is None:
        return None
    text = str(value).strip()
    if not text or text.count("<") != 1 or text.count(">") != 1:
        return None
    open_pos = text.find("<")
    close_pos = text.find(">", open_pos + 1)
    if close_pos == -1:
        return None
    ident = text[open_pos + 1:close_pos].strip()
    return ident or None


def parse_in_reply_to(value):
    """从 ``In-Reply-To`` 头部值中取出父消息标识；没有有效标识时返回 ``None``。

    与 :func:`parse_message_ids` 的区别（§2.2 第 2 条）：只取**第一个**
    有效标识，且不受 20 个上限影响。
    """
    ids = parse_message_ids(value, limit=None)
    if not ids:
        return None
    return ids[0]


def _clean_ident_item(item):
    """把列表中的一个元素清洗成干净的标识内部文本。

    元素可以是裸标识（``a@x``）、带尖括号的标识（``<a@x>``），也可以夹带
    注释（``<a@x> (note)``）；注释与尖括号残片不进入输出（§2.3 第 2 条）。
    """
    if item is None:
        return None
    text = str(item).strip()
    if not text or text in ("<", ">", "<>"):
        return None
    bracketed = parse_message_ids(text, limit=None)
    if bracketed:
        return bracketed[0]
    cleaned = text.strip("<>").strip()
    return cleaned or None


def format_references(ids, limit=20):
    """把标识列表拼成 ``References`` 头部值。

    参数
    ----
    ids:
        标识序列。元素可以带尖括号、注释，也可以是裸标识。
    limit:
        最多保留多少个标识；默认 ``20``，超限时保留**最后** ``limit`` 个
        （§2.3 第 5 条）；``None`` 表示不限制。

    返回
    ----
    以单个空格分隔、每个标识都由 ``<`` ``>`` 包裹的字符串，例如
    ``"<a@x> <b@y>"``。输出可被 :func:`parse_message_ids` 原样解析回来。
    """
    cleaned = []
    for item in ids or ():
        ident = _clean_ident_item(item)
        if ident:
            cleaned.append(ident)
    if limit is not None:
        if limit <= 0:
            return ""
        cleaned = cleaned[-limit:]
    return " ".join("<%s>" % ident for ident in cleaned)
