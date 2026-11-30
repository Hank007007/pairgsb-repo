"""会话归并的四条直线用例。"""

from mailfold.thread.group import assign_thread


def _record(**kwargs):
    base = {
        "Message-ID": "",
        "In-Reply-To": "",
        "References": "",
        "Subject": "",
        "From": "",
        "To": "",
        "Cc": "",
        "body": "",
    }
    base.update(kwargs)
    return base


def test_in_reply_to_joins_existing_thread():
    threads = []
    root = _record(**{
        "Message-ID": "<root@example.com>",
        "Subject": "Quarterly report",
        "From": "alice@example.com",
        "To": "bob@example.com",
    })
    first = assign_thread(threads, root)

    reply = _record(**{
        "Message-ID": "<reply@example.com>",
        "In-Reply-To": "<root@example.com>",
        "References": "<root@example.com>",
        "Subject": "Re: Quarterly report",
        "From": "bob@example.com",
        "To": "alice@example.com",
    })
    second = assign_thread(threads, reply)

    assert first is second
    assert len(threads) == 1
