"""回复构造（``docs/reply-compose.md`` §1、§2）。

收件人选择与白名单、``In-Reply-To`` / ``References`` 的拼装都走共享口径：
地址归一化在 :mod:`mailfold.addr.policy`，标识解析/格式化在
:mod:`mailfold.thread.ids`，主题在 :mod:`mailfold.compose.header`。
"""

from ..addr.policy import allowed_sender_domain
from ..thread.ids import format_references, parse_message_id, parse_message_ids
from .header import emit_message_id, emit_subject

__all__ = ["ReplyError", "RecipientNotAllowed", "pick_recipient", "build_reply"]


class ReplyError(Exception):
    """回复无法按规范构造时抛出，携带可判断原因的信息（§4）。"""


class RecipientNotAllowed(ReplyError):
    """没有可投递且通过发件域白名单的回复目标（§1.3、§4.2）。"""


def _field(msg, name, default=None):
    if msg is None:
        return default
    variants = (name, name.lower(), name.replace("-", "_").lower())
    for key in variants:
        if key in msg and msg[key] is not None:
            return msg[key]
    return default


def _dedupe(items):
    seen = set()
    result = []
    for item in items:
        if item and item not in seen:
            seen.add(item)
            result.append(item)
    return result


def pick_recipient(msg, domains=None):
    """选择回复的收件人（§1.2、§1.3）。

    候选优先级：原文 ``Reply-To`` 优先，其次原文 ``From``；候选地址的域必须
    先归一化再通过白名单（白名单为空则什么都不允许）。``Reply-To`` 在白名单
    外时回退 ``From``；两者都不可用或都不通过时返回 ``None``。

    返回的是**原始投递值**（保留显示名等原样形式）；白名单比较使用规范键。
    不会从 ``To`` / ``Cc`` / ``Bcc`` / ``Sender`` 自动补全收件人。
    """
    reply_to = _field(msg, "Reply-To")
    if reply_to and allowed_sender_domain(reply_to, domains):
        return str(reply_to).strip()

    from_addr = _field(msg, "From")
    if from_addr and allowed_sender_domain(from_addr, domains):
        return str(from_addr).strip()

    return None


def build_reply(msg, domains=None, root_id=None):
    """生成一封回复的头部（§1.1、§1.5、§2）。

    参数
    ----
    msg:
        原邮件（映射形式的头部）。
    domains:
        发件域白名单；空/``None`` 表示不允许任何域。
    root_id:
        调用方确认过的会话根标识（可带或不带尖括号），用于 Message-ID
        根追踪，并在原邮件缺少可用 Message-ID 时作为 In-Reply-To 候选。

    返回
    ----
        头部字典，键为头部名。回复目标不可投递时抛出 :class:`RecipientNotAllowed`，
        绝不返回 ``To`` 为空或指向白名单外域的头部。

    回复默认不复制原文 ``Cc``（§1.4）；``Cc`` 只应由调用方在另行显式
    要求且所有收件人通过白名单时加入。
    """
    to = pick_recipient(msg, domains)
    if to is None:
        raise RecipientNotAllowed(
            "no deliverable reply target: Reply-To/From missing or outside "
            "allowed domains %r" % (domains,)
        )

    subject = emit_subject(_field(msg, "Subject", ""), reply=True)

    source_message_id = parse_message_id(_field(msg, "Message-ID"))
    if source_message_id:
        in_reply_to = format_references([source_message_id])
    elif root_id:
        # 调用方确认的会话根可能是去尖括号形式，format_references 会统一清洗包裹。
        in_reply_to = format_references([root_id])
    else:
        in_reply_to = ""

    # References = 原祖先链（经同一解析器清洗、去重、保留最后 20 个）+
    # 原文自身的 Message-ID；顺序从根到直接父（§1.5.2、§1.5.3）。
    chain = parse_message_ids(_field(msg, "References"))
    if source_message_id:
        chain.append(source_message_id)
    references = format_references(_dedupe(chain))

    message_id = emit_message_id(root_id if root_id else source_message_id)

    headers = {
        "To": to,
        "Subject": subject,
        "In-Reply-To": in_reply_to,
        "References": references,
        "Message-ID": message_id,
    }

    return {key: value for key, value in headers.items() if value}
