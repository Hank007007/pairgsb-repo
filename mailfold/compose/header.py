"""出站头部生成：Subject 与 Message-ID。

口径见 ``docs/reply-compose.md`` §2：

* :func:`emit_subject` 复用收信侧的 :func:`mailfold.thread.subject.strip_prefixes`
  剥掉任意已有前缀层，再统一前置规范前缀 ``Re: `` / ``Fwd: ``，
  因此对同一输入任意次调用结果字节相同，不会叠加 ``Re: Re:``；
* :func:`emit_message_id` 由服务生成随机段，并把会话根 ID（去尖括号）
  作为显著前缀编入，便于按根聚合追踪。
"""

import re
import secrets

from ..thread.ids import parse_message_id
from ..thread.subject import strip_prefixes

__all__ = ["emit_subject", "emit_message_id"]


def emit_subject(subject, reply=True):
    """根据原文主题生成回复或转发的 ``Subject`` 值（§2.1、§2.2、§2.3）。

    先按 threading.md §3.3 剥掉所有已有前缀层（含多语言标记与方括号标签），
    保留主题主体的原始大小写与内部空白，再前置统一的规范前缀。
    输出对重复调用幂等：再次调用时剥掉的正是本函数写入的前缀。

    参数
    ----
    subject:
        原文主题；``None`` 或空串按缺失处理。
    reply:
        ``True`` 生成回复主题（``Re: ``），``False`` 生成转发主题（``Fwd: ``）。
    """
    text = "" if subject is None else str(subject)
    core = strip_prefixes(text)
    prefix = "Re: " if reply else "Fwd: "
    return prefix + core


def _root_fragment(root_id):
    """把调用方确认的会话根 ID 清洗成可编入 Message-ID 的片段。"""
    if root_id is None:
        return None
    cleaned = parse_message_id(root_id)
    if cleaned is None:
        cleaned = str(root_id).strip().strip("<>").strip()
    if not cleaned:
        return None
    # 出站 Message-ID 除最外层包裹外不得含空白、<、>（§2.4 第 2 条）。
    cleaned = re.sub(r"\s+", "", cleaned).replace("<", "").replace(">", "")
    return cleaned or None


def emit_message_id(root_id=None):
    """生成一个带会话根追踪前缀的 ``Message-ID`` 值（§2.4）。

    返回值以一对 ``<`` ``>`` 包裹；给定 ``root_id`` 时，其去尖括号形式
    作为结果的前缀片段出现，后接随机段保证同一原邮件重复生成时结果不同。
    不含空白或额外尖括号。
    """
    token = secrets.token_hex(12)
    root_fragment = _root_fragment(root_id)
    if root_fragment:
        local_part = "%s.%s" % (root_fragment, token)
    else:
        local_part = token
    return "<%s@mailfold.local>" % local_part
