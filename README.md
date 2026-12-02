# credlease-vend

集群内短期数据库凭据签发服务。业务带着 mTLS 客户端证书调用 `POST /v1/leases`，
服务在目标库上创建一个临时账号并返回用户名、密码与过期时间；租约可续期，也可提前撤销。
行为规范见 [`docs/lease-design.md`](docs/lease-design.md)。

## 目录结构

```
cmd/credlease-vend/           HTTP 服务入口
cmd/credlease-vend-keygen/    本地开发用 CA / 证书生成器
internal/policy/              角色策略 YAML 解析与快照
internal/broker/              签发 / 续期 / 撤销主流程，客户端身份识别
internal/store/               目标库适配器（含内存 stub）与凭据缓存
config/policies/              示例角色策略
docs/lease-design.md          设计说明（正确行为）
```

## 构建与测试

```sh
go build ./...
go test ./...
```

## 本地运行

1. 生成开发用证书（会写入 `tmp/tls/`，该目录已在 `.gitignore` 中忽略）。客户端证书的 DNS SAN 形如
   `db-readonly.ns`，服务按 §2.2 把它解析为 `db-readonly@ns`；若还要带上 SPIFFE URI SAN，可追加
   `-uri-workload db-readonly@ns`：

   ```sh
   go run ./cmd/credlease-vend-keygen -out tmp/tls -workload db-readonly@ns
   ```

2. 启动服务：

   ```sh
   go run ./cmd/credlease-vend \
     -addr :8443 \
     -policy-dir config/policies \
     -tls-cert tmp/tls/server.pem \
     -tls-key tmp/tls/server-key.pem \
     -client-ca tmp/tls/ca.pem
   ```

3. 申请一份租约：

   ```sh
   curl --cacert tmp/tls/ca.pem \
        --cert tmp/tls/client.pem --key tmp/tls/client-key.pem \
        -X POST https://localhost:8443/v1/leases \
        -d '{"role":"db-readonly","ttl":"30m"}'
   ```

   续期：`POST /v1/leases/<lease_id>/renew`，撤销：`POST /v1/leases/<lease_id>/revoke`。

服务默认注册两个内存适配器（`primary`、`analytics`），不会连接真实数据库；
接入真实目标库时实现 `store.Adapter` 并在启动时注册即可。
