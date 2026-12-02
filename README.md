# sparqseal

内部资产图谱的查询编译层：把搜索页条件编译成一条 SPARQL `SELECT`，打到共享 Jena
端点，并按数据集隔离结果。

- 规范：[`docs/sparql-spec.md`](docs/sparql-spec.md)
- 设计说明：[`docs/design.md`](docs/design.md)

## 安装与测试

只依赖标准库与 pytest：

```bash
python -m pytest -q -p no:cacheprovider
```

## 使用

```python
from sparqseal import Filter, compile_query, CompileError
from sparqseal.client import search

filters = [
    Filter("ex:host", "ex:hostname", "STARTS_WITH", "web-"),
    Filter("ex:host", "ex:cpu_count", ">=", "8",
           datatype="http://www.w3.org/2001/XMLSchema#integer"),
]

query = compile_query(filters, dataset="http://example.org/dataset/default")
rows = search(filters, dataset="http://example.org/dataset/default")
```

`compile_query` 在条件不被接受时抛出 `CompileError`。`search` 接受可选的
`transport`（接收查询文本、返回结果行的可调用对象）和 `cache`（`ResultCache`
实例），便于在无端点环境下复用编译与缓存路径。

## 目录

```
sparqseal/
  literal.py   字面量编码
  iri.py       IRI 编码
  prefix.py    前缀名展开
  policy.py    编译期策略（IRI、datatype、比较符）
  compile.py   编译入口与查询预算
  cache.py     进程内结果缓存
  client.py    端点客户端
```

## 端点

默认端点为 `http://localhost:3030/ds/query`。生产环境通过 `client` 模块替换传输层。
