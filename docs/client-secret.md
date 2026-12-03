# Client Secret 规范

本文描述 secretroll 对外承诺的行为。实现不得偏离本文件。

## 1. 术语

- **client**：一个应用注册记录，`clientId` 全局唯一。
- **secret version**：某个 client 名下的一份 secret 材料。一个 client 同时最多有一个
  `active` 版本和若干 `retiring` 版本。
- **pepper**：进程级密钥，只用于计算 HMAC，不落盘、不导出。

## 2. secret 格式与存储

### 2.1 形态

secret 是单个不透明字符串，调用方按原样回传。服务端不依赖它的可读性。

### 2.2 分段

secret 由四段组成，以 `_` 分隔：

```
sr <env> <slug> <random>
```

- `sr`：固定前缀，标识本服务的 secret。
- `env`：环境标识，例如 `prod`、`staging`。
- `slug`：client 的简短名字，允许 `[a-z0-9-]`。
- `random`：足够熵的随机段。

前三段合称 **lookup prefix**（`sr_<env>_<slug>`）。lookup prefix 只用于在存储中
快速定位候选版本，可以入库、可以出现在日志索引里。它**不是**凭据。

### 2.3 签发

签发时由服务端生成完整 secret，计算两个派生值：

- `lookup`：用于定位候选版本的查询前缀（§2.2）。
- `digest`：对**完整 secret** 计算的 HMAC-SHA256(pepper, secret)。

存储只保存 `lookup` 与 `digest`，任何时刻都不保存、不记录明文 secret。

### 2.4 存储与比较

- 存储侧的 `digest` 必须针对完整 secret（§2.3）。
- 校验时必须对**调用方提交的完整字符串**重新计算 HMAC，并与该版本的 `digest`
  做定长时间比较。
- 只比 lookup prefix 不能证明调用方持有完整 secret；随机段任意改动都必须导致
  校验失败。两个共享同一 lookup prefix 的不同 secret 在存储上必须是两个独立版本，
  互相不能代替。

## 3. 校验

### 3.1 成功条件

一次校验成功，当且仅当以下全部成立：

1. 提交的字符串能解析出 lookup prefix（§2.2），且能定位到一个存在的版本；
2. 该版本属于提交的 `clientId`；
3. 该版本当前有效（`active`，或仍在重叠窗口内的 `retiring`，见 §4）；
4. 该版本所属 client 处于活动状态（未被撤销，见 §6.2）；
5. 完整 secret 的 HMAC 与版本的 `digest` 一致（§2.4）。

任何一条不成立都返回校验失败，不区分失败原因给调用方。

### 3.2 失败

校验失败时返回 `{ ok: false }`，调用方据此返回 `invalid_client`。校验过程不得
把提交的 secret 写进任何日志或审计。

## 4. 轮换

### 4.1 立即生效

轮换请求产生一个新的 secret version，状态为 `active`。新 secret 在轮换事务完成后
**立即**可以用于校验；不需要等待缓存过期，也不需要额外的确认步骤。

轮换前处于 `active` 的版本转为 `retiring`，并记录它自己的 `rotatedAt`。

### 4.2 重叠窗口

`retiring` 版本从**它自己的** `rotatedAt` 起算，持续 `overlapMs` 内仍然可以通过校验。
超过 `rotatedAt + overlapMs` 之后必须拒绝。

不同版本的窗口互不影响：

- 一个很早就创建的 client，在轮换后旧版本仍应从本次 `rotatedAt` 起算完整窗口，
  而不是从 client 创建时间起算；
- 一个刚创建的 client，其旧版本也不应获得超过 `overlapMs` 的额外生存期。

时间比较的基准是实现注入的 `now()`，便于测试推进时钟。

## 5. 校验缓存

### 5.1 定位

token 端点在校验前可以查询一层进程内缓存，以减少重复的 HMAC 计算。缓存只保存
**校验结果**，不保存 secret 本身。

缓存条目必须以「完整 secret 的身份」为 key，而不是只以 lookup prefix 为 key；
否则共享同一 lookup prefix 的不同 secret 会互相命中（§2.4）。

### 5.2 失效

缓存条目的有效期不得超过轮换或撤销事件。以下事件发生时，必须同步失效该 client
名下的所有缓存条目：

- 轮换（`rotate`）之后，旧版本相关的结果不能继续放行；
- 撤销（`revokeClient`）之后，该 client 名下所有版本的结果都不能继续放行。

缓存 TTL 不是正确性保障；即使 TTL 尚未到期，事件也必须让旧结果立即失效。

## 6. 审计与撤销

### 6.1 审计

每次签发、轮换、撤销都写一条审计记录，单独落盘。审计与日志中**不得**出现明文
secret。脱敏必须覆盖嵌套结构：例如轮换记录里的 `newSecret` 字段、以及
`versions[].value` 之类的嵌套值，都必须以不可还原的形式出现。

### 6.2 撤销

`revokeClient(clientId)` 表示该 client 名下**所有** secret version 一起失效：

- 撤销后，任何版本（包括 active 和 retiring）立即校验失败，与版本自身状态无关；
- 撤销后，该 client 不得再发起轮换。

## 7. 可观测性

- 校验失败、撤销、轮换都应产生可排障的记录，但记录中不得含明文 secret（§6.1）。
