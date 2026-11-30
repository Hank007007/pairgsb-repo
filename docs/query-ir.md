# 查询 IR

前端发来的查询是一棵 JSON 结构。本文件描述它的形状与语义。

## §1 结构

### §1.1 顶层

```json
{
  "view": "sales.orders",
  "select": ["id", "amount"],
  "where": { ... },
  "order": [{"field": "amount", "dir": "desc", "nulls": "last"}],
  "limit": 50,
  "offset": 0
}
```

- `view`：视图名，点分标识符，最多三段（`docs/sql-safety.md` §2.3）。
- `select`：投影列别名列表，同时是 `ORDER BY` 白名单（§2.4）。
- `where`：条件树根节点，可以为 `null` 或省略，表示「无过滤」。
- `order`：排序键列表，可以为空。
- `limit`、`offset`：非负整数，可省略。

### §1.2 右值的类型

比较的类型由列的声明类型决定，来自视图定义里的 `columns`。右值不做隐式
转换：列声明为 `int` 而右值是字符串 `"abc"`，属于编译失败，而不是在 SQL
里 CAST。

列的声明类型是 `timestamp` 时，右值必须是表示时刻的字符串，并且统一转成
UTC 的 ISO8601 文本（`YYYY-MM-DDTHH:MM:SS+00:00`）作为参数传入。带时区
输入按其时区换算到 UTC；不带时区的输入按 UTC 解释。参数里不出现本地时区
偏移，也不出现 `datetime` 对象的默认字符串形态。

### §1.3 条件节点

条件节点是一个对象，`type` 字段区分两种形态：

- 比较节点：`{"type": "cmp", "field": "...", "op": "=", "value": ...}`
  - `field` 是视图暴露的列名。
  - `op` 取 `=`、`!=`、`<`、`<=`、`>`、`>=`、`in`、`like` 之一。
  - `value` 是右值；`in` 时是数组，`like` 时是字符串。
- 布尔节点：`{"type": "and"|"or", "children": [ ... ]}`，子节点非空。

## §2 语义

### §2.1 布尔

- `and` / `or` 节点的子节点按出现顺序渲染。
- 顶层条件树整体是隐式 `AND`。
- 空条件树（`null`、缺省、或子节点为空的布尔节点）等于 `TRUE`。

### §2.2 IN

`IN` 的右值是一个数组，至少包含一个元素；空数组编译失败。每个元素都是
一个独立的绑定参数，元素内容是字符串时也不进入 SQL 文本。

### §2.3 排序与分页

排序键见 `docs/sql-safety.md` §2.4；分页见 `docs/dialects.md` §2.2。

## §3 示例

```json
{
  "view": "sales.orders",
  "select": ["id", "amount"],
  "where": {
    "type": "and",
    "children": [
      {"type": "cmp", "field": "tenant", "op": "=", "value": "t1"},
      {"type": "or", "children": [
        {"type": "cmp", "field": "status", "op": "=", "value": "a"},
        {"type": "cmp", "field": "status", "op": "=", "value": "b"}
      ]}
    ]
  },
  "order": [{"field": "amount", "dir": "desc"}],
  "limit": 10
}
```

上面这棵树应当被理解为：租户为 `t1`，并且状态是 `a` 或 `b`。
