"""编译层错误类型。"""


class CompileError(ValueError):
    """条件无法被安全地编译为查询。"""
