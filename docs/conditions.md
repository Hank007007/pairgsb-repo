# 条件与变量

本文件描述策略语句中 `Condition` 元素的求值口径，以及 `${...}` 变量的展开规则。

## §1 结构

§1.1 `Condition` 是一个映射：键为操作符名，值为「条件键 → 取值或取值列表」的映射。同一条语句的 `Condition` 下若有多个操作符，必须全部满足（与）。

§1.2 同一操作符下若有多个条件键，也必须全部满足（与）。

§1.3 条件键的取值可以是标量或列表。在多数操作符下，请求上下文里同一键的取值也按列表处理；只要有一对「请求值—策略值」满足即可。

§1.4 条件比较中的字符串一律大小写敏感，`aws:CurrentTime` 按 RFC3339 时刻比较。

## §2 上下文取值

§2.1 请求上下文中的键不存在与键存在但为空字符串是两种不同状态。前者由 `Null` 操作符与 `...IfExists` 后缀区分，后者按普通字符串参与比较。

§2.2 布尔上下文键（如 `aws:MultiFactorAuthPresent`）的取值为字符串 `"true"` / `"false"`。

## §3 操作符

§3.1 `StringEquals` / `StringNotEquals` / `StringLike` / `StringNotLike`：按字符串比较；`StringLike` 的取值是通配模式，通配规则见 `docs/arn.md` §1；`StringLike` 是**纯通配**，不按 ARN 分段。

§3.2 **集合限定符。** 操作符名前可以带 `ForAnyValue:` 或 `ForAllValues:` 前缀：

- `ForAnyValue:` 要求请求上下文里该键至少有一个取值满足条件；键不存在或列表为空时为假。
- `ForAllValues:` 要求该键存在且其**全部**取值都满足条件；键不存在或列表为空时为假。

§3.3 不带限定符的操作符，当策略值是列表时，只要请求值中有一个与列表中某一项满足即算真。

§3.4 **`...IfExists` 后缀。** 操作符名可以带 `IfExists` 后缀（可写为 `StringEqualsIfExists`，也可与集合限定符同时出现）。带此后缀时，若请求上下文中该键不存在，条件为真；若键存在，按去掉后缀后的操作符正常比较。

## §4 常用操作符

§4.1 `IpAddress` / `NotIpAddress`：策略值是 CIDR（如 `10.0.0.0/8`、`2001:db8::/32`）或单个地址。若请求上下文中的取值落在其中任一 CIDR 内，`IpAddress` 为真。非法 CIDR 视为不匹配。

§4.2 `NumericLessThan` / `NumericLessThanEquals` / `NumericGreaterThan` / `NumericGreaterThanEquals`：两侧按数值比较，非数值视为不匹配。

§4.3 `Bool`：两侧按布尔比较，接受 `"true"` / `"false"`。

§4.4 `DateLessThan` / `DateGreaterThan` 等：两侧按 RFC3339 时刻比较。

§4.5 `Null`：判断一个条件键**是否存在**。策略值为 `"true"` 时，键不存在才为真；策略值为 `"false"` 时，键存在才为真。

## §3.5 ArnLike / ArnNotLike

§3.5.1 `ArnLike` 按 ARN 的分段结构比较：两侧都按 `docs/arn.md` §2 解析，分区、服务、区域、账号、资源五段分别用通配规则比较，只有五段全部匹配才为真。

§3.5.2 与 `StringLike` 不同，`ArnLike` 不允许通配符跨越 `:` 段边界。例如 `arn:aws:s3:::bucket/*` 不匹配 `arn:aws:iam::123456789012:role/x`。

### §3.6 IpAddress

见 §4.1。

### §3.7 StringNotLike / StringNotEquals

§3.7.1 取反类操作符在「策略值列表」上的语义是：请求值与列表中**每一项**都满足相反关系时才为真。例如 `StringNotEquals` 带列表 `["a","b"]`，请求值 `"c"` 为真，请求值 `"a"` 为假。

### §3.8 StringLike

`StringLike` 为纯通配比较， §3.1。它不解析 ARN，也不受段边界约束，`*` 可以跨越 `:` 与 `/`。

### §3.9 Numeric

见 §4.2。

### §3.10 Null

见 §4.5。注意 `Null` 的策略值本身也是字符串，`"true"` 与 `"false"` 语义相反。

### §3.11 变量展开

§3.11.1 策略中的字符串可以包含变量占位，形式为 `${键名}`，如 `${aws:PrincipalTag/team}`。展开时用请求上下文中同名键的取值替换整个占位。

§3.11.2 变量在**比较之前**展开，展开后的结果参与后续比较。变量可以出现在 `Action`、`Resource` 与 `Condition` 的取值中。

§3.11.3 `NotAction` 与 `NotResource` 中的变量**不展开**，按字面参与匹配。

§3.11.4 请求上下文中不存在该键时，占位不展开，保留原样，按字面参与比较。

§3.11.5 变量只在策略侧展开，请求上下文中的取值按原样使用。
