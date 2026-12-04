# proxident

L7 授权代理，作为 sidecar 与业务进程同 Pod 部署。它从 mTLS 连接取得工作负载身份，可选地校验用户 JWT，按 `policies/` 下的策略决定放行或拒绝；放行的请求带着代理写入的身份头转给本地业务进程。

行为口径见 [`docs/authz-forward.md`](docs/authz-forward.md)，历史问题见 [`docs/incident-reports.md`](docs/incident-reports.md)。

## 目录

```
cmd/proxident/         进程入口与参数
internal/identity/     对端证书身份（peer.go）、用户 JWT 校验（jwt.go）
internal/policy/       策略加载与版本（load.go）、路径归一化与匹配（match.go）
internal/proxy/        判定入口与缓存（decide.go）、下游头与转发（forward.go）
internal/server/       HTTP 入口（handler.go）
policies/              策略 JSON 示例
docs/                  设计口径与事故复盘
```

## 构建与测试

```sh
go build ./...
go test ./...
```

## 运行

```sh
go run ./cmd/proxident \
  -listen 127.0.0.1:9443 \
  -backend http://127.0.0.1:8080 \
  -policy-dir policies \
  -tls-cert server.crt -tls-key server.key -client-ca ca.pem \
  -audience orders.local \
  -issuers https://idp.example.com \
  -jwt-algs HS256 \
  -jwt-secret change-me
```

不提供 `-tls-cert` / `-tls-key` 时以明文监听，便于本地联调。策略目录默认每 2 秒检查一次，`-reload-interval` 可调。

## 策略格式

每个 `policies/*.json` 是 `{"rules": [...]}`，也可以是规则数组。条目字段固定：

```json
{
  "id": "orders-api",
  "method": "GET",
  "path": "/api/*",
  "roles": ["viewer", "operator"],
  "effect": "allow"
}
```

`method` 可写 `*`；`effect` 为 `allow` 或 `deny`；`roles` 为空表示不限制角色。

## 下游头

放行时写入 `x-forwarded-client-cert`、`x-proxident-identity`、`x-proxident-user`。头名与格式是上游部署约定，业务进程只读这几个头。
