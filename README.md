# sealbox

sealbox 是运维平台的 env 注入前端：发布流水线在 pod 起来之前调用它，把一份
租户的 KMS 密文清单解密成 `KEY=VALUE` 形式的 env 文件，交给注入器；同时导出
一份脱敏视图给控制台。

```
清单 (JSON)  ── parse ──►  条目
                              │
                              ├─ 解封密文（AES-GCM）──► 值
                              ├─ 校验信封字段与清单声明
                              ├─ 判定 reader ⊆ 租户 ACL
                              ├─ 校验变量名 / 值 / 唯一性
                              ▼
                   env 内容（原子落盘） + 脱敏视图
```

## 目录

| 路径 | 作用 |
|---|---|
| `internal/envelope/` | 密文信封：AAD、解封、明文信封解析、fixture 封存辅助 |
| `internal/render/` | env 渲染、变量名校验、值的校验、原子落盘 |
| `internal/access/` | reader 与租户 ACL 的归属判定、脱敏 |
| `internal/pipeline/` | 清单解析与整条流水线 `Run` |
| `demo/run/` | 用 `fixtures/` 跑一遍，打印 env 与脱敏视图 |
| `fixtures/` | 样例密文与清单（固定 key 预封） |
| `docs/` | 各环节的行为规范 |

## 运行

```sh
go run ./demo/run
go test ./...
```

`fixtures/` 里的密文用 `envelope.FixtureKey()` 预先封好，测试与 demo 用同一
份 key 解封，不需要外部 KMS。

## 规范

`docs/` 下的四份文档描述各环节的**正确行为**，是评审的对照口径：

- `docs/envelope.md` — 明文信封字段、AAD 绑定、清单内唯一性
- `docs/rendering.md` — env 文件格式、变量名与值校验、原子落盘
- `docs/access.md` — reader/ACL 归属判定、脱敏视图、错误信息内容
- `docs/incidents.md` — 三条历史事故记录

文档只规定行为，不给出实现。
