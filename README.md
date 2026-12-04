# editlock

协作文档服务里的操作授权层。编辑器把每次改动作为一条操作提交到服务端，网关判断操作者能否在目标节点执行该操作；通过的操作进入变更日志，被拒的批次整体不生效。

## 运行

```sh
node --test
```

只需要 Node.js（>= 18），不安装任何第三方依赖。

## 目录

```
docs/
  op-authz.md          授权口径（角色合成、撤销、路径、批次、缓存、审计）
  incident-reports.md  两次线上事故记录
  design.md            设计说明
src/
  authz/path.js        路径归一化与子树包含判断
  authz/grants.js      成员角色、分享链接、撤销条目合成
  authz/ops.js         角色强度与每种操作的最低角色
  gateway/handler.js   操作入口、单条判定、批次处理
  gateway/cache.js     判定缓存
  audit/log.js         审计日志
  index.js             公共导出
test/                  node:test 用例
```

## 操作消息

| 字段 | 说明 |
|---|---|
| `opId` | 操作 id |
| `docId` | 文档 id |
| `actor` | 操作者 |
| `type` | `insert` / `delete` / `setAttr` / `comment` |
| `path` | 目标节点路径 |
| `parentPath` | `setAttr` 的属性宿主路径 |
| `seq` | 客户端序号 |

## 示例

```js
const { createGrants, addShare, createGateway, AuditLog } = require('./src');

const grants = createGrants({ members: { 'u-1': 'owner' } });
addShare(grants, {
  docId: 'doc-1',
  grantee: 'u-2',
  role: 'commenter',
  path: 'body/2/section/14',
  expiresAt: Date.now() + 60_000,
});

const gateway = createGateway({ grants, audit: new AuditLog() });

gateway.handleBatch([
  { opId: 'op-1', docId: 'doc-1', actor: 'u-2', type: 'comment', path: 'body/2/section/14', parentPath: null, seq: 1 },
]);
```
