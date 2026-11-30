# 策略格式

本文件描述策略文档的语法与加载阶段的校验。

## §1 文档形态

§1.1 策略文件是一份 YAML 文档，顶层为映射。也可以是一个仅含 `Statement` 的映射数组（多策略）。

§1.2 顶层允许的键：`Version`、`Id`、`Statement`。

§1.3 语句数组中的每一项是一条语句，允许的键：`Sid`、`Effect`、`Action`、`NotAction`、`Resource`、`NotResource`、`Condition`。

## §2 语句元素

§2.1 `Effect` 必填，取值只允许 `Allow` 或 `Deny`，大小写敏感。

§2.2 `Action` 与 `NotAction` 二者必居其一，不得同时出现。`Action` 可以是一个字符串或字符串数组。

§2.3 `Resource` 与 `NotResource` 二者至多出现其一。`Resource` 可以是一个字符串或字符串数组。对于不针对具体资源的动作（如 `s3:ListAllMyBuckets`），`Resource` 可以省略，加载后视为 `*`。

§2.4 `Sid` 可选，用于标识语句；不提供时由加载器按策略 id 与序号生成稳定标识。

§2.5 `Condition` 可选，结构见 `docs/conditions.md` §1。

## §3 策略 id

§3.1 每份策略在加载时带一个 id，由调用方给出（例如 `identity:alice-read`、`scp:org-root`）。

§3.2 语句命中的 id 形如 `<策略 id>:<Sid>`。若语句没有 `Sid`，则用生成的稳定序号，形如 `<策略 id>#<n>`，`n` 从 0 起。

## §4 加载阶段校验

§4.1 **整份拒绝。** 出现不认识的 `Effect`、不认识的语句键、缺失必填的语句结构（既无 `Action` 也无 `NotAction`、`Action` 与 `NotAction` 同时出现、`Resource` 与 `NotResource` 同时出现），加载阶段必须拒绝整份策略并返回错误，不得跳过该语句继续加载，也不得为缺失的字段补默认值。

§4.2 `Version` 若出现，只接受 `2012-10-17` 与 `2008-10-17`；其它取值拒绝整份策略。

§4.3 条件操作符名不认识时拒绝整份策略，错误信息应指出操作符名。

§4.4 加载失败时，错误信息应指出策略 id 与语句序号，便于控制台定位。

## §5 示例

```yaml
Version: "2012-10-17"
Statement:
  - Sid: ReadReports
    Effect: Allow
    Action: ["s3:GetObject"]
    Resource: "arn:aws:s3:::team-data/reports/*"
  - Sid: DenyOutsideOffice
    Effect: Deny
    Action: "s3:*"
    Resource: "*"
    Condition:
      NotIpAddress:
        aws:SourceIp: "10.0.0.0/8"
```
