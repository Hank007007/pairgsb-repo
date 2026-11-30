"""主题归一化：剥前缀与折叠。"""

__all__ = ["strip_prefixes", "fold"]

_PREFIXES = ("Re: ", "Fwd: ")


def strip_prefixes(subject):
    """剥掉主题开头的回复/转发前缀，返回剩余部分。"""
    text = subject or ""
    while True:
        for prefix in _PREFIXES:
            if text.startswith(prefix):
                text = text[len(prefix):]
                break
        else:
            break
    return text


def fold(subject):
    """把主题归一化成用于比较的折叠形式。"""
    text = (subject or "").strip()
    return strip_prefixes(text).lower()
