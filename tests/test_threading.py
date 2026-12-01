"""会话归并用例：标识命中、主题命中、参与者 Jaccard 与副作用。

口径对应 ``docs/threading.md`` §4（缺陷卡 C8、C9），并对
``testdata/mails/`` 七封样本做端到端校验。
"""

import email
from pathlib import Path

import pytest

from mailfold.thread.group import Thread, assign_thread, participant_keys
from mailfold.thread.similarity import jaccard


def _record(**kwargs):
    base = {
        "Message-ID": "",
        "In-Reply-To": "",
        "References": "",
        "Subject": "",
        "From": "",
        "To": "",
        "Cc": "",
        "Reply-To": "",
        "Date": "",
        "body": "",
    }
    base.update(kwargs)
    return base


def test_in_reply_to_joins_existing_thread():
    # 原有直线用例。
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<root@example.com>",
        "Subject": "Quarterly report",
        "From": "alice@example.com",
        "To": "bob@example.com",
    }))

    reply = assign_thread(threads, _record(**{
        "Message-ID": "<reply@example.com>",
        "In-Reply-To": "<root@example.com>",
        "References": "<root@example.com>",
        "Subject": "Re: Quarterly report",
        "From": "bob@example.com",
        "To": "alice@example.com",
    }))

    assert reply is root
    assert len(threads) == 1


def test_garbage_references_starting_with_root_still_joins():
    # C9 / 用户点名的 070 场景：References 开头是 root-0001，尾部 <broken 未闭合。
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<root-0001@corp.example>",
        "Subject": "Project Plan",
        "From": "alice@corp.example",
        "To": "bob@corp.example",
    }))
    garbage = assign_thread(threads, _record(**{
        "Message-ID": "<reply-0007@corp.example>",
        "In-Reply-To": "<broken-mid",
        "References": "<root-0001@corp.example> <broken-mid",
        "Subject": "Budget question",
        "From": "carol@partner.example",
        "To": "alice@corp.example",
    }))

    assert garbage is root
    assert len(threads) == 1
    assert garbage.root_id == "root-0001@corp.example"
    assert "reply-0007@corp.example" in garbage.messages


def test_in_reply_to_only_without_references_joins():
    # 用户点名：只带 In-Reply-To、没有 References 的回复不得另起一串。
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<root@x>",
        "Subject": "Lunch",
        "From": "alice@x",
        "To": "bob@x",
    }))
    reply = assign_thread(threads, _record(**{
        "Message-ID": "<r2@x>",
        "In-Reply-To": "<root@x>",
        "Subject": "Re: Lunch",
        "From": "bob@x",
        "To": "alice@x",
    }))
    assert reply is root
    assert len(threads) == 1


def test_same_participants_different_subject_join_by_jaccard():
    # C8 / §4.2：References 与 Subject 都落空时按参与者相似度归并。
    threads = []
    first = assign_thread(threads, _record(**{
        "Message-ID": "<a@x>",
        "Subject": "Lunch",
        "From": "alice@x",
        "To": "bob@x",
    }))
    second = assign_thread(threads, _record(**{
        "Message-ID": "<b@x>",
        "Subject": "Budget",
        "From": "alice@x",
        "To": "bob@x",
    }))

    assert second is first
    assert len(threads) == 1
    assert sorted(first.participants) == ["alice@x", "bob@x"]


def test_participants_are_canonicalized_and_accumulated():
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<r@x>",
        "Subject": "Plan",
        "From": 'Erin <Erin+news@Corp.Example>',
        "To": '"Bob" <bob@corp.example>',
        "Cc": "dave@corp.example, partner@外部.example",
    }))
    assert root.participants == {
        "erin@corp.example",
        "bob@corp.example",
        "dave@corp.example",
        "partner@xn--7rsy21k.example",
    }

    reply = assign_thread(threads, _record(**{
        "Message-ID": "<p@x>",
        "In-Reply-To": "<r@x>",
        "Subject": "Re: Plan",
        "From": "carol@partner.example",
        "To": "alice@corp.example",
    }))
    assert reply is root
    assert "carol@partner.example" in root.participants
    assert "alice@corp.example" in root.participants


def test_reply_to_header_is_not_a_participant():
    keys = participant_keys(_record(**{"Reply-To": "Mallory <mallory@evil.example>"}))
    assert keys == set()


def test_low_similarity_creates_new_thread():
    threads = []
    assign_thread(threads, _record(**{
        "Message-ID": "<r@x>",
        "Subject": "Root topic",
        "From": "a@x",
        "To": "b@x, c@x",
        "Cc": "d@x, e@x",
    }))
    # 新邮件参与者 {a,b} 与会话集合 {a,b,c,d,e} 的 Jaccard = 2/5 = 0.4 < 0.6。
    new = assign_thread(threads, _record(**{
        "Message-ID": "<n@x>",
        "Subject": "Totally different",
        "From": "a@x",
        "To": "b@x",
    }))
    assert len(threads) == 2
    assert new is threads[1]


def test_jaccard_threshold_boundary_merges_at_0_6():
    threads = []
    assign_thread(threads, _record(**{
        "Message-ID": "<r@x>",
        "Subject": "Root topic",
        "From": "a@x",
        "To": "b@x, c@x",
        "Cc": "d@x, e@x",
    }))
    # {a,b,c} 与 {a,b,c,d,e} 的 Jaccard = 3/5 = 0.6，门槛为 >= 0.6。
    merged = assign_thread(threads, _record(**{
        "Message-ID": "<n@x>",
        "Subject": "Another topic",
        "From": "a@x",
        "To": "b@x, c@x",
    }))
    assert len(threads) == 1
    assert merged is threads[0]


def test_similarity_tie_keeps_earliest_thread():
    first_thread = Thread(
        root_id="t1@x",
        subject="s1",
        participants={"a@x", "b@x", "c@x", "d@x", "e@x"},
    )
    second_thread = Thread(
        root_id="t2@x",
        subject="s2",
        participants={"a@x", "b@x", "c@x", "f@x", "g@x"},
    )
    threads = [first_thread, second_thread]
    result = assign_thread(threads, _record(**{
        "Message-ID": "<n@x>",
        "Subject": "new subject",
        "From": "a@x",
        "To": "b@x, c@x",
    }))
    assert result is first_thread


def test_subject_match_joins_even_when_participants_differ():
    # §4.1 优先级：主题命中先于参与者相似度；主题相同即归同串。
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<r@x>",
        "Subject": "Project Plan",
        "From": "alice@corp.example",
        "To": "bob@corp.example",
    }))
    reply = assign_thread(threads, _record(**{
        "Message-ID": "<p@x>",
        "Subject": "[外部] Re: 转发: Project Plan",
        "From": "carol@nowhere.example",
    }))
    assert reply is root
    assert "carol@nowhere.example" in root.participants


def test_empty_folded_subject_does_not_match_by_subject():
    threads = []
    assign_thread(threads, _record(**{
        "Message-ID": "<r@x>",
        "Subject": "Project Plan",
        "From": "a@x",
        "To": "b@x",
    }))
    new = assign_thread(threads, _record(**{
        "Message-ID": "<n@x>",
        "Subject": "Re: Re: [list]",
        "From": "z@y",
        "To": "w@y",
    }))
    assert len(threads) == 2
    assert new is threads[1]


def test_merge_updates_subject_index_per_section_4_4():
    threads = []
    root = assign_thread(threads, _record(**{
        "Message-ID": "<root@x>",
        "Subject": "Project Plan",
    }))
    merged = assign_thread(threads, _record(**{
        "Message-ID": "<m@x>",
        "References": "<root@x> <broken",
        "Subject": "Budget question",
    }))
    assert merged is root
    assert root.subject == "budget question"


def test_assign_never_raises_on_malformed_headers():
    threads = []
    result = assign_thread(threads, _record(**{
        "Message-ID": "<broken",
        "In-Reply-To": "???",
        "References": "<a> <",
        "Subject": None,
        "From": "not-an-address",
        "To": None,
        "Cc": "",
    }))
    assert result is threads[0]
    assert result.root_id is None
    assert result.participants == set()


def test_jaccard_helper_basics():
    assert jaccard({"a", "b"}, {"a", "b"}) == 1.0
    assert jaccard({"a", "b"}, {"a", "c"}) == pytest.approx(1 / 3)
    assert jaccard(set(), {"a"}) == 0.0
    assert jaccard({"a"}, set()) == 0.0


MAIL_DIR = Path(__file__).resolve().parents[1] / "testdata" / "mails"


def _sample_records():
    records = []
    for path in sorted(MAIL_DIR.glob("*.eml")):
        with path.open("r", encoding="utf-8") as handle:
            message = email.message_from_file(handle)
        records.append({
            name: (message.get(name) or "")
            for name in (
                "Message-ID", "In-Reply-To", "References", "Subject",
                "From", "To", "Cc", "Reply-To", "Date",
            )
        })
    return records


def test_seven_samples_all_group_into_root_thread():
    # 端到端：demo/run.py 的同一批样本按文件名顺序归并。
    threads = []
    results = [assign_thread(threads, record) for record in _sample_records()]

    assert len(threads) == 1
    thread = threads[0]
    assert thread.root_id == "root-0001@corp.example"
    assert thread.messages == [
        "root-0001@corp.example",
        "reply-0002@corp.example",
        "reply-0003@corp.example",
        "reply-0004@corp.example",
        "fwd-0005@corp.example",
        "reply-0006@corp.example",
        "reply-0007@corp.example",
    ]
    assert all(result is thread for result in results)
    assert thread.participants == {
        "alice@corp.example",
        "bob@corp.example",
        "carol@corp.example",
        "dave@corp.example",
        "partner@xn--7rsy21k.example",
        "erin@corp.example",
        "carol@partner.example",
    }
    # 伪造的外部 Reply-To 不得进入参与者集合。
    assert "mallory@evil.example" not in thread.participants
