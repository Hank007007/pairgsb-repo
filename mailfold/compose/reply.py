"""回复构造。"""

from .header import emit_message_id, emit_subject

__all__ = ["pick_recipient", "build_reply"]


def _field(msg, name, default=None):
    if msg is None:
        return default
    variants = (name, name.lower(), name.replace("-", "_").lower())
    for key in variants:
        if key in msg and msg[key] is not None:
            return msg[key]
    return default


def pick_recipient(msg, domains=None):
    """选择回复的收件人。

    参数
    ----
    msg:
        原邮件。
    domains:
        发件域白名单，可为 ``None``。

    返回
    ----
        收件人地址字符串；没有可用收件人时返回 ``None``。
    """
    reply_to = _field(msg, "Reply-To")
    if reply_to:
        return reply_to
    return _field(msg, "From")


def build_reply(msg, domains=None, root_id=None):
    """生成一封回复的头部。

    参数
    ----
    msg:
        原邮件。
    domains:
        发件域白名单。
    root_id:
        会话根的消息标识。

    返回
    ----
        头部字典，键为头部名。
    """
    to = pick_recipient(msg, domains)
    subject = emit_subject(_field(msg, "Subject", ""), reply=True)
    references = _field(msg, "References", "")
    headers = {
        "To": to,
        "Subject": subject,
        "In-Reply-To": references,
        "References": references,
        "Message-ID": emit_message_id(root_id),
    }
    cc = _field(msg, "Cc")
    if cc:
        headers["Cc"] = cc
    return headers
