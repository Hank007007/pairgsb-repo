"""IRI 编码。"""


def build_iri(value: str) -> str:
    """把给定文本包进尖括号，形成 IRI 引用。"""
    return "<" + value + ">"


def encode(value: str) -> str:
    """编码一个绝对 IRI。"""
    return build_iri(value)
