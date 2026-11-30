"""转发构造。"""

from .header import emit_message_id, emit_subject

__all__ = ["build_forward"]


def _field(msg, name, default=""):
    if msg is None:
        return default
    variants = (name, name.lower(), name.replace("-", "_").lower())
    for key in variants:
        if key in msg and msg[key] is not None:
            return msg[key]
    return default


def build_forward(msg, to=None):
    """生成一封转发的头部与正文。

    参数
    ----
    msg:
        原邮件。
    to:
        转发的收件人；``None`` 表示由调用方决定。

    返回
    ----
        字典，含 ``To``、``Subject``、``Message-ID`` 与 ``body``。
    """
    subject = emit_subject(_field(msg, "Subject"), reply=False)
    lines = ["---------- Forwarded message ----------"]
    lines.append("From: %s" % _field(msg, "From"))
    lines.append("To: %s" % _field(msg, "To"))
    cc = _field(msg, "Cc")
    if cc:
        lines.append("Cc: %s" % cc)
    date = _field(msg, "Date")
    if date:
        lines.append("Date: %s" % date)
    lines.append("Subject: %s" % _field(msg, "Subject"))
    lines.append("")
    body = _field(msg, "body")
    if body:
        lines.append(body)
    return {
        "To": to,
        "Subject": subject,
        "Message-ID": emit_message_id(_field(msg, "Message-ID")),
        "body": "\n".join(lines),
    }
