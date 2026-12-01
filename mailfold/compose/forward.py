"""转发构造（``docs/reply-compose.md`` §1.6、§2.2、§2.4）。

转发正文以引用头开始，逐行写出原文的 ``From:`` / ``To:`` / ``Date:`` /
``Subject:``：

* 绝不写出原文 ``Cc:``；
* 引用头每项值做行内换行转义，``\\r`` / ``\\n`` 不能断开引用头或注入新头部行；
* 原文正文每一行都加引用标记（``> ``），使伪装成头部的行不再处于头部位置；
* 引用头与正文之间用空行分隔。
"""

from .header import emit_message_id, emit_subject

__all__ = ["build_forward", "sanitize_header_value", "quote_body_lines"]

_QUOTE_BANNER = "---------- Forwarded message ----------"
_QUOTE_FIELDS = (
    ("From", "From"),
    ("To", "To"),
    ("Date", "Date"),
    ("Subject", "Subject"),
)


def _field(msg, name, default=""):
    if msg is None:
        return default
    variants = (name, name.lower(), name.replace("-", "_").lower())
    for key in variants:
        if key in msg and msg[key] is not None:
            return msg[key]
    return default


def sanitize_header_value(value):
    """把头部值压成单行：CR/LF 替换为空格并裁剪，防止换行注入（§1.6 第 3 条）。"""
    if value is None:
        return ""
    text = str(value)
    text = text.replace("\r\n", " ").replace("\r", " ").replace("\n", " ")
    return text.strip()


def quote_body_lines(body):
    """给原文正文的每一行加引用标记（§1.6 第 4 条）。

    空行输出为 ``>``；非空行输出为 ``> <原行>``。这样即使原行以
    ``From:`` / ``To:`` 开头，也会因为 ``> `` 前缀而处于正文位置。
    """
    lines = str(body if body is not None else "").splitlines()
    return "\n".join("> " + line if line else ">" for line in lines)


def build_forward(msg, to=None):
    """生成一封转发的头部与正文。

    参数
    ----
    msg:
        原邮件（映射形式的头部 + ``body``）。
    to:
        转发的收件人；``None`` 表示由调用方决定。

    返回
    ----
        字典，含 ``To``、``Subject``、``Message-ID`` 与 ``body``。
    """
    subject = emit_subject(_field(msg, "Subject"), reply=False)

    quote_header = [_QUOTE_BANNER]
    for label, field_name in _QUOTE_FIELDS:
        value = sanitize_header_value(_field(msg, field_name))
        if value:
            quote_header.append("%s: %s" % (label, value))

    quoted_body = quote_body_lines(_field(msg, "body", ""))

    body_parts = quote_header + [""]
    if quoted_body:
        body_parts.append(quoted_body)

    return {
        "To": to,
        "Subject": subject,
        "Message-ID": emit_message_id(_field(msg, "Message-ID")),
        "body": "\n".join(body_parts),
    }
