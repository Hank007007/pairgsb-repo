"""mailfold 演示脚本。

读取 ``testdata/mails/`` 下的邮件样本，依次演示：

1. 收信侧的会话归并；
2. 出站侧的回复头部生成；
3. 出站侧的转发正文引用头。

用法::

    python demo/run.py
    python demo/run.py testdata/mails
"""

import os
import sys
from email import message_from_string
from email.utils import getaddresses

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(HERE)
if ROOT not in sys.path:
    sys.path.insert(0, ROOT)

try:
    sys.stdout.reconfigure(encoding="utf-8", errors="replace")
except (AttributeError, ValueError):
    pass

from mailfold.compose.forward import build_forward
from mailfold.compose.reply import build_reply
from mailfold.thread.group import assign_thread


def _read_sample(path):
    with open(path, "r", encoding="utf-8") as handle:
        return message_from_string(handle.read())


def _header(msg, name):
    value = msg.get(name)
    return "" if value is None else str(value)


def _as_record(msg):
    record = {
        "Message-ID": _header(msg, "Message-ID"),
        "In-Reply-To": _header(msg, "In-Reply-To"),
        "References": _header(msg, "References"),
        "Subject": _header(msg, "Subject"),
        "From": _header(msg, "From"),
        "To": _header(msg, "To"),
        "Cc": _header(msg, "Cc"),
        "Reply-To": _header(msg, "Reply-To"),
        "Date": _header(msg, "Date"),
        "body": msg.get_payload(decode=True).decode("utf-8", "replace")
        if msg.is_multipart() is False and msg.get_payload(decode=True)
        else str(msg.get_payload()),
    }
    return record


def _addresses(record):
    found = []
    for field in ("From", "To", "Cc"):
        for _name, addr in getaddresses([record.get(field, "")]):
            if addr:
                found.append(addr)
    return found


def _pick(paths, preferred):
    """优先取指定文件名的样本，找不到时退回最后一个样本。"""
    for path in paths:
        if os.path.basename(path) == preferred:
            return path
    return paths[-1]


def main(argv=None):
    argv = list(sys.argv[1:] if argv is None else argv)
    base = argv[0] if argv else os.path.join(ROOT, "testdata", "mails")
    if not os.path.isdir(base):
        print("no sample directory: %s" % base)
        return 2

    paths = sorted(
        os.path.join(base, name)
        for name in os.listdir(base)
        if name.endswith(".eml")
    )

    threads = []
    print("== threading ==")
    for path in paths:
        msg = _read_sample(path)
        record = _as_record(msg)
        thread = assign_thread(threads, record)
        print(
            "%s -> thread(root=%s, subject=%r)"
            % (
                os.path.basename(path),
                thread.root_id,
                thread.subject,
            )
        )

    print()
    print("== threads ==")
    for index, thread in enumerate(threads, start=1):
        print(
            "thread %d: root=%s messages=%s"
            % (index, thread.root_id, ",".join(m for m in thread.messages if m))
        )

    if not paths:
        return 0

    print()
    print("== reply headers ==")
    reply_source = _pick(paths, "040-replyto-external.eml")
    last = _as_record(_read_sample(reply_source))
    headers = build_reply(last, domains=["corp.example"], root_id="root-0001@corp.example")
    for key, value in headers.items():
        print("%s: %s" % (key, value))

    print()
    print("== forward body ==")
    forward_source = _pick(paths, "050-forward.eml")
    forwarded = build_forward(_as_record(_read_sample(forward_source)))
    for key in ("To", "Subject", "Message-ID"):
        print("%s: %s" % (key, forwarded.get(key)))
    print()
    print(forwarded.get("body", ""))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
