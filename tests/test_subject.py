"""主题前缀剥离与折叠用例。

口径对应 ``docs/threading.md`` §3（缺陷卡 C5–C7），包括 §3.5 多语言前缀附表。
"""

import pytest

from mailfold.thread.subject import fold, strip_prefixes


# §3.5 附表中的 ASCII 标记（大小写不敏感，仅对 ASCII 字母成立）。
ASCII_MARKERS = [
    "Re", "RE", "Fwd", "Fw", "Aw", "AW", "Sv", "SV", "Vs", "Antw",
    "Odp", "Odpowiedz", "Res", "Resp", "Rif", "R", "Tr", "Ynt",
]

# §3.5 附表中的非 ASCII 标记（按表中原形精确识别）。
UNICODE_MARKERS = [
    "回复", "回覆", "转发", "轉寄", "轉發", "答复",
    "返信", "転送", "회신", "전달",
    "Ответ", "Пересл", "Απ", "Πρθ",
    "رد", "تحويل", "השב", "הועבר",
]


def test_strip_single_re_prefix():
    # 原有直线用例：单个标准 Re: 前缀。
    assert strip_prefixes("Re: Lunch plans") == "Lunch plans"


@pytest.mark.parametrize("marker", ASCII_MARKERS)
def test_strip_every_ascii_table_marker(marker):
    assert strip_prefixes("%s: Body" % marker) == "Body"
    # ASCII 标记大小写不敏感：小写与混写同样识别。
    assert strip_prefixes("%s: Body" % marker.lower()) == "Body"


@pytest.mark.parametrize("marker", UNICODE_MARKERS)
def test_strip_every_unicode_table_marker(marker):
    assert strip_prefixes("%s: 主题内容" % marker) == "主题内容"


def test_prompt_cases_for_prefixes():
    # C5 / 用户点名的四个写法。
    assert strip_prefixes("re: Hello") == "Hello"
    assert strip_prefixes("AW: Project Plan") == "Project Plan"
    assert strip_prefixes("[外部] Project Plan") == "Project Plan"
    assert strip_prefixes("Ответ: Budget question") == "Budget question"


def test_strip_arbitrary_nested_layers_and_order():
    assert strip_prefixes("Re: RE: [list] 转发: Hello") == "Hello"
    assert strip_prefixes("Re: [list] Fwd: Re: Hello") == "Hello"
    assert strip_prefixes("[EXTERNAL] Fwd: [team] Re: Plan") == "Plan"


def test_whitespace_around_colon_is_allowed():
    assert strip_prefixes("Re : Hello") == "Hello"
    assert strip_prefixes("Re:\tHello") == "Hello"
    assert strip_prefixes("Re:   Hello") == "Hello"


def test_unclosed_list_tag_is_not_a_prefix():
    assert strip_prefixes("[外部 Hello") == "[外部 Hello"
    assert strip_prefixes("Re: [list") == "[list"


def test_prefix_only_stripped_at_string_start():
    # §3.3 第 6 条：正文中间的 Re: 不处理。
    assert strip_prefixes("Hello Re: world") == "Hello Re: world"


def test_all_prefixes_yields_empty_string():
    assert strip_prefixes("Re: Re: [list]") == ""
    assert fold("Re:") == ""


def test_fold_trims_after_stripping_double_space():
    # C6：剥前缀后必须 trim，Re: 后多个空格不能留下前导空白。
    assert fold("Re:  Hello") == fold("Hello") == "hello"
    assert fold("Re:   World") == "world"


def test_fold_only_folds_ascii_letters():
    # C7 / §3.4：非 ASCII 大小写保留，Ärger 与 ärger 不得撞键。
    assert fold("Ärger") == "Ärger"
    assert fold("ärger") == "ärger"
    assert fold("Ärger") != fold("ärger")
    # ASCII 大小写仍然折叠。
    assert fold("HELLO") == "hello"
    assert fold("Re: Re: Project Plan") == "project plan"


def test_fold_matches_doc_positive_example():
    # §3.4 正例：三种写法折叠结果逐字节相同。
    assert fold("Re: RE: [list] 转发: Hello") == fold("[外部] Hello") == fold("Hello")
