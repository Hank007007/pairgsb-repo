# sparqseal 设计说明

sparqseal 是内部资产图谱的查询编译层。搜索页提交的条件经本层编译为一条 SPARQL
`SELECT`，由 `sparqseal.client` 发往共享 Jena 端点。可观察行为以
[`docs/sparql-spec.md`](sparql-spec.md) 为准；本文只说明模块划分与边界，不复述细则。

## 分层

```
 search page
     │  filters, dataset
     ▼
 sparqseal.compile ──► sparqseal.policy   （校验与允许集）
     │        │
     │        └──► sparqseal.literal / iri / prefix   （片段编码）
     ▼
 query text
     │
     ▼
 sparqseal.client + sparqseal.cache   （端点调用与进程内缓存）
```

- **literal / iri / prefix**：纯函数，负责把单个值、IRI、前缀名编码成 SPARQL
  文本片段。它们不决定策略，只按调用方给定的内容产出片段。
- **policy**：集中放置编译期判定——哪些 IRI 可接受、哪些 datatype 在白名单内、
  哪些比较符支持。策略判定应只有一个来源，避免同一规则在多处各写一份。
- **compile**：编译入口。把条件逐条交给编码与策略模块，拼成单条 `SELECT`，
  并在返回前完成查询预算检查。调用方只依赖此入口。
- **cache**：进程内结果缓存。写入发生在端点成功返回之后；键必须能区分会产生
  不同结果集的请求。
- **client**：端点客户端。接收已编译的查询文本，执行 HTTP 调用并解析结果集。

## 条件模型

一个条件由 `Filter` 表示：实体类型、属性、比较符、值、可选 datatype。
`compile_query(filters, dataset=...)` 接收条件序列与数据集，返回查询文本；
数据集缺省为 `DEFAULT_DATASET`。

编译是纯函数：相同输入产出相同文本，不读取进程状态，不访问网络。

## 错误模型

所有编译期拒绝都通过同一个异常类型 `CompileError` 从 `compile_query` 抛出，
调用方据此区分"条件不被接受"与"端点不可用"。拒绝发生在查询文本产生之前；
被拒绝的请求不会留下部分结果。

## 缓存边界

缓存以编译产物（查询文本）为读取键的输入，按 §7.3 要求保证不同数据集不共享
条目。缓存生命周期与进程一致，不持久化。

## 扩展点

- 新增 datatype：修改 `policy` 中的白名单即可，编译主链路不应有第二处判定。
- 新增比较符：在 `policy` 与编译映射中同步扩展。
- 更换端点：替换 `client` 实现，编译层不变。
