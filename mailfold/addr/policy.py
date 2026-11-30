"""地址规范化与域策略。

对外接口：

``canonical_address(address)``
    把单个地址规范化为用于比较的键；无法规范化时返回 ``None``。

``allowed_sender_domain(address, domains)``
    判断地址的域是否落在白名单中。
"""

__all__ = ["canonical_address", "allowed_sender_domain"]


def canonical_address(address):
    """把地址规范化为 ``local@domain`` 形式。

    参数
    ----
    address:
        原文地址，可能带显示名、尖括号、引号。

    返回
    ----
    规范化之后键；输入为空或无法拆出本地部分/域时返回 ``None``。
    """
    if not address:
        return None
    text = str(address).strip()
    if not text:
        return None
    local, sep, domain = text.rpartition("@")
    if not sep:
        return None
    local = local.lower()
    domain = domain.lower()
    if not local or not domain:
        return None
    return "%s@%s" % (local, domain)


def allowed_sender_domain(address, domains):
    """判断 ``address`` 的域是否在 ``domains`` 中。

    参数
    ----
    address:
        候选地址。
    domains:
        允许的域集合；空集合表示不允任何域。

    返回
    ----
    命中返回 ``True``，否则 ``False``。
    """
    allowed = list(domains or [])
    if not allowed or not address:
        return False
    text = str(address).strip()
    _, _, domain = text.rpartition("@")
    return domain in allowed
