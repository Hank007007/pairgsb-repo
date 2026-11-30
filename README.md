# passfence

passfence 是公司无密码登录服务中的 WebAuthn 依赖方（Relying Party）。它负责：

- 为内部管理台、两个第三方 App 和一个命令行客户端签发与校验 WebAuthn ceremony；
- 在注册时保存凭据的 COSE 公钥、算法、signCount、transports、UV 策略和 userHandle；
- 在登录时校验浏览器提交的 `clientDataJSON`、`authenticatorData`、`signature` 与
  `credentialId`，并对上会话中尚未使用的 challenge，通过后签发登录会话。

RP ID 固定为公司根域，允许的 origin 是一张表（scheme、host、port 全等比）。

## 目录结构

```
internal/webauthn/     clientData、authenticatorData、COSE 与断言校验
internal/session/      challenge 的签发与消费
internal/registry/     凭据注册表（查询、计数推进、最近使用时间）
internal/cbor/         最小 CBOR 编解码（仅覆盖本项目所需的确定长度类型）
docs/                  行为规范
testdata/ceremonies/   固定测试向量
```

## 构建与测试

```sh
go build ./...
go test ./...
```

仅使用 Go 标准库。

## 规范

实现必须遵守以下文档：

- [`docs/ceremony.md`](docs/ceremony.md)：ceremony 与 clientData 规则
- [`docs/authdata.md`](docs/authdata.md)：authenticatorData 的结构与标志位
- [`docs/credentials.md`](docs/credentials.md)：算法白名单、签名与计数器规则
- [`docs/session.md`](docs/session.md)：challenge 生命周期与 discoverable 凭据
- [`docs/errors.md`](docs/errors.md)：错误分类与对外错误码

总体设见 [`DESIGN.md`](DESIGN.md)。
