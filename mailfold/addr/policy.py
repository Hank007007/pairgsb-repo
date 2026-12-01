"""地址规范化与域策略。

所有地址在参与比较（参与者集合、Jaccard、白名单、去重）之前都必须经过本模块
归一化，口径见 ``docs/address-policy.md``：

* 剥离显示名与尖括号（§2.1，以最后一个完整 ``<...>`` 为地址本体）；
* 本地部分小写、去除外围引号、剥除 ``+tag``（§2.2）；
* 域先经标准库 ``encodings.idna`` 做 UTS46/IDNA 兼容编码再小写（§2.3）；
* 白名单为域的精确匹配，白名单项同样归一化（§3）。

规范化产出的是比较用键，不是投递地址；投递值保持原样（§5）。
无法得到合法 ``local@domain`` 时返回 ``None`` / ``False``，不抛异常（§2.4）。

对外接口：

``canonical_address(address)``
    把单个地址规范化为比较用键；无法规范化时返回 ``None``。

``allowed_sender_domain(address, domains)``
    判断地址的域是否落在白名单中。
"""

import re

__all__ = ["canonical_address", "allowed_sender_domain"]

_MAX_DOMAIN_LENGTH = 253
_MAX_LABEL_LENGTH = 63
_DOMAIN_LABEL_RE = re.compile(r"^[a-z0-9-]+$")
# 完整的尖括号对：内部不再含 < >（嵌套/未闭合的残片不构成完整地址本体）。
_BRACKETED_RE = re.compile(r"<([^<>]*)>")


def _normalize_domain(domain):
    """把域归一化为 ASCII 小写形式（§2.3、§3.1）；失败返回 ``None``。"""
    if domain is None:
        return None
    text = str(domain).strip()
    if not text:
        return None
    try:
        ascii_domain = text.encode("idna").decode("ascii")
    except (UnicodeError, ValueError, AttributeError):
        return None
    ascii_domain = ascii_domain.lower()
    if not ascii_domain or len(ascii_domain) > _MAX_DOMAIN_LENGTH:
        return None
    labels = ascii_domain.split(".")
    if any(not label or len(label) > _MAX_LABEL_LENGTH for label in labels):
        return None
    if not all(_DOMAIN_LABEL_RE.fullmatch(label) for label in labels):
        return None
    return ascii_domain


def _split_local_domain(address):
    """按 §2.1 从原文地址中取出 ``(local_raw, domain_raw)``。

    以最后一个完整的 ``<...>`` 作为地址本体（§2.1 第 3 条）；解析不出完整
    尖括号对时，把整串当作 ``local@domain`` 尝试。随后以最后一个 ``@``
    分隔本地部分与域。
    """
    text = str(address).strip()
    if not text:
        return None

    bracketed = _BRACKETED_RE.findall(text)
    body = bracketed[-1].strip() if bracketed else text
    local_raw, sep, domain_raw = body.rpartition("@")
    if not sep:
        return None
    return local_raw.strip(), domain_raw.strip()


def canonical_address(address):
    """把地址规范化为 ``local@domain`` 形式的比较键。

    参数
    ----
    address:
        原文地址，可能带显示名、尖括号、引号、``+tag`` 或 Unicode 域。

    返回
    ----
        规范化之后的键；输入为空或无法拆出合法本地部分/域时返回 ``None``。
    """
    if address is None:
        return None
    parts = _split_local_domain(address)
    if parts is None:
        return None
    local_raw, domain_raw = parts
    if not local_raw or not domain_raw:
        return None

    # 引号包裹的本地部分按去外围引号后的内容处理（§2.2 第 5 条），
    # 引号内的转义做保守反转义。
    if len(local_raw) >= 2 and local_raw[0] == '"' and local_raw[-1] == '"':
        local_raw = local_raw[1:-1].replace('\\"', '"').replace("\\\\", "\\")

    local = local_raw.lower().strip()
    if not local:
        return None

    # 剥除 +tag：+ 后存在非空基部分时才剥；``+tag@domain`` 这类空基部分
    # 保守处理为不剥（§2.2 第 4 条）。
    if "+" in local:
        base = local.split("+", 1)[0]
        if base:
            local = base

    domain = _normalize_domain(domain_raw)
    if domain is None:
        return None

    return "%s@%s" % (local, domain)


def allowed_sender_domain(address, domains):
    """判断 ``address`` 的域是否精确落在白名单 ``domains`` 中（§3）。

    候选地址与白名单项都先做域归一化；白名单为空、地址非法或域归一化失败
    都返回 ``False``。比较是精确匹配，不做后缀匹配。
    """
    if not address or not domains:
        return False

    allowed = set()
    for item in domains:
        normalized = _normalize_domain(item)
        if normalized is not None:
            allowed.add(normalized)
    if not allowed:
        return False

    canonical = canonical_address(address)
    if canonical is None:
        return False
    candidate_domain = canonical.rpartition("@")[2]
    return candidate_domain in allowed
