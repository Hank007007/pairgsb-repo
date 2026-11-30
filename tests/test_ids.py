"""References 格式化的单条用例。"""

from mailfold.thread.ids import format_references


def test_format_two_references():
    assert format_references(["a@x", "b@y"]) == "a@x b@y"
