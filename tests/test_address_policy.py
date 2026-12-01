"""地址规范化与域白名单用例。

口径对应 ``docs/address-policy.md``（缺陷卡 C10–C13）。
"""

import pytest

from mailfold.addr.policy import allowed_sender_domain, canonical_address


def test_strip_display_name_and_angle_brackets():
    # C11 / §2.1：显示名（含引号）不参与比较。
    assert canonical_address('"Alice" <alice@example.com>') == "alice@example.com"
    assert canonical_address("Alice <alice@example.com>") == "alice@example.com"
    assert canonical_address("<alice@example.com>") == "alice@example.com"


def test_last_complete_bracket_pair_wins():
    assert (
        canonical_address('"Odd <Name" <alice@example.com>')
        == "alice@example.com"
    )


def test_strip_plus_tag_for_comparison_keys():
    # C10 / §2.2 第 4 条：+tag 在参与者比较中忽略。
    assert canonical_address("alice+news@example.com") == "alice@example.com"
    assert canonical_address("alice+news@example.com") == canonical_address(
        "alice@example.com"
    )
    assert canonical_address("Erin <Erin+news@Corp.Example>") == "erin@corp.example"


def test_empty_base_with_tag_is_not_stripped():
    # 保守处理：+tag@example.com 的本地基部分为空，不剥 tag。
    assert canonical_address("+tag@example.com") == "+tag@example.com"


def test_local_and_domain_case_insensitive():
    assert canonical_address("Alice@Example.COM") == "alice@example.com"


def test_quoted_local_part():
    assert canonical_address('"alice"@example.com') == "alice@example.com"


def test_idn_domain_normalizes_to_punycode():
    # C12 / §2.3：UTS46/IDNA 归一后 Unicode 域与 xn-- 形式同键。
    assert canonical_address("a@bücher.example") == "a@xn--bcher-kva.example"
    assert canonical_address("a@xn--bcher-kva.example") == "a@xn--bcher-kva.example"
    assert canonical_address("a@bücher.example") == canonical_address(
        "a@xn--bcher-kva.example"
    )


def test_fullwidth_domain_is_normalized():
    # §1 目标中的全角变体。
    assert canonical_address("alice@ｅxample.com") == "alice@example.com"


def test_invalid_addresses_return_none():
    assert canonical_address("") is None
    assert canonical_address(None) is None
    assert canonical_address("not-an-address") is None
    assert canonical_address("a@") is None
    assert canonical_address("@example.com") is None


def test_allowed_sender_domain_normalizes_candidate_and_whitelist():
    # C13 / §3：显示名、大小写、IDN 都不能干扰白名单判定。
    assert allowed_sender_domain("Alice <alice@Corp.Example>", ["corp.example"]) is True
    assert allowed_sender_domain("Alice <alice@corp.example>", ["CORP.EXAMPLE"]) is True
    assert allowed_sender_domain("a@bücher.example", ["bücher.example"]) is True
    assert allowed_sender_domain("a@xn--bcher-kva.example", ["xn--bcher-kva.example"]) is True


def test_whitelist_is_exact_match_not_suffix():
    # §3 第 2 条：example.com 不匹配 notexample.com / sub.example.com。
    assert allowed_sender_domain("a@notexample.com", ["example.com"]) is False
    assert allowed_sender_domain("a@sub.example.com", ["example.com"]) is False
    assert allowed_sender_domain("a@example.com", ["example.com"]) is True


def test_empty_whitelist_allows_nothing():
    # §3 第 3 条 / reply-compose §1.3。
    assert allowed_sender_domain("alice@corp.example", []) is False
    assert allowed_sender_domain("alice@corp.example", None) is False


def test_allowed_rejects_invalid_candidate():
    assert allowed_sender_domain("not-an-address", ["corp.example"]) is False
    assert allowed_sender_domain("", ["corp.example"]) is False
    assert allowed_sender_domain(None, ["corp.example"]) is False


@pytest.mark.parametrize(
    "address",
    [
        "Mallory <mallory@evil.example>",
        "mallory@evil.example",
        "partner@外部.example",
    ],
)
def test_external_domains_not_allowed_by_corp_whitelist(address):
    assert allowed_sender_domain(address, ["corp.example"]) is False
