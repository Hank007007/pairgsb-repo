# errors.md — 错误分类

服务端把校验失败分为两类。分类直接影响对外语义与日志级别：客户端错误不计入服务端
告警，服务端错误需要排查。

## 客户端错误（client error）

由提交的数据本身不合法导致，调用方可修正后重试（用新的 ceremony）。包括：

- `clientDataJSON` 无法解析、缺少必填字段；
- `clientData.type` 与 ceremony 用途不符；
- `clientData.origin` 不在允许表内；
- `clientData.challenge` 与本次签发的值不等、已过期、已消费或不属于该用户/用途；
- `authenticatorData` 长度不足或段落越界；
- `rpIdHash` 与 RP ID 不符；
- UP 不为 1，或账号策略要求 UV 而 UV 为 0；
- COSE 公钥无法解析、alg 不在白名单、alg 与注册值不一致；
- 签名长度或结构不合法（**签名长度不对属于客户端错误**，不能表现为 panic）；
- 签名校验失败；
- `signCount` 回退；
- discoverable 凭据的 `userHandle` 与存储值不一致。

## 服务端错误（server error）

由服务端状态或内部不一致导致：

- 凭据在注册表中不存在或已被吊销；
- 注册表读写失败、加锁失败等内部故障；
- 依赖的下游服务不可用。

## 错误码

对外统一使用哨兵错误，调用方通过 `errors.Is` 判断：

| 哨兵 | 类别 | 含义 |
|------|------|------|
| `ErrClient` 派生 | 客户端 | 上述客户端错误的具体分支 |
| `ErrServer` 派生 | 服务端 | 上述服务端错误的具体分支 |

具体哨兵变量的定义见 `internal/webauthn/errors.go` 与各包的导出错误。
