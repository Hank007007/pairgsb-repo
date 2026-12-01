"""会话归并相关的数据结构与算法。"""

from .group import Thread, assign_thread, participant_keys
from .ids import (
    format_references,
    parse_in_reply_to,
    parse_message_id,
    parse_message_ids,
)
from .similarity import jaccard
from .subject import fold, strip_prefixes

__all__ = [
    "Thread",
    "assign_thread",
    "participant_keys",
    "format_references",
    "parse_in_reply_to",
    "parse_message_id",
    "parse_message_ids",
    "jaccard",
    "fold",
    "strip_prefixes",
]
