"""Message-ID / References / In-Reply-To 解析与格式化用例。

口径对应 ``docs/threading.md`` §2、§2.3（缺陷卡 C1–C4、C21）。
"""

from mailfold.thread.ids import (
    format_references,
    parse_in_reply_to,
    parse_message_id,
    parse_message_ids,
)


def test_format_two_references_wraps_angle_brackets():
    # 规范 §2.3 正例：输入解析结果为 a@x、b@y 时必须补尖括号。
    assert format_references(["a@x", "b@y"]) == "<a@x> <b@y>"


def test_parse_trailing_unclosed_bracket_is_dropped():
    # C1 / §2.1 反例："<a> <b> <" 只有 a、b；末尾未配对的 < 整段丢弃。
    assert parse_message_ids("<a> <b> <") == ["a", "b"]


def test_parse_empty_angle_id_is_dropped():
    # C1 / §2.1 反例："<a><>" 只有 a；<> 是空标识。
    assert parse_message_ids("<a><>") == ["a"]


def test_parse_unclosed_second_ident_is_dropped():
    # §2.1 反例："<a> <b" 只有 a；<b 未闭合。
    assert parse_message_ids("<a> <b") == ["a"]


def test_parse_ignores_content_outside_brackets():
    assert parse_message_ids("(garbage) <one@x> bare-text <two@x> (note)") == [
        "one@x",
        "two@x",
    ]


def test_parse_strips_inner_whitespace():
    assert parse_message_ids("< a@x >\t< b@y >") == ["a@x", "b@y"]


def test_parse_accepts_tab_and_newline_separators():
    assert parse_message_ids("<a@x>\t<b@y>\n<c@z>") == ["a@x", "b@y", "c@z"]


def test_parse_keeps_last_20_of_30():
    # C2 / §2.1 第 7 条：超限丢弃最早的，保留 id10..id29。
    raw = " ".join("<id%d@x>" % index for index in range(30))
    got = parse_message_ids(raw)
    assert len(got) == 20
    assert got == ["id%d@x" % index for index in range(10, 30)]


def test_parse_25_keeps_id5_to_id24():
    raw = " ".join("<id%d@x>" % index for index in range(25))
    got = parse_message_ids(raw)
    assert got[0] == "id5@x"
    assert got[-1] == "id24@x"


def test_parse_limit_none_keeps_all():
    raw = " ".join("<id%d@x>" % index for index in range(25))
    assert len(parse_message_ids(raw, limit=None)) == 25


def test_parse_limit_zero_returns_empty():
    assert parse_message_ids("<a@x>", limit=0) == []


def test_parse_empty_and_none():
    assert parse_message_ids("") == []
    assert parse_message_ids(None) == []


def test_parse_in_reply_to_takes_first_valid():
    # C4 / §2.2：In-Reply-To 取第一个有效标识，而不是最后一个。
    assert parse_in_reply_to("(junk) <one@x> <two@x>") == "one@x"


def test_parse_in_reply_to_unaffected_by_limit():
    raw = " ".join("<id%d@x>" % index for index in range(25))
    assert parse_in_reply_to(raw) == "id0@x"


def test_parse_in_reply_to_without_valid_id_returns_none():
    assert parse_in_reply_to("(junk) bare text") is None
    assert parse_in_reply_to("<broken-mid") is None
    assert parse_in_reply_to("") is None
    assert parse_in_reply_to(None) is None


def test_parse_message_id_requires_single_complete_pair():
    assert parse_message_id("<root-0001@corp.example>") == "root-0001@corp.example"
    assert parse_message_id('  <m1@x>  ') == "m1@x"
    assert parse_message_id("root@x") is None  # 缺少尖括号
    assert parse_message_id(">a<") is None  # 顺序颠倒且不成对
    assert parse_message_id("<>") is None  # 空标识
    assert parse_message_id("<a@x> <b@y>") is None  # 不是单个标识
    assert parse_message_id("<broken") is None
    assert parse_message_id("") is None
    assert parse_message_id(None) is None


def test_format_wraps_bracketed_and_commented_items():
    # C3 / §2.3 第 2 条：注释与残片不进输出，带尖括号输入同样干净。
    assert format_references(["<a@x> (note)", "b@y"]) == "<a@x> <b@y>"
    assert format_references(["<a@x>", "<b@y>"]) == "<a@x> <b@y>"


def test_format_keeps_last_20_of_30_bare_ids():
    # C21 / §2.3 第 5 条：出站拼装同样保留最后 20 个。
    formatted = format_references(["id%d" % index for index in range(30)])
    tokens = formatted.split()
    assert len(tokens) == 20
    assert tokens[0] == "<id10>"
    assert tokens[-1] == "<id29>"


def test_format_output_round_trips_through_parser():
    ids = ["id%d@x" % index for index in range(25)]
    formatted = format_references(ids)
    assert parse_message_ids(formatted) == ids[-20:]


def test_format_is_idempotent_for_same_list():
    ids = ["a@x", "b@y", "c@z"]
    assert format_references(ids) == format_references(ids)
    once = format_references(ids)
    assert format_references(parse_message_ids(once)) == once


def test_format_empty_list():
    assert format_references([]) == ""
    assert format_references([None, "", "<>"]) == ""


def test_parse_and_format_share_same_validity_rules():
    # §5：两侧口径必须一致——解析器丢弃的残片绝不能出现在格式化输出里。
    raw = "<root@x> <broken"
    parsed = parse_message_ids(raw)
    assert parsed == ["root@x"]
    assert format_references(parsed) == "<root@x>"
