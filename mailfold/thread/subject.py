"""主题归一化：剥前缀与折叠。

两步流水线（``docs/threading.md`` §3.2，顺序不可交换）：

1. :func:`strip_prefixes` 剥掉任意层数、任意组合的回复/转发标记与方括号列表标签；
2. :func:`fold` 对剥剩的主体只做 ASCII 字母大小写折叠与空白裁剪。

非 ASCII 字符的大小写保持不变（§3.4 第 1 条）。
"""

import re

__all__ = ["strip_prefixes", "fold"]

# §3.5 附表中的 ASCII 标记；比较时忽略 ASCII 大小写（§3.3 第 2 条）。
# 按长度降序排列，避免短标记抢先匹配。
_ASCII_MARKERS = (
    "Odpowiedz",
    "Antw",
    "Resp",
    "Fwd",
    "Odp",
    "Res",
    "Rif",
    "Ynt",
    "Sv",
    "Aw",
    "Fw",
    "Re",
    "Vs",
    "Tr",
    "R",
)

# §3.5 附表中的非 ASCII 标记；按表中原文精确匹配，不做大小写等价。
# （用码点转义书写，避免源码传输中的字形歧义。）
_UNICODE_MARKERS = (
    "回复",  # 中文简体 reply  U+56DE U+590D
    "回覆",  # 中文繁体 reply  U+56DE U+8907
    "转发",  # 中文简体 forward U+8F6C U+53D1
    "轉寄",  # 中文繁体 forward U+8FFD U+5BC4
    "轉發",  # 中文繁体 forward 变体 U+8FFD U+767C
    "答复",  # 中文简体 reply 变体 U+7B54 U+590D
    "返信",  # 日语 reply U+8FD4 U+4FE1
    "転送",  # 日语 forward U+8E22 U+9001
    "회신",  # 韩语 reply U+D68C U+C2E0
    "전달",  # 韩语 forward U+C804 U+B2EC
    "Ответ",  # 俄语 reply U+041E U+0442 U+0432 U+0435 U+0442
    "Пересл",  # 俄语 forward U+041F U+0435 U+0440 U+0435 U+0441 U+043B
    "Απ",  # 希腊语 reply U+0391 U+03C0
    "Πρθ",  # 希腊语 forward U+03A0 U+03C1 U+03B8
    "رد",  # 阿拉伯语 reply U+0631 U+062F
    "تحويل",  # 阿拉伯语 forward U+062A U+062D U+0648 U+064A U+0644
    "השב",  # 希伯来语 reply U+05D4 U+05E9 U+05D1
    "הועבר",  # 希伯来语 forward U+05D4 U+05D5 U+05E2 U+05D1 U+05E8
)

# 标记后必须紧跟冒号；冒号前后允许空白（§3.3 第 3 条），冒号后空白一并消费。
_MARKER_TAIL = r"\s*:\s*"

_ASCII_PREFIX_RE = re.compile(
    r"(?:%s)%s" % ("|".join(_ASCII_MARKERS), _MARKER_TAIL),
    re.IGNORECASE,
)
_UNICODE_PREFIX_RE = re.compile(
    r"(?:%s)%s" % ("|".join(re.escape(marker) for marker in _UNICODE_MARKERS), _MARKER_TAIL)
)

# 完整配对的方括号列表标签，如 ``[list]``、``[外部]``、``[EXTERNAL]``（§3.3）。
_LIST_TAG_RE = re.compile(r"\[[^\[\]]*\]")

# 仅折叠 ASCII 大写字母（A-Z -> a-z），非 ASCII 大小写原样保留（§3.4 第 1 条）。
_ASCII_LOWER_MAP = {
    ord("A") + offset: ord("a") + offset for offset in range(26)
}


def strip_prefixes(subject):
    """剥掉主题开头的任意层回复/转发前缀与列表标签，返回剩余主体。

    前缀可以任意嵌套、任意顺序出现（§3.3 第 1 条）；剥到不再匹配为止，
    并对剩余部分做首尾裁剪（§3.3 第 4 条）。整串都是前缀时返回空串。
    只处理字符串开头，不处理正文中间出现的标记（§3.3 第 6 条）。
    """
    text = "" if subject is None else str(subject)
    while True:
        text = text.lstrip()
        if not text:
            return ""

        tag_match = _LIST_TAG_RE.match(text)
        if tag_match is not None:
            text = text[tag_match.end():]
            continue

        marker_match = _ASCII_PREFIX_RE.match(text)
        if marker_match is None:
            marker_match = _UNICODE_PREFIX_RE.match(text)
        if marker_match is not None:
            text = text[marker_match.end():]
            continue

        return text.strip()


def fold(subject):
    """把主题归一化成用于比较的折叠形式（§3.4）。

    先 :func:`strip_prefixes` 剥前缀，再仅对 ASCII 字母做小写折叠，
    最后保证首尾无空白。两个主题当且仅当折叠结果逐字节相等时，
    才在 subject 维度指向同一会话。
    """
    core = strip_prefixes(subject)
    return core.translate(_ASCII_LOWER_MAP).strip()
