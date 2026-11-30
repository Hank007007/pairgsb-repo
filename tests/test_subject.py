"""主题前缀剥离的单条用例。"""

from mailfold.thread.subject import strip_prefixes


def test_strip_single_re_prefix():
    assert strip_prefixes("Re: Lunch plans") == "Lunch plans"
