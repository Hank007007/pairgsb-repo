# claimthaw

内网统一登录使用的会话信封库。网关把客户端带回的 token 交给 claimthaw，由它解信封、验签名、按 `iss` + `kid` 选密钥、在预算内解压 claims、校验时间窗，产出 `Session` 给下游服务。

## 目录

```
cmd/sessiond/        命令行演示入口
internal/envelope/   base64url 段编解码、解压预算、签名校验
internal/keys/       按 issuer 分命名空间的密钥注册与轮换
internal/session/    信封解析、claim 解析、时间窗、对外 Open
internal/testenv/    测试与演示用的信封构造工具
docs/                信封格式、密钥算法策略、设计说明
```

## 规范

- `docs/envelope.md`：线格式、编码规范化、校验顺序、解压预算、claim 唯一性、`crit`
- `docs/key-policy.md`：密钥命名空间、轮换、算法与密钥类型绑定
- `docs/design.md`：设计说明与行为口径

## 构建与测试

```sh
go build ./...
go test ./...
```

## 演示

`sessiond` 从 JSON 注册表加载密钥，读取一个信封字符串并打印解析出的 `Session`：

```sh
go run ./cmd/sessiond -keys keys.json -token "<envelope>"
# 或从标准输入读取
go run ./cmd/sessiond -keys keys.json < token.txt
```

密钥注册表格式：

```json
{
  "keys": [
    {"iss": "acme", "kid": "v1", "alg": "HS256", "secret": "shared-secret"},
    {"iss": "acme", "kid": "r1", "alg": "RS256", "public_pem": "-----BEGIN PUBLIC KEY-----\n..."}
  ]
}
```

对称密钥也可写成 `"secret_b64"`（标准 base64），便于携带非 UTF-8 字节。

可选参数：`-max-compressed`、`-max-inflated` 控制解压预算。
