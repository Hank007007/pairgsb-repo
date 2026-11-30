"""参与者集合的相似度计算。"""

__all__ = ["jaccard"]


def jaccard(left, right):
    """计算两个集合的 Jaccard 相似度。

    返回 ``|A ∩ B| / |A ∪ B|``；任一集合为空时返回 ``0.0``。
    """
    a = set(left)
    b = set(right)
    if not a or not b:
        return 0.0
    union = a | b
    if not union:
        return 0.0
    return len(a & b) / len(union)
