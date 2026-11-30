# exposieve

exposieve 是内部监控平台里「租户把指标推上来、再统一给 Prometheus 抓」的那一层。

- 各业务服务的 SDK 往 `POST /v1/ingest` 推一批样本：指标名、类型、help 文本、标签对、数值、时间戳。
- exposieve 校验名称与标签、补租户标签、按配额收进注册表。
- 几十个 Prometheus scraper 轮询 `GET /metrics`，拿到文本格式 0.0.4 或 OpenMetrics。

## 快速开始

```sh
go test ./...
go run ./cmd/exposieve-demo
go run ./cmd/exposieve-demo -format openmetrics
go run ./cmd/exposieve-demo -prune 24h
```

`exposieve-demo` 读取 `testdata/batches/` 下的推送样例，按文件名顺序逐批打进一个进程内注册表，
然后渲染一次 `/metrics` 并打印到 stdout。参数：

| 参数 | 默认值 | 含义 |
|---|---|---|
| `-dir` | `testdata/batches` | 批次 JSON 所在目录 |
| `-format` | `text` | 抓取时请求的格式：`text` 或 `openmetrics` |
| `-prune` | `0` | 渲染前调用的保留窗；`0` 表示不清理 |

## 目录

```
cmd/exposieve-demo/     离线回放工具
docs/                   口径文档
  exposition.md         名称、转义、排序、特殊数值
  ingest.md             接收、租户标签、配额、原子性、时间戳
  format-negotiation.md Accept 协商与两种格式骨架
  incidents.md          两次线上事故记录
internal/model/         样本与标签类型、名称校验、规范化
internal/registry/      序列注册表与配额
internal/exposition/    文本 0.0.4 与 OpenMetrics 渲染
internal/httpapi/       /v1/ingest 与 /metrics
testdata/batches/       几组真实推送样例
```

## 请求与响应

推送：

```sh
curl -sS -X POST localhost:8080/v1/ingest \
  -H 'Content-Type: application/json' \
  -d '{"tenant":"payments","samples":[
        {"name":"orders_total","type":"counter","help":"orders accepted",
         "labels":{"region":"eu-west"},"value":42,"timestamp":1735689600123}]}'
```

抓取：

```sh
curl -sS localhost:8080/metrics
curl -sS -H 'Accept: application/openmetrics-text; version=1.0.0' localhost:8080/metrics
```

把两个 handler 挂到自己的监听端口上：

```go
reg := registry.New(registry.NewQuota(registry.DefaultQuota))
srv := &http.Server{Addr: ":8080", Handler: httpapi.NewMux(httpapi.New(reg))}
```

## 口径

以 `docs/` 下的四份文档为准。四份文档分别覆盖输出字节、接收与配额、格式协商、事故复盘，
读的时候需要对着看：同一个标签值既受 `ingest.md` §1.4 的租户约束，也受 `exposition.md` §2.5 的转义约束；
`Accept` 的选择结果又决定了 `format-negotiation.md` §2.4 与 §2.6 的追加规则。

`DESIGN.md` 描述这一层的职责边界、数据流与失败时的期望行为，不涉及具体实现。

## 依赖

只用 Go 标准库。
