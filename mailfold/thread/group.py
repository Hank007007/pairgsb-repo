"""会话表与归并逻辑。"""

from .subject import fold

__all__ = ["Thread", "assign_thread"]


class Thread:
    """一条会话。

    属性
    ----
    root_id:
        根消息的标识，可为 ``None``。
    subject:
        会话主题索引所用的折叠主题。
    participants:
        参与者规范地址集合。
    messages:
        已归入本会话的消息标识列表。
    """

    def __init__(self, root_id=None, subject=None, participants=None):
        self.root_id = root_id
        self.subject = subject
        self.participants = set(participants or ())
        self.messages = []
        if root_id:
            self.messages.append(root_id)

    def __repr__(self):
        return "Thread(root_id=%r, subject=%r)" % (self.root_id, self.subject)


def _field(msg, name, default=None):
    if msg is None:
        return default
    variants = (name, name.lower(), name.replace("-", "_").lower())
    for key in variants:
        if key in msg and msg[key] is not None:
            return msg[key]
    return default


def _last_reference(value):
    """取出 References 头里的最后一个标识。"""
    if not value:
        return None
    tokens = str(value).split()
    if not tokens:
        return None
    return tokens[-1].strip("<>")


def _message_id(msg):
    raw = _field(msg, "Message-ID")
    if not raw:
        return None
    return str(raw).strip().strip("<>")


def assign_thread(threads, msg, domains=None):
    """把一封新邮件归入会话表。

    参数
    ----
    threads:
        已有会话列表；本函数可能向其追加新会话。
    msg:
        新邮件（映射形式的头部 + ``body``）。
    domains:
        发件域白名单，可为 ``None``。

    返回
    ----
    归入或新建的 :class:`Thread`。
    """
    message_id = _message_id(msg)

    reference = _last_reference(_field(msg, "References"))
    if reference:
        for thread in threads:
            if reference in thread.messages:
                thread.messages.append(message_id)
                return thread

    subject_key = fold(_field(msg, "Subject", ""))
    if subject_key:
        for thread in threads:
            if thread.subject == subject_key:
                thread.messages.append(message_id)
                return thread

    thread = Thread(root_id=message_id, subject=subject_key)
    threads.append(thread)
    return thread
