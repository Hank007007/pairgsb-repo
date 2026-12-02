from sparqseal.literal import encode_value, escape_literal


def test_escape_keeps_plain_text():
    assert escape_literal("widget") == "widget"


def test_escape_handles_double_quote():
    assert escape_literal('a "quoted" name') == 'a \\"quoted\\" name'


def test_encode_wraps_in_double_quotes():
    assert encode_value("alpha") == '"alpha"'
    assert encode_value(42) == '"42"'
