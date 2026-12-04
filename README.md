# gatepost

gatepost 是一个面向运维的 SSH 访问代理示例：工程师凭 SSO 会话向它申请一张短命的 SSH 用户证书，持证书连接跳板机，跳板机按 `config/roles.json` 中的角色表决定本次连接放不放，并负责吊销与审计。

CA 是一对内存中的 ed25519 测试密钥，证书通过 `golang.org/x/crypto/ssh` 签发。除此之外不依赖第三方包。

## 目录

```
cmd/gatepost/          命令行入口roles / demo
config/roles.json      角色表
docs/ssh-access.md     访问规范
docs/design.md         设计说明
docs/incident-reports.md  事故复盘
internal/ca/           签发（sign.go）与信任（trust.go）
internal/role/         角色表加载（load.go）与展开（expand.go）
internal/bastion/      判定（authorize.go）、会话（session.go）、缓存（cache.go）、吊销（revoke.go）
internal/audit/        审计日志
```

## 运行

```
go test ./...
go run ./cmd/gatepost roles
go run ./cmd/gatepost demo
```

`demo` 会依次演示签发、授权、吊销、会话复核与角色表重载，打印每一步的实际结果，可用来观察系统当前的行为。
