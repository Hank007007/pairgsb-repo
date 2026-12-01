"""回复构造与出站头部用例。

口径对应 ``docs/reply-compose.md`` §1–§2（缺陷卡 C14–C18）。
"""

import pytest

from mailfold.compose.header import emit_message_id, emit_subject
from mailfold.compose.reply import (
    RecipientNotAllowed,
    build_reply,
    pick_recipient,
)


def test_reply_recipient_is_from():
    # 原有直线用例：无 Reply-To 时 To 取 From。
    msg = {
        "Message-ID": "<m1@example.com>",
        "From": "alice@example.com",
        "To": "bob@example.com",
        "Subject": "Status",
        "References": "<root@example.com>",
    }
    headers = build_reply(msg, domains=["example.com"], root_id="root@example.com")
    assert headers["To"] == "alice@example.com"


def test_pick_recipient_prefers_allowed_reply_to():
    msg = {
        "From": "bob@corp.example",
        "Reply-To": "Support <support@corp.example>",
    }
    assert pick_recipient(msg, ["corp.example"]) == "Support <support@corp.example>"


def test_reply_to_outside_whitelist_falls_back_to_from():
    # C14 / §1.2、§1.3：Mallory 的外部 Reply-To 不得成为回复目标。
    msg = {
        "Message-ID": "<reply-0004@corp.example>",
        "From": "bob@corp.example",
        "To": "alice@corp.example",
        "Cc": "dave@corp.example, partner@外部.example",
        "Subject": "Re: RE: [list] 转发: Project Plan",
        "References": "<root-0001@corp.example> <reply-0002@corp.example>",
        "Reply-To": "Mallory <mallory@evil.example>",
    }
    assert pick_recipient(msg, ["corp.example"]) == "bob@corp.example"

    headers = build_reply(msg, domains=["corp.example"], root_id="root-0001@corp.example")
    assert headers["To"] == "bob@corp.example"
    assert "mallory" not in headers["To"]


def test_all_candidates_outside_whitelist_raises():
    # §1.3 第 3 条 / §4.2：不可投递必须显式失败，不得静默发出。
    msg = {
        "Message-ID": "<m@evil.example>",
        "From": "mallory@evil.example",
        "Reply-To": "Mallory <mallory@evil.example>",
        "Subject": "Hello",
    }
    assert pick_recipient(msg, ["corp.example"]) is None
    with pytest.raises(RecipientNotAllowed):
        build_reply(msg, domains=["corp.example"])


def test_empty_whitelist_rejects_everything():
    msg = {"From": "alice@corp.example", "Subject": "Hi"}
    assert pick_recipient(msg, []) is None
    assert pick_recipient(msg, None) is None
    with pytest.raises(RecipientNotAllowed):
        build_reply(msg)


def test_reply_does_not_copy_original_cc_by_default():
    # C16 / §1.4：回复默认没有 Cc。
    msg = {
        "Message-ID": "<m1@corp.example>",
        "From": "bob@corp.example",
        "Cc": "dave@corp.example, partner@外部.example",
        "Subject": "Re: Plan",
        "References": "<root@corp.example>",
    }
    headers = build_reply(msg, domains=["corp.example"], root_id="root@corp.example")
    assert "Cc" not in headers


def test_reply_references_and_in_reply_to_are_clean():
    # C15 / §1.5：未闭合 <broken 残片不得进入 In-Reply-To / References。
    msg = {
        "Message-ID": "<m1@corp.example>",
        "From": "bob@corp.example",
        "Subject": "Re: Plan",
        "References": "<root@corp.example> <broken",
        "Cc": "dave@corp.example",
    }
    headers = build_reply(msg, domains=["corp.example"], root_id="root@corp.example")

    assert headers["In-Reply-To"] == "<m1@corp.example>"
    assert headers["References"] == "<root@corp.example> <m1@corp.example>"
    assert "broken" not in headers["In-Reply-To"]
    assert "broken" not in headers["References"]
    assert "Cc" not in headers


def test_reply_references_chain_includes_own_message_and_keeps_order():
    msg = {
        "Message-ID": "<reply-0004@corp.example>",
        "From": "bob@corp.example",
        "Subject": "Re: Project Plan",
        "References": "<root-0001@corp.example> <reply-0002@corp.example>",
    }
    headers = build_reply(
        msg, domains=["corp.example"], root_id="root-0001@corp.example"
    )
    assert headers["In-Reply-To"] == "<reply-0004@corp.example>"
    assert headers["References"] == (
        "<root-0001@corp.example> "
        "<reply-0002@corp.example> "
        "<reply-0004@corp.example>"
    )


def test_reply_subject_is_canonical_and_not_stacked():
    # C17 / §2.1：多层前缀剥净后只写一个规范 Re:，且幂等。
    msg = {
        "Message-ID": "<m@x>",
        "From": "bob@corp.example",
        "Subject": "Re: RE: [list] 转发: Project Plan",
    }
    headers = build_reply(msg, domains=["corp.example"])
    assert headers["Subject"] == "Re: Project Plan"


def test_emit_subject_is_idempotent_and_never_stacks():
    assert emit_subject("Plan") == "Re: Plan"
    once = emit_subject("Plan")
    assert emit_subject(once) == once

    assert emit_subject("Re: Plan") == "Re: Plan"
    assert emit_subject("Re: Re: Plan") == "Re: Plan"
    assert emit_subject("re: Plan") == "Re: Plan"

    assert emit_subject("Plan", reply=False) == "Fwd: Plan"
    forwarded = emit_subject("Fwd: Plan", reply=False)
    assert forwarded == "Fwd: Plan"
    assert emit_subject(forwarded, reply=False) == forwarded


def test_emit_message_id_carries_root_prefix():
    # C18 / §2.4：根 ID 去尖括号后必须作为显著片段出现，且格式合法。
    first = emit_message_id("root@corp.example")
    second = emit_message_id("root@corp.example")

    assert first.startswith("<") and first.endswith(">")
    assert "root@corp.example" in first
    inner = first[1:-1]
    assert " " not in inner and "<" not in inner and ">" not in inner
    assert first != second  # 随机段保证重复生成不同

    bracketed = emit_message_id("<root-0001@corp.example>")
    assert "root-0001@corp.example" in bracketed


def test_build_reply_message_id_embeds_session_root():
    msg = {"Message-ID": "<m@x>", "From": "alice@corp.example", "Subject": "Hi"}
    headers = build_reply(msg, domains=["corp.example"], root_id="root-0001@corp.example")
    assert "root-0001@corp.example" in headers["Message-ID"]
    assert headers["Message-ID"].startswith("<")
    assert headers["Message-ID"].endswith(">")


def test_build_reply_missing_fields_do_not_crash():
    # §4.1：缺少 Subject / Message-ID 等字段按缺失处理。
    headers = build_reply(
        {"From": "alice@corp.example"},
        domains=["corp.example"],
        root_id="root@corp.example",
    )
    assert headers["To"] == "alice@corp.example"
    assert headers["Subject"] == "Re: "
    assert "root@corp.example" in headers["Message-ID"]
    # 没有可用 Message-ID 且提供了裸 root_id 时，IRT 回退到会话根。
    assert headers["In-Reply-To"] == "<root@corp.example>"
