# Format negotiation — 抓取格式协商

本文定义 `/metrics` 如何根据 `Accept` 选择输出格式，以及两种格式各自的骨架。

## §2.1 选择规则

只做一次判断：请求的 `Accept` 中出现 `application/openmetrics-text` 这个媒体类型，就按 OpenMetrics 输出；
否则一律按 Prometheus 文本格式 0.0.4 输出。

- `Accept` 缺省、为空、或只列了 `text/plain`、`application/json`、`*/*`，都走文本 0.0.4。
- 媒体类型参数（`;version=1.0.0`、`;charset=utf-8`、`;escaping=allow-utf-8` 等）不改变选择结果。
- `Accept` 里多个媒体类型以逗号分隔，只要其中一个（去掉参数后）等于 `application/openmetrics-text` 即可，
  不要求它是第一个，也不看 `q=` 权重。
- `Content-Type` 随选择结果变化：
  - 文本 0.0.4：`text/plain; version=0.0.4; charset=utf-8`
  - OpenMetrics：`application/openmetrics-text; version=1.0.0; charset=utf-8`

## §2.2 文本 0.0.4 骨架

```
# HELP orders_total orders accepted
# TYPE orders_total counter
orders_total{tenant="payments",region="eu-west"} 42
```

每个指标名至多一组 `# HELP`/`# TYPE`，写在该指标第一条样本之前；序列之间按 `exposition.md` §2.9 排序。

## §2.4 OpenMetrics 骨架

```
# HELP orders_total orders accepted
# TYPE orders_total counter
orders_total{tenant="payments",region="eu-west"} 42
# EOF
```

- 输出必须以单独一行 `# EOF` 结束；这一行是 OpenMetrics 的显式结尾，缺了它，抓取端可能把整次响应视为不完整。
- 即使注册表为空，也要输出 `# EOF`。
- `# HELP`/`# TYPE` 的位置与去重规则和文本格式一致，见 `exposition.md` §2.7。

## §2.6 counter 的 `_total`

OpenMetrics 约定 counter 系列名以 `_total` 结尾。

- 样本行里的名字就是带 `_total` 的完整名字。若推送时的指标名已经以 `_total` 结尾（例如 `orders_total`），
  渲染时保持原样，不再追加第二个 `_total`。
- 只有名字本身不以 `_total` 结尾、且类型为 counter 时，渲染阶段才考虑补后缀；补后缀不得导致 `orders_total_total`。
- `# HELP` 与 `# TYPE` 跟随最终输出的系列名。

## §2.8 两种格式的共性

除 `# EOF` 与 counter 后缀规则外，两种格式共用同一套名称校验、标签转义、排序与特殊数值写法
（`exposition.md` §2.5、§2.9、§2.11）。同一份注册表在两种格式下，样本的集合与顺序只由注册表内容决定，
不由 map 遍历顺序或请求时刻决定。
