"""会话表与归并逻辑（``docs/threading.md`` §4）。

``assign_thread`` 按 §4.1 的优先级依次尝试：

1. References / In-Reply-To 标识命中已有消息；
2. 折叠主题命中已有会话索引；
3. 参与者集合 Jaccard 相似度 ≥ 0.6；
4. 新建会话，本邮件为根。

每次归入或新建后，按 §4.4 维护会话的消息列表、参与者集合与主题索引。
"""

from email.utils import getaddresses

from ..addr.policy import canonical_address
from .ids import parse_in_reply_to, parse_message_id, parse_message_ids
from .similarity import jaccard
from .subject import fold

__all__ = ["Thread", "assign_thread", "participant_keys"]


class Thread:
    """一条会话。

    属性
    ----
    root_id:
        根消息的标识（不含尖括号），可为 ``None``。
    subject:
        会话主题索引所用的折叠主题（最近一次非空折叠主题）。
    participants:
        参与者规范地址集合（``address-policy.md`` §2、§3 归一化并剥 ``+tag``）。
    messages:
        已归入本会话的消息标识列表（不含尖括号），根消息在首位。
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


def participant_keys(msg):
    """取一封邮件的参与者规范键集合：``From`` ∪ ``To`` ∪ ``Cc``（§4.2 第 1 条）。

    地址先按 :func:`canonical_address` 归一化（显示名剥离、``+tag`` 剥除、
    域 IDN 归一），无效地址丢弃；不读取 ``Reply-To``（它是回复目标候选，
    不是本封邮件的信封参与者）。
    """
    keys = set()
    for field_name in ("From", "To", "Cc"):
        raw = _field(msg, field_name)
        if not raw:
            continue
        for _display, addr in getaddresses([str(raw)]):
            if not addr:
                continue
            canonical = canonical_address(addr)
            if canonical:
                keys.add(canonical)
    return keys


def _ancestor_candidates(msg):
    """按匹配优先级返回祖先标识列表（§4.1 第 1 步）。

    References 的有效标识按原顺序解析，匹配时从最后一个（最直接的祖先）
    向前尝试；In-Reply-To 取第一个有效标识作为补充候选。解析器丢弃的
    畸形片段不参与匹配。
    """
    candidates = []

    references = _field(msg, "References")
    if references:
        for ident in reversed(parse_message_ids(references)):
            if ident not in candidates:
                candidates.append(ident)

    in_reply_to = _field(msg, "In-Reply-To")
    if in_reply_to:
        parent = parse_in_reply_to(in_reply_to)
        if parent and parent not in candidates:
            candidates.append(parent)

    return candidates


def _match_by_references(threads, msg):
    for ident in _ancestor_candidates(msg):
        for thread in threads:
            if ident in thread.messages:
                return thread
    return None


def _match_by_subject(threads, subject_key):
    if not subject_key:
        return None
    for thread in threads:
        if thread.subject == subject_key:
            return thread
    return None


def _match_by_participants(threads, keys):
    if not keys:
        return None
    best_thread = None
    best_score = -1.0
    for thread in threads:
        score = jaccard(keys, thread.participants)
        if score >= 0.6 and score > best_score:
            # 严格大于保证并列时保留最早创建的会话（threads 按创建顺序排列）。
            best_score = score
            best_thread = thread
    return best_thread


def assign_thread(threads, msg, domains=None):
    """把一封新邮件归入会话表。

    参数
    ----
    threads:
        已有会话列表；本函数可能向其追加新会话。
    msg:
        新邮件（映射形式的头部 + ``body``）。
    domains:
        发件域白名单；归并侧不使用，保留与调用方的兼容签名。

    返回
    ----
    归入或新建的 :class:`Thread`。
    """
    message_id = parse_message_id(_field(msg, "Message-ID"))
    subject_key = fold(_field(msg, "Subject", ""))
    keys = participant_keys(msg)

    target = _match_by_references(threads, msg)
    if target is None:
        target = _match_by_subject(threads, subject_key)
    if target is None:
        target = _match_by_participants(threads, keys)

    if target is None:
        target = Thread(
            root_id=message_id,
            subject=subject_key,
            participants=keys,
        )
        threads.append(target)
        return target

    if message_id and message_id not in target.messages:
        target.messages.append(message_id)
    target.participants.update(keys)
    if subject_key:
        target.subject = subject_key
    return target
