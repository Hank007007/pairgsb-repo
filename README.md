# rowgate

rowgate 是多租户 SaaS 的控制面数据库代理。业务代码把 SQL 交给它，它在语句
到达 SQLite 之前，依据调用方的租户、角色与表策略改写语句，使查询本身只
触及调用方有权看到的行。

## 组成

```
rowgate/
  parser.py     SQL 词法/语法分析，产出 AST
  policy.py     读取 policies/tables.json，暴露 version 与按表规则
  session.py    会话：租户、角色、冒充关系、审计
  rewrite.py    谓词注入与 SQL 渲染，收集绑定参数
  executor.py   组装参数并调用 sqlite3
  cache.py      改写结果缓存
policies/
  tables.json   表策略
docs/
  rls-design.md       设计口径
  incident-reports.md 事故复盘
tests/
```

## 使用

```python
import sqlite3

from rowgate import Gate, Policy, Session

conn = sqlite3.connect(":memory:")
gate = Gate(conn, Policy.load())
session = Session(tenant="acme", role="viewer")

rows = gate.query("SELECT id, total FROM orders ORDER BY id", session)
```

`Gate.query` 会解析、改写、执行语句，并把一条审计条目追加到 `gate.audit_log`。
`Gate.reload_policy()` 重新读取策略文件。

## 策略

`policies/tables.json`：

```json
{
  "version": 1,
  "default": { "tenant_column": null, "restricted": false, "cross_tenant_roles": [] },
  "tables": {
    "orders": { "tenant_column": "tenant_id", "restricted": false, "cross_tenant_roles": ["admin"] }
  }
}
```

- `tenant_column`：该表承载租户归属的列名；
- `restricted`：受限表，任何角色都不跨租户读取；
- `cross_tenant_roles`：允许跨租户读取的角色。

行为口径见 `docs/rls-design.md`。

## 测试

```
python -m pytest -q -p no:cacheprovider
```

只依赖标准库与 pytest。
