# passfence 设计说明

本文说明 passfence 作为 WebAuthn 依赖方应当具备的行为。它描述「正确行为是什么」，
不规定具体实现方式。每条规则都对应 `docs/` 中的条款。

## 1. 总览

一次登录（assertion）由服务端依次完成下列判断，全部通过才签发会话：

```
clientData 解析
  → clientData 校验（type / origin / challenge）
  → authenticatorData 解析（flags、AT/ED 分段、signCount 偏移）
  → rpIdHash 比对
  → flags 校验（UP / UV 策略）
  → COSE 公钥解析与 alg 校验
  → 签名校验
  → userHandle 校验（discoverable 凭据）
  → signCount 校验与落库
  → 消费 challenge（成功与失败都作废）
```

顺序不是强制的，但任何一步失败都不得留下副作用：不签发会话、不推进计数器、
不保留可复用的 challenge。

## 2. clientData（`docs/ceremony.md`）

- **type**：断言必须是 `webauthn.get`，注册必须是 `webauthn.create`。
  二者不可混用；其他取值一律拒绝（§3.1）。
- **challenge**：必须与会话签发出去的那串逐字节相等，并且只能被使用一次；
  成功失败都算用掉（§3.2、§1.2）。
- **origin**：允许的 origin 是一张表。比较按 scheme + host + port 三段全等，
  不做前缀、后缀或子串匹配；缺省端口按 scheme 归一化（§3.4）。
  因此 `https://app.example.com.evil.com` 不是 `https://app.example.com`。
- **state 等客户端字段**：服务端不读取、不比较（§3.6）。
- 解析时忽略未知 JSON 字段；缺少 `type`/`challenge`/`origin` 属于客户端错误（§3.7）。

## 3. authenticatorData（`docs/authdata.md`）

- 固定前缀：32 字节 `rpIdHash` + 1 字节 flags + 4 字节大端 signCount（§4.2）。
- **rpIdHash** 必须等于 `SHA-256(rpID)`；对不上必须拒绝，任何情况下都不能
  「比较后忽略结果」（§4.1）。
- **flags**：
  - UP 必须为 1，否则拒绝（§4.3）；
  - UV 是否必需取决于账号策略；策略要求时必须为 1，不要求时 0/1 均可（§4.3）。
- **AT / ED 分段**：
  - AT=1 时，signCount 之后是 AAGUID(16) + credIdLen(2, 大端) + credId + COSE 公钥；
  - ED=1 时，在 attested credential data（没有则 signCount）之后是 CBOR 扩展段；
  - AT 与 ED 可同时存在，顺序固定；
  - 声明的段超出实际长度属于客户端错误（§4.5）。
  - 不论 AT/ED 如何组合，signCount 始终位于偏移 33（§4.4）。
- 断言若携带 AT=1 的数据，解析仍须按布局切分；签名覆盖原始字节，
  不能因「预期之外」而错位（§4.6）。

## 4. 凭据与算法（`docs/credentials.md`）

- **alg 白名单**：只接受 `-7`（ES256）与 `-8`（EdDSA）；`0`、`-257`、`-65535`
  等其他值一律拒绝。`kty` 与 `alg` 不匹配（例如 EdDSA 配 EC2 密钥）也拒绝（§2.1）。
- **alg 头一致性**：断言携带的 alg 头必须等于注册时保存的 alg；验签方式以注册值为准（§2.2）。
- **签名格式**：
  - ES256 使用 ASN.1 DER 的 `SEQUENCE{r,s}`；解析失败或长度异常属于客户端错误，
    不得 panic，也不得截断后继续验证（§2.3）；
  - EdDSA 使用 64 字节 Ed25519 签名与 32 字节 Ed25519 公钥（§2.3）。
- **签名覆盖范围**：`authenticatorData || SHA-256(clientDataJSON)`（§2.5）。
- **signCount**（§2.4）：
  - 0 表示认证器不支持计数：放行，但不更新计数器；
  - 非 0 时必须严格大于已存值，回退或相等都拒绝；
  - 仅在校验全部成功后写回；失败不推进；
  - 写回后从注册表重新读取应能看到新值。

## 5. 会话与 challenge（`docs/session.md`）

- challenge 有效期 5 分钟，从签发时刻起算；过期拒绝（§1.1）。
- challenge 绑定 `user` 与用途（`register` / `login`）；用途或用户不符都拒绝（§1.1、§3.3）。
- 同一用户同一用途可有多个未消费的 challenge（如两个标签页），彼此独立、互不覆盖；
  并发消费同一 challenge 时至多一个成功（§1.1、§1.2）。
- challenge 只能消费一次，成功或失败都作废（§1.2）。
- discoverable 凭据：断言提交的 `userHandle` 必须与存储值逐字节一致；不一致拒绝（§1.3）。

## 6. 错误分类（`docs/errors.md`）

- 由提交数据导致的失败属于客户端错误：clientData 非法、origin 不在表内、
  rpIdHash 不符、UP/UV 不满足、alg 不支持或不一致、签名长度/结构非法（**包含签名长度不对**）、
  签名不通过、计数器回退、userHandle 不一致。
- 由服务端状态导致的失败属于服务端错误：凭据不存在、注册表读写失败等。
- 错误通过哨兵值暴露，调用方可用 `errors.Is` 区分类别与具体分支。

## 7. 模块边界

| 包 | 职责 |
|---|---|
| `internal/webauthn` | clientData / authenticatorData / COSE / 断言校验 |
| `internal/session` | challenge 的签发与消费 |
| `internal/registry` | 凭据存储、计数器与最近使用时间 |
| `internal/cbor` | COSE 公钥所需的最小 CBOR 解码 |

`Verifier` 通过 `CredentialFetcher` 接口访问注册表；`session.Store` 与 `registry.Memory`
均对并发安全。

## 8. 测试策略

- 固定向量位于 `testdata/ceremonies/`，覆盖 ES256 与 EdDSA 的完整断言；
- 单元测试覆盖正常路径：clientData 解析、签名自签自验、challenge 签发与取回、
  计数器推进；
- 异常路径（origin 前缀欺骗、type 混用、challenge 重放/过期/并发、flags、AT/ED 偏移、
  alg 白名单、签名长度、计数器回退、userHandle）由实现方按本文与 `docs/` 补测。
