"""回复收件人的单条用例。"""

from mailfold.compose.reply import build_reply


def test_reply_recipient_is_from():
    msg = {
        "Message-ID": "<m1@example.com>",
        "From": "alice@example.com",
        "To": "bob@example.com",
        "Subject": "Status",
        "References": "<root@example.com>",
    }
    headers = build_reply(msg, domains=["example.com"], root_id="root@example.com")
    assert headers["To"] == "alice@example.com"
