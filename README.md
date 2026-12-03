# breakseal

breakseal 是一个 break-glass 凭据托管服务：运维把生产凭据封存进来，出事时由多名审批人分别签名批准，服务端在审批齐备后一次性返回明文。

行为约定见 [`docs/escrow.md`](docs/escrow.md)。

## 组成

| 路径 | 内容 |
|---|---|
| `internal/approval/token.go` | 审批凭据的签名、编解码与有效性判定 |
| `internal/approval/quorum.go` | 审批人名单、法定人数判定与名单复核 |
| `internal/escrow/store.go` | 封存记录与审批的存储接口 |
| `internal/service/http.go` | HTTP 入口：封存、提交审批、解封 |
| `internal/audit/audit.go` | 审计事件落盘 |
| `cmd/server` | 以 mTLS 方式启动服务 |
| `cmd/approve` | 用审批人的私钥签出一张审批 token |

## 构建与测试

```sh
go build ./...
go test ./...
```

## 运行

服务端使用双向 TLS。准备服务端证书、客户端 CA 包，以及名单文件：

```json
{
  "approvers": [
    {"id": "alice", "public_key": "<base64 Ed25519 public key>"},
    {"id": "bob",   "public_key": "<base64 Ed25519 public key>"}
  ]
}
```

```sh
go run ./cmd/server \
  -addr :8443 \
  -cert server.crt -key server.key \
  -client-ca clients.crt \
  -roster roster.json \
  -audit audit.log \
  -required 2
```

### 封存

```sh
curl --cert operator.crt --key operator.key --cacert ca.crt \
  -H 'Content-Type: application/json' \
  -d '{"id":"db-root","secret":"..."}' \
  https://localhost:8443/v1/escrows
```

### 审批人提交审批

```sh
TOKEN=$(go run ./cmd/approve -approver alice -request req-1 \
  -credential db-root -version 1 -key alice.key)

curl --cert alice.crt --key alice.key --cacert ca.crt \
  -H 'Content-Type: application/json' \
  -d "{\"token\":\"$TOKEN\",\"credential_id\":\"db-root\",\"version\":1}" \
  https://localhost:8443/v1/approvals
```

### 解封

```sh
curl --cert operator.crt --key operator.key --cacert ca.crt \
  -H 'Content-Type: application/json' \
  -d '{"id":"db-root","version":1}' \
  https://localhost:8443/v1/escrows/unseal
```

审计日志为每行一个 JSON 对象，写入 `-audit` 指定的文件。
