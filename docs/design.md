# editlock 设计说明

本文说明 editlock 各模块的职责、判定应当遵循的口径，以及模块之间的数据契约。规范条款见 [`docs/op-authz.md`](./op-authz.md)。

## 1. 定位

editlock 是协作文档服务里的操作授权层。编辑器把每次改动作为一条操作发送到网关，网关判定操作者能否在目标节点上执行该操作。这一层只回答「许不许」，不执行文档树的实际变更；通过的操作用来填充变更日志，由下游的文档服务消费。

## 2. 模块职责

```
src/
  authz/
    path.js      路径归一化与包含判断
    grants.js    角色解析：成员、分享链接、撤销条目
    ops.js       角色强度与每种操作的最低角色
  gateway/
    handler.js   操作入口、单条判定、批次处理
    cache.js     判定缓存
  audit/
    log.js       审计日志
  index.js       公共导出
```

### 2.1 `authz/path.js`

负责把客户端提供的节点路径规范成可比较的形式，并回答「节点 A 是否位于子树 B 内」。

- `normalizePath(path)`：把路径规范成段序列的字符串表示。
- `segments(path)`：拆出路径的规范段。
- `isUnder(ancestorPath, nodePath)`：判断包含关系。

包含判断的语义是**段级前缀**：祖先路径的规范段序列必须是目标路径规范段序列的前缀，且逐段完全相等。节点自身包含在自身子树内。两个不同的数字段（例如 `1` 与 `10`）不构成包含关系。

路径来自客户端，因此进入包含判断前必须消除编码与相对段的干扰，使同一个逻辑节点只有一种参与比较的表示。`docs/op-authz.md` §3.1 给出了需要支持的具体形态。

### 2.2 `authz/grants.js`

负责读取一份授权照，合成操作者在某个节点上的角色。授权快照包含：

| 字段 | 类型 | 说明 |
|---|---|---|
| `members` | `{ [actor]: role }` | 成员角色 |
| `shares` | `Array<{ docId, grantee, role, path, expiresAt }>` | 分享授权 |
| `revocations` | `Array<{ docId, actor, path }>` | 撤销条目 |
| `version` | `number` | 单调递增的授权版本 |

`resolveRole(grants, actor, docId, path, now)` 返回合成结果。合成规则：

1. 成员身份给出的角色与所有命中该节点的有效分享授权角色一起参与合成；有效期按 `expiresAt` 与 `now` 的毫秒比较判定。
2. 多个来源同时存在时，取其中**最弱**的角色。这样一条只读分享链接不会把一个人抬到编辑者以上。
3. 撤销条目针对「操作者 + 子树」；若目标节点落在任一撤销子树内，该操作者在整棵子树上的授权都不成立。撤销只影响它登记的那棵子树。
4. 合成结果用于驱动最终的允许/拒绝判定。

辅助函数 `createGrants`、`addShare`、`addRevocation`、`setMember` 在修改授权快照时递增 `version`。

### 2.3 `authz/ops.js`

维护角色强度表 `viewer < commenter < editor < owner`，以及操作到最低角色的映射：

| 操作 | 最低角色 |
|---|---|
| `view` | `viewer` |
| `comment` | `commenter` |
| `insert` / `delete` / `setAttr` | `editor` |
| `setRole` / `removeRole` | `owner` |

`roleAtLeast(role, minimum)` 是唯一的「够不够」判断入口。

### 2.4 `gateway/handler.js`

网关持有授权快照、审计日志、判定缓存以及一个可注入的时钟。

- `decide(actor, docId, type, path)`：纯判定，返回结论对象（是否允许、合成角色、最低角色、目标节点、操作类型）。结论可在缓存中复用，复用必须建立在输入完全一致的前提上。
- `handleOp(op)`：单条操作的入口。判定针对操作的目标节点，写一条审计记录，通过则进入变更日志。
- `handleBatch(ops)`：批次入口。批次内任意一条被拒则整个批次不生效；同时写一条批次审计记录。

判定所依据的目标节点在单条路径与批次路径上保持一致。客户端额外提供的字段不应改变「判定针对哪个节点」这件事。

### 2.5 `gateway/cache.js`

`DecisionCache` 保存判定结论。键的设计要能区分不同的判定场景，否则会把一个场景的结论错误地应用到另一个场景。缓存只做加速，不承担正确性；任何一次读都必须能对应到产生它的完整输入。

### 2.6 `audit/log.js`

内存审计日志。`record(entry)` 追加一条记录并补上时间戳；`entries()` / `forDoc(docId)` 返回副本。被拒的操作和因单条越权而整批被拒的批次都需要落记录，便于事后追溯。

## 3. 判定流程

单条操作：

1. 确定判定目标节点。
2. 查缓存；命中且键完整时直接返回。
3. 调用 `resolveRole` 合成角色。
4. 用 `requiredRoleFor` 取最低角色，用 `roleAtLeast` 判断是否允许。
5. 写缓存、写审计。
6. 允许则进变更日志，否则返回拒绝。

批次：

1. 依次判定每条操作。
2. 只要出现拒绝，批次整体不生效，变更日志不增加任何条目。
3. 写批次审计记录，体现批次是否生效以及拒绝数量。

## 4. 数据契约

操作消息字段（对外稳定，不随实现变化）：

| 字段 | 说明 |
|---|---|
| `opId` | 操作 id |
| `docId` | 文档 id |
| `actor` | 操作者 |
| `type` | `insert` / `delete` / `setAttr` / `comment` |
| `path` | 目标节点路径 |
| `parentPath` | `setAttr` 的属性宿主路径 |
| `seq` | 客户端序号 |

判定结论对象：

| 字段 | 说明 |
|---|---|
| `allowed` | 是否允许 |
| `role` | 合成角色 |
| `requiredRole` | 该操作要求的最低角色 |
| `path` | 判定所针对的节点 |
| `type` | 操作类型 |

## 5. 约束

- 只依赖 Node 内置模块。
- 公开签名稳定：`createGateway(options)`、`Gateway#decide/handleOp/handleBatch`、`resolveRole`、`isUnder`。
- 现有测试覆盖正常路径，新增行为应通过直接调用模块来验证，不依赖改动既有测试。
