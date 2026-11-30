# varyloom

varyloom 是 SaaS 后台前面的一台共享 HTTP 缓存。CDN 回源的所有请求先经过它：
它决定一条响应能否进入缓存、缓存键由什么构成、命中之后 `Age` 如何计算、条目过期后
如何回源校验，以及资源下线时如何清理。

后端是与这台缓存同机部署的、服务几十个租户的 API。响应里会带 `Vary`、
`Cache-Control`、`Set-Cookie`、`Authorization` 的各种组合。在共享缓存里，
把 A 租户的响应交给 B 租户一次，或把带 `Set-Cookie` 的响应缓存下来，都是一次
真实的越权读。因此本仓库的行为口径以 `docs/` 下的四份文档为准。

## 目录

```
docs/            行为口径（缓存键、可缓存性、清理、历史事故）
src/http/        报文解析：headers.js、response.js
src/cache/       键、策略、存储：key.js、policy.js、store.js
src/edge/        请求流：proxy.js
fixtures/        请求/响应样例
demo/serve.js    用样例跑一遍并打印与命中情况
test/            node:test 测试
```

## 运行

```
node --test
node demo/serve.js
```

只使用 Node.js 内置模块，无第三方依赖。

## 文档索引

| 文档 | 内容 |
|---|---|
| `docs/cache-key.md` | 键的组成、头名/头值口径、不可缓存的 Vary |
| `docs/storability.md` | 方法、状态码、指令、凭据请求的可缓存性；新鲜度与 Age |
| `docs/purging.md` | 按完整键与前缀清理、跨租户约束、在途请求 |
| `docs/incidents.md` | 两条已发生的事故记录 |
| `DESIGN.md` | 请求在系统中经过的各个阶段，以及每个阶段的正确行为 |

## 模块职责

- `src/http/headers.js`：把原始头行解析为头集合；值规范化。
- `src/http/response.js`：把回源响应解析为结构化对象（状态、头、`Cache-Control`、是否带 `Set-Cookie` 等）。
- `src/cache/key.js`：由请求与响应推导缓存键。
- `src/cache/policy.js`：判定可缓存性，计算新鲜度。
- `src/cache/store.js`：条目存取与清理。
- `src/edge/proxy.js`：串起上面几块，处理命中、未命中、回源校验。
