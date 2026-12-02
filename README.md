# grantmesh

grantmesh 是内部文档与工单系统的授权服务，使用 ReBAC（关系型访问控制）判定
「某主体对某对象是否具备某权限」。

## 目录

```
cmd/grantmesh/        命令行入口
docs/                 规范、设计说明与越权事件记录
internal/check/       对外检查入口与结果缓存
internal/graph/       权限展开、userset 与通配主体求值
internal/schema/      DSL 解析与写操作校验
internal/tuple/       关系元组存储
schema/               DSL 描述的授权 schema
```

语义以 `docs/rebac-spec.md` 为准；实现目标见 `docs/design.md`。

## 构建与测试

```
go build ./...
go test ./...
```

只依赖 Go 标准库。

## 命令行

默认读取 `schema/grants.schema`，从标准输入接收命令；也可用 `-script` 指定脚本文件。

```
go run ./cmd/grantmesh
```

命令格式：

```
write <object> <relation> <subject>
delete <object> <relation> <subject>
check <object> <permission> <subject>
version
quit
```

示例：

```
$ go run ./cmd/grantmesh
grantmesh ready: 5 types, maxDepth=64, schema version=...
write folder:eng viewer user:alice
ok write folder:eng#viewer@user:alice (tuple version=1)
write document:42 parent folder:eng
ok write document:42#parent@folder:eng (tuple version=2)
check document:42 view user:alice
ok check document:42 view user:alice -> true
version
ok version tuple=2 schema=...
```

对象写作 `type:id`，主体可以是 `user:alice`、`user:*` 或 `group:eng-platform#member`。

## 一致性版本

元组存储维护一个单调的版本号，schema 内容也有独立版本。检查结果缓存以两者作为
一致性依据，具体约定见 `docs/rebac-spec.md` §7.2。
