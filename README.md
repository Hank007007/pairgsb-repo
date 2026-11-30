# respgrate

多租户缓存前面的 Redis 网关。业务侧 SDK 通过 HTTP 发送结构化命令，respgrate 负责：

1. 给 key / pattern 加上当前租户的前缀（作用域）；
2. 把结构化命令编码成 RESP 字节流发给上游 Redis；
3. 把上游回包解码成 JSON 返回给 SDK，并把上游错误映射成稳定的错误码。

```
SDK ──HTTP JSON──▶ respgrate ──RESP──▶ Redis
                     │
                     ├─ src/keys/    作用域与 key 校验
                     ├─ src/ops/     命令构造 / 回包整形
                     ├─ src/wire/    RESP 编解码
                     └─ src/api/     HTTP 入口
```

## 目录

| 路径 | 说明 |
|---|---|
| `src/wire/encode.js` | `encodeCommand`、`encodeBulk`、`byteLen` |
| `src/wire/decode.js` | `decodeReply` |
| `src/keys/scope.js` | `scopeKey`、`scopePattern`、`assertSafeKey` |
| `src/ops/build.js` | `buildOp` |
| `src/ops/reply.js` | `adaptReply` |
| `src/api/handler.js` | `handle` |
| `docs/` | 线格式、key 空间、回包、上限、事故记录、设计说明 |
| `fixtures/batches/` | 真实 SDK 请求样例 |
| `fixtures/replies/` | 上游回包字节样本 |
| `demo/replay.js` | 把样例请求编码后的字节流按可读形式打印 |
| `test/` | `node:test` 测试 |

## 运行

```sh
node --test          # 跑测试
node demo/replay.js  # 打印 fixtures/batches 的编码结果
```

只依赖 Node.js 内置模块（需要 Node 18 及以上），不会连接真实 Redis。`fixtures/replies/` 下的字节样本可以直接喂给 `decodeReply`。

## 约定

- 上游连接对象由调用方注入，形态为 `{ send(bytes): Promise<Buffer> }`；
- `handle(req, upstream)` 的 `req` 包含 `tenant` 和 `body`（字符串、Buffer 或可读流）；
- 返回值形态为 `{ status, body }`，`body` 总是 JSON 可序列化的对象。

规范以 `docs/` 下的五份文档为准；`docs/design.md` 描述端到端的设计意图和应当成立的行为。
