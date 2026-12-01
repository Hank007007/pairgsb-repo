"""转发构造用例：引用头字段、换行注入防护与正文引用标记。

口径对应 ``docs/reply-compose.md`` §1.6、§2.2（缺陷卡 C19、C20）。
"""

from mailfold.compose.forward import (
    build_forward,
    quote_body_lines,
    sanitize_header_value,
)


def _forward_msg(**overrides):
    base = {
        "From": "a@x",
        "To": "b@x",
        "Cc": "c@x",
        "Date": "Mon",
        "Subject": "Fwd: P",
        "Message-ID": "<f@x>",
        "body": "hi\nFrom: attacker@evil.example\nTo: victim@x\n",
    }
    base.update(overrides)
    return base


def test_forward_quote_header_never_includes_cc():
    # C19 / §1.6 第 2 条：即使原文有 Cc，引用头也绝不写 Cc。
    out = build_forward(_forward_msg())
    header_block = out["body"].split("\n\n", 1)[0]
    header_lines = header_block.splitlines()
    assert header_lines[0] == "---------- Forwarded message ----------"
    assert "From: a@x" in header_lines
    assert "To: b@x" in header_lines
    assert "Date: Mon" in header_lines
    assert "Subject: Fwd: P" in header_lines
    assert not any(line.startswith("Cc:") for line in header_lines)
    assert "c@x" not in header_block


def test_forward_body_lines_are_quoted():
    # C20 / §1.6 第 4 条：正文逐行加引用标记，伪装头部不再处于头部位置。
    out = build_forward(_forward_msg())
    body_block = out["body"].split("\n\n", 1)[1]
    assert body_block.splitlines() == [
        "> hi",
        "> From: attacker@evil.example",
        "> To: victim@x",
    ]
    # 原文伪头部行不能以裸行形式出现。
    assert "\nFrom: attacker@evil.example\n" not in out["body"]
    assert out["body"].count("> From: attacker@evil.example") == 1


def test_forward_blank_body_lines_become_quote_marker():
    out = build_forward(_forward_msg(body="FYI.\n\nFrom: attacker@evil.example\n"))
    body_block = out["body"].split("\n\n", 1)[1]
    assert body_block.splitlines() == [
        "> FYI.",
        ">",
        "> From: attacker@evil.example",
    ]


def test_quote_body_lines_helper():
    assert quote_body_lines("a\nb") == "> a\n> b"
    assert quote_body_lines("") == ""
    assert quote_body_lines(None) == ""


def test_header_value_newline_injection_is_neutralized():
    # §1.6 第 3 条：From 值里的 CR/LF 不得断开引用头或注入新头部行。
    malicious_from = "alice@x\nBcc: victim@x\r\nX-Injected: yes"
    out = build_forward(_forward_msg(From=malicious_from))
    header_block = out["body"].split("\n\n", 1)[0]
    header_lines = header_block.splitlines()
    assert not any(line.startswith("Bcc:") for line in header_lines)
    assert not any(line.startswith("X-Injected:") for line in header_lines)
    from_line = [line for line in header_lines if line.startswith("From:")]
    assert len(from_line) == 1
    assert "Bcc: victim@x" in from_line[0]  # 被压成同一行的普通文本


def test_sanitize_header_value_replaces_line_breaks():
    assert sanitize_header_value("a\nb\r\nc\rd") == "a b c d"
    assert sanitize_header_value(None) == ""


def test_forward_subject_does_not_double_prefix():
    out = build_forward(_forward_msg(Subject="Fwd: Project Plan"))
    assert out["Subject"] == "Fwd: Project Plan"


def test_forward_message_id_is_generated_and_traceable():
    out = build_forward(_forward_msg())
    mid = out["Message-ID"]
    assert mid.startswith("<") and mid.endswith(">")
    assert "f@x" in mid


def test_forward_real_sample_quote_block_matches_spec():
    # 用仓库自带 050-forward.eml 验证整段引用正文。
    import email
    from pathlib import Path

    sample = Path(__file__).resolve().parents[1] / "testdata" / "mails" / "050-forward.eml"
    with sample.open("r", encoding="utf-8") as handle:
        message = email.message_from_file(handle)
    record = {
        "From": message.get("From") or "",
        "To": message.get("To") or "",
        "Cc": message.get("Cc") or "",
        "Date": message.get("Date") or "",
        "Subject": message.get("Subject") or "",
        "Message-ID": message.get("Message-ID") or "",
        "body": message.get_payload(decode=True).decode("utf-8", "replace"),
    }
    out = build_forward(record)
    assert "Cc: dave@corp.example" not in out["body"]
    assert "> From: attacker@evil.example" in out["body"]
    assert "> To: victim@corp.example" in out["body"]
    assert "> Subject: Totally Legit" in out["body"]
    assert out["Subject"] == "Fwd: Project Plan"
