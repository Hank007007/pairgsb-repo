"""出站头部生成：Subject 与 Message-ID。"""

import secrets

__all__ = ["emit_subject", "emit_message_id"]


def emit_subject(subject, reply=True):
    """根据原文主题生成回复或转发的 ``Subject`` 值。

    参数
    ----
    subject:
        原文主题。
    reply:
        ``True`` 生成回复主题，``False`` 生成转发主题。

    返回
    ----
        可直接写入头部的主题字符串。
    """
    text = "" if subject is None else str(subject)
    prefix = "Re: " if reply else "Fwd: "
    return prefix + text


def emit_message_id(root_id=None):
    """生成一个 ``Message-ID`` 值。

    参数
    ----
    root_id:
        会话根的消息标识，可为 ``None``。

    返回
    ----
        带尖括号的 ``Message-ID`` 字符串。
    """
    token = secrets.token_hex(12)
    return "<%s@mailfold.local>" % token
