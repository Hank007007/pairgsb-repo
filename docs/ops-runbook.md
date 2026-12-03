# 运维手册

## 1. 服务概览

secretroll 负责 client secret 的签发、轮换、撤销与校验。存储层管理 client 与
secret version 的生命周期；audit 模块单独落盘审计记录。

## 2. 日常操作

### 2.1 签发

新应用注册后调用 `createClient()`，返回 `clientId` 和一次性的明文 secret。

### 2.2 轮换

调用 `rotate(clientId)`。调用方会拿到新的明文 secret，需要在重叠窗口内完配置
切换。

### 2.3 撤销

调用 `revokeClient(clientId)`。用于凭据泄露或应用下线。

## 3. 事故处理

### 3.1 怀疑 secret 泄露

1. 立即 `revokeClient()` 涉事 client；
2. 检查审计中该 client 的轮换历史；
3. 重新注册应用。

### 3.2 校验大量失败

先确认是否刚发生过轮换或撤销，再看 token 端点的错误码分布。

### 3.3 审计文件检查

审计文件为 JSON Lines，每行一条记录。排障时可以用 `jq` 过滤，但不要把整行贴到
公开渠道。

### 3.4 撤销后的 client

撤销是终态。撤销后的 client 不允许再发起轮换；即使调用方持有看起来有效的新
secret，也不能通过校验。遇到「已撤销但仍在轮换」的告警，按凭据泄露处理，检查
调用链上是否存在绕过 `revokeClient()` 的直接存储写入。
