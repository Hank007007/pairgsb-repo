# 设计说明

本文件说明 iamweave 各组件应当表现出的行为，作为实现与回归比对的依据。具体实现见 `internal/`。

## 1 组件边界

| 组件 | 输入 | 输出 |
|---|---|---|
| `policy.LoadPolicy` | 策略 id、YAML 字节 | `*Policy` 或加载错误 |
| `policy.ExpandVars` | 字符串、请求上下文 | 展开后的字符串 |
| `policy.EvalCondition` | 条件块、请求上下文 | 真假 |
| `policy.MatchAction` | 动作模式、具体动作 | 真假 |
| `policy.MatchResource` | 资源模式、资源 ARN | 真假 |
| `arn.Parse` / `arn.ResourceParts` | ARN 字符串 | 分段 |
| `authz.Evaluate` | 请求 + 全部策略层 | 结论 |
| `authz.DecisionCache` | 请求 + 结论 | 命中/未命中 |

## 2 正确行为

### 2.1 加载

- 只接受 `docs/policy-format.md` §1.2 列出的顶层键、§1.3 列出的语句键。多出未知键即整份拒绝。
- `Effect` 只能是 `Allow` 或 `Deny`；其它取值整份拒绝，不得默认为 `Allow`。
- 每条语句必须提供 `Action` 或 `NotAction` 之一，且二者不同时出现。缺失即整份拒绝，不得补 `*`。
- `Resource` 与 `NotResource` 不同时出现。`Resource` 缺省只在动作不针对具体资源时成立；加载器不得把所有缺失 `Resource` 的语句静默补成 `*`。
- `Version` 若出现，只能取 `2012-10-17` 或 `2008-10-17`。
- 条件操作符名必须在支持列表内。
- 错误信息带策略 id 与语句序号。

### 2.2 变量展开

- `${key}` 在**比较之前**以请求上下文中同名键的取值替换，可用于 `Action`、`Resource`、`Condition` 的策略值。
- 键不存在时占位保留原样。
- `NotAction`、`NotResource` 不展开。

### 2.3 条件求值

逐项满足 `docs/conditions.md`：

- `ForAnyValue:`：键存在且至少一个请求取值满足。
- `ForAllValues:`：键存在且全部请求取值满足；键缺失为空真，即假。
- `...IfExists`：键缺失时为真；键存在时按去掉后缀的操作符比较。
- `IpAddress` / `NotIpAddress`：按 CIDR 判断成员关系，不是字符串前缀。
- `ArnLike` / `ArnNotLike`：两侧按 ARN 分段比较，通配不跨 `:`。
- `StringLike` / `StringNotLike`：纯通配，不解析 ARN。
- `Null`：策略值 `"true"` 表示要求键不存在；`"false"` 表示要求键存在。
- 取反类操作符在列表上表示「与每一项都相反」。

### 2.4 动作与资源匹配

- 动作大小写不敏感。
- 资源大小写敏感。
- `*` 匹配零个或多个任意字符，含 `:` 与 `/`；`?` 恰好一个；`**` 等价于 `*`；模式任意位置都可有通配。
- 资源按 ARN 六段比较，空段只与空段相等。
- `Parse` 遇段数不为六的输入返回错误；`ResourceParts` 同样只接受六段。
- 资源模式不是合法 ARN 时退化为整串通配比较。

### 2.5 多层合并

1. 任一出现命中的 `Deny` → `Deny`，返回该语句 id。
2. SCP：无 SCP 的账号视为无授权；有 SCP 时，动作必须被至少一条 SCP `Allow` 命中。
3. 边界与会话策略：不存在视为无上限；存在则必须被其中一条 `Allow` 命中。多个上限层同时存在时逐层求交。
4. 身份策略 `Allow` 与资源策略 `Allow` 为或关系；任一命中即允许。
5. 无命中 → 隐式拒绝，`matchedPolicyId` 为空串。
6. 允许时 `matchedPolicyId` 指向使其成立的那条语句。

### 2.6 缓存

- 键覆盖主体、动作、资源、完整上下文、策略集版本。
- 版本变化后旧条目不再命中。
- 上下文任一取值不同即视为不同请求。

### 2.7 审计

- 每次判定一行 JSON，字段见 `docs/audit.md` §2。
- 不写上下文取值，只写上下文键名。
- 写失败不影响结论。

## 3 不变量

- 所有导出的函数名与签名稳定。
- 策略一旦加载成功，判定过程不再修改策略对象。
- `Evaluate` 在策略集为空时返回错误而不是放行。
