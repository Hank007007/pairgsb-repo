# clausewright

报表平台里的查询编译层：把前端发来的结构化查询 IR，按租户配置的视图定义
与目标库方言，翻译成一条 SQL 文本和一串绑定参数。

## 目录

```
cw/
  api.py            编译入口 compile_query
  errors.py         CompileError
  build/
    ident.py        标识符的拆分与引用
    predicate.py    条件树渲染、LIKE 转义
    params.py       绑定参数的收集与占位符渲染
    order.py        ORDER BY 的构建与校验
  dialect/
    base.py         方言基类与登记表
    postgres.py     PostgreSQL
    mysql.py        MySQL
demo/run.py         用 testdata 里的视图与查询打印 SQL
testdata/views/     视图定义
testdata/queries/   查询 IR 样例
docs/               规范：sql-safety / dialects / query-ir
tests/              回归测试
```

## 运行

```bash
python -m demo.run                  # PostgreSQL
python -m demo.run --dialect mysql  # MySQL
python -m pytest -q -p no:cacheprovider
```

只依赖标准库。验证生成的语句时可以直接把它交给 `sqlite3` 的内存库，它认得
`?` 占位符和反引号标识符。

## 用法

```python
from cw.api import compile_query

sql, params = compile_query(query_ir, views, dialect="postgres")
cursor.execute(sql, params)
```

`views` 是 `{视图名: 视图定义}` 的映射，视图定义形如：

```json
{
  "name": "sales.orders",
  "columns": {"id": "int", "tenant": "text", "created_at": "timestamp"},
  "select": ["id", "tenant", "created_at"],
  "order": ["id", "created_at"]
}
```

`columns` 里的类型声明是编译期唯一的类型依据；`select` 同时是投影列表和
排序白名单。查询 IR 的形状见 `docs/query-ir.md`。

## 规范

`docs/sql-safety.md`、`docs/dialects.md`、`docs/query-ir.md` 三份文档合起来
定义了输出「应当满足什么」；`docs/design.md` 说明分层与数据流。
