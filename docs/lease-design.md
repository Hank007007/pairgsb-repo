# credlease-vend — 租约服务设计说明

本文描述 credlease-vend 的对外行为与约束。文中只写"服务的正确行为应该是什么"，不规定内部实现。

- **§1 服务概览**
- **§2 身份与授权**
- **§3 角色策略文件**
- **§4 TTL 与续期**
- **§5 凭据缓存**
- **§6 撤销**

## §1 服务概览

credlease-vend 是一个集群内服务：业务进程持 mTLS 客户端证书调用它，换取目标数据库上的短期账号。服务不代理业务流量，只负责**签发、续期、撤销**数据库凭据。

### §1.1 接口

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/v1/leases` | 申请一份租约；请求体为 `{"role": "...", "ttl": "30m"}` |
| `POST` | `/v1/leases/{id}/renew` | 续期；请求体为 `{"ttl": "30m"}` |
| `POST` | `/v1/leases/{id}/revoke` | 撤销 |
| `GET` | `/healthz` | 存活探针 |

### §1.2 租约对象

成功的申请 / 续期返回一份租约：

```json
{
  "lease_id": "...",
  "role": "db-readonly",
  "backend": "primary",
  "username": "crl_...",
  "password": "...",
  "issued_at": "2026-01-01T00:00:00Z",
  "expires_at": "2026-01-01T00:30:00Z"
}
```

- `expires_at - issued_at` 是这份凭据在目标库上实际可用的时长，必须等于本次生效的 TTL。
- `lease_id` 由服务端生成，租约表以它为主键。
- 租约表另记录 `credential id`，用于续期与撤销时定位目标库账号。

### §1.3 租约表

进程内维护租约表，记录 `lease_id / role / backend / credential id / issued_at / expires_at` 等元数据。撤销或过期的租约不应再能被续期。

## §2 身份与授权

### §2.1 传输层身份

服务只接受 mTLS 连接。调用方的身份由客户端证书确定，不经由请求体或任何请求头声明。证书中不携带可用身份时，请求按未认证处理（HTTP 401）。

### §2.2 workload identity

workload identity 是一个完整标识，形如 `<name>@<namespace>`，例如 `db-readonly@ns`、`db-readonly@ns-x`、`payments-worker@team-pay`。它来自客户端证书的 SAN 扩展：

1. 若证书含 **URI SAN**，取其中 `spiffe://<trust-domain>/<path>` 形式的身份。workload identity 为 path 的最后一段，例如 `spiffe://prod/db/db-readonly@ns` → `db-readonly@ns`。
2. 否则回退到 DNS SAN：取第一个形如 `<name>.<namespace>` 的条目，按第一个 `.` 切分，拼成 `<name>@<namespace>`；例如 `db-readonly.ns` → `db-readonly@ns`。
3. 若 URI SAN 里没有可解析的路径段、或 DNS SAN 都不符合上述形状，则视为无法识别身份（401）。

同一张证书上同时存在 URI SAN 和 DNS SAN 时，URI SAN 优先。

### §2.3 授权匹配

角色策略的 `allowed_workloads` 是 workload identity 的**允许列表**。授权判定必须按完整标识匹配：

- 列表项与请求方 identity **逐字符相等**才算命中；`db-readonly@ns` 不授权 `db-readonly@ns-x`，也不授权 `db-readonly@ns.x`。
- 列表项支持一个通配形式：单独一个 `*` 表示允许任意已识别的 workload identity。通配只按整项匹配，不做子串或前缀展开。
- 请求方身份未识别、或不在允许列表中时，返 403，不得签发凭据。
- 策略中未配置 `allowed_workloads` 时，拒绝所有申请（默认拒绝），而不是默认放行。

角色查找：请求体里的 `role` 必须精确对应策略文件中的一个角色名；找不到返回 404。

## §3 角色策略文件

策略由若干 YAML 文件组成（目录加载，文件扩展名 `.yaml` / `.yml`）。一份文件可以包含一个或多个角色：

```yaml
revision: "r7"
roles:
  db-readonly:
    backend: primary
    allowed_workloads:
      - db-readonly@ns
      - analytics@team-data
      - "*"
    max_ttl: 4h
    allow_renew: true
    max_leases_per_identity: 2
```

### §3.1 字段

| 字段 | 类型 | 含义 |
|---|---|---|
| `revision` | string | 策略内容的版本标识，见 §5.2。文件级字段；同一文件内所有角色共享。缺省时退化为该文件的完整内容摘要。 |
| `backend` | string | 目标库适配器名，缺省为 `primary`；未知适配器在申请时返回 500。 |
| `allowed_workloads` | string 列表 | 见 §2.3。 |
| `max_ttl` | duration | 单个租约允许的最长有效期，见 §4。必填。 |
| `allow_renew` | bool | 是否允许续期，缺省 `false`。 |
| `max_leases_per_identity` | int | 同一 workload identity 对同一角色**同时有效**的租约上限；`0` 表示不限制。 |

### §3.2 duration 写法

时长字段使用 Go `time.Duration` 的文本格式：`90m`、`4h`、`1h30m`、`45s` 等。为兼容旧配置，
不带单位的纯整数按**秒**解释（例如 `3600` 等于 `1h`）。两种写法都解析失败时，该策略文件无效（§3.3）。

### §3.3 策略有效性

- 策略文件必须能被完整解析；解析失败、或 `max_ttl` 缺失 / 非正数 / 写法非法时，整份文件视为无效，服务应报告加载错误，绝不能以某个内置时长替代。
- `max_ttl` 必须大于 0。
- 未知字段应被忽略（便于向后兼容），但字段类型错误不能被静默吞掉。
- 同一角色名不能出现在多个文件，出现即视为加载失败（避免后者静默覆盖前者）。
- 策略加载后必须暴露一个 `revision`：优先取文件里的 `revision` 字段，缺省时退化为策略文件的完整内容摘要。revision 变化即为"策略内容发生了变化"的唯一判据（见 §5.2）。

## §4 TTL 与续期

### §4.1 申请时的 TTL

请求 TTL 是调用方**期望**的时长，不是保证值。申请时生效的 TTL 为：

```
effective_ttl = min(requested_ttl, role.max_ttl)
```

- 请求 TTL 为空时，取 `role.max_ttl`。
- 请求 TTL 为负数或零时按非法请求处理（400）。
- 请求 TTL 无法解析为 `time.Duration` 时按非法请求处理（400）。
- 生效 TTL 与请求 TTL 不同（发生截断）时照常签发，不报错。

### §4.2 签发

签发时目标库创建一个临时账号，账号名由服务端生成且全局唯一，密码随机生成；调用返回的 `expires_at` 必须落在 `issued_at + effective_ttl`，不得超出。租约表记录本次生效的 TTL 与到期时间。

### §4.3 续期时的 TTL

续期是**重新计算**，不是沿用旧值：

1. 重新读取该租约当前角色策略（策略可以在租约生命周期内被修改）。
2. 若角色已不存在，续期返回 404。
3. 若 `allow_renew` 为 `false`，返回 403。
4. 生效 TTL 同样为 `min(requested_ttl, 当前 max_ttl)`；请求 TTL 为空时取当前 `max_ttl`。
5. 新的 `expires_at` 从续期时刻起算 `新生效 TTL`，且**不得超过** `续期时刻 + 当前 max_ttl`。策略在租约期间收紧（例如 `4h → 90m`）后，已存在的租约续期后也必须服从收紧后的上限。
6. 续期时在目标库上延长账号的有效期，并刷新租约表的到期时间。

## §5 凭据缓存

### §5.1 目的

相同 `role + backend` 的重复申请尽量复用同一份目标库账号，避免目标库账号表被大量短期账号撑爆。缓存的是**已签发的活跃凭据**（用户名、密码、credential id、创建时刻、对应 TTL）。

### §5.2 缓存键

缓存键必须至少包含：

- `role`
- `backend`
- **策略 revision**（见 §3.3）

并且缓存条目区分 `ttl`（同一角色不同 TTL 的同后端凭据不能互相串用）。策略 revision 变化后，同一 `role + backend + ttl` 的请求**不得**命中旧 revision 下创建的条目；不同 revision 的条目在缓存中必须能按 revision 区分开（例如分别存在、互不覆盖）。revision 相同才可能复用。

### §5.3 命中条件

一个缓存条目可以被复用，当且仅当：

1. 缓存键（含 revision、ttl）完全一致；
2. 条目仍在有效期内（至少剩余一个很小的安全余量，避免发出即将过期的密码）。

命中时直接返回缓存条目的用户名与密码，不再调用目标库创建账号。未命中（或缓存被失效）时创建新账号并写入缓存。

### §5.4 失效

以下事件必须让相关缓存条目立即失效，下一次申请重新创建账号：

- 租约被撤销（§6）；
- 策略 revision 变化（键自然隔离，但不得复用旧条目）；
- 目标库报告账号已被删除 / 轮换。

## §6 撤销

### §6.1 行为

`POST /v1/leases/{id}/revoke` 必须：

1. 从租约表移除该租约（之后的续期返回 404）；
2. 让该租约对应的凭据缓存条目失效；
3. 在目标库上回收该租约的账号（按 credential id 定位）；
4. 对不存在的租约返回 404（重复撤销幂等返回 404 亦可接受，但不得报 500）。

### §6.2 撤销后的再次申请

撤销后，同一 workload 用相同 `role + backend + ttl` 立即再次申请时：

- 不得返回被撤销凭据的用户名 / 密码；
- 必须在目标库上创建新账号，返回的凭据与撤销前不同；
- 目标库适配器上必须能观察到针对被撤销账号的回收调用。

### §6.3 过期租约

租约自然过期后不可续期、不可复用缓存。服务可异步回收对应的目标库账号；不要求同步完成。

## §7 并发上限

申请时若 `max_leases_per_identity > 0`，服务统计同一 workload identity 对同一角色仍在有效期内、且未被撤销的租约数量；达到上限时返回 429，不创建账号、不写入缓存。续期不改变计数；撤销后计数下降。

## §8 错误约定

| 场景 | HTTP |
|---|---|
| 未提供可识别身份 | 401 |
| 身份不在允许列表 | 403 |
| 角色 / 租约不存在 | 404 |
| 请求体非法、TTL 非法 | 400 |
| 不允许续期 | 403 |
| 超过并发上限 | 429 |
| 策略加载失败、未知后端、目标库错误 | 500 |
