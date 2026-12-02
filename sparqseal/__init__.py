"""sparqseal — 资产图谱查询编译层。"""

from sparqseal.compile import DEFAULT_DATASET, QUERY_BYTE_BUDGET, Filter, compile_query
from sparqseal.errors import CompileError

__all__ = [
    "CompileError",
    "DEFAULT_DATASET",
    "Filter",
    "QUERY_BYTE_BUDGET",
    "compile_query",
]

__version__ = "0.1.0"
