"""把 testdata 下的视图定义与查询 IR 跑一遍，打印生成的 SQL 与参数。

用法::

    python -m demo.run
    python -m demo.run --dialect mysql
"""

import argparse
import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
if str(ROOT) not in sys.path:
    sys.path.insert(0, str(ROOT))

from cw.api import compile_query  # noqa: E402


def load_views(directory):
    views = {}
    for path in sorted(directory.glob("*.json")):
        spec = json.loads(path.read_text(encoding="utf-8"))
        views[spec["name"]] = spec
    return views


def load_queries(directory):
    queries = []
    for path in sorted(directory.glob("*.json")):
        queries.append((path.name, json.loads(path.read_text(encoding="utf-8"))))
    return queries


def main(argv=None):
    parser = argparse.ArgumentParser(description="render the sample queries")
    parser.add_argument("--dialect", default="postgres")
    parser.add_argument("--views", default=ROOT / "testdata" / "views")
    parser.add_argument("--queries", default=ROOT / "testdata" / "queries")
    args = parser.parse_args(argv)

    views = load_views(Path(args.views))
    for name, query in load_queries(Path(args.queries)):
        print(f"--- {name} [{args.dialect}]")
        sql, params = compile_query(query, views, args.dialect)
        print(f"sql:    {sql}")
        print(f"params: {params!r}")
        print()


if __name__ == "__main__":
    main()
