# authdata.md — authenticatorData

本文件规定认证器数据（`authenticatorData`）的二进制布局与各标志位的语义。

## 4.1 rpIdHash

`authenticatorData` 的前 32 字节是 `rpIdHash`，必须等于 `SHA-256(rpID)` 的结果。
RP ID 是公司根域（例如 `example.com`）。比较必须是对 32 字节的整段比较；
对不上的数据一律拒绝，不能降级为「记录后继续」。

## 4.2 布局

```
offset  length  field
0       32      rpIdHash
32      1       flags
33      4       signCount（大端 uint32）
37      ...     attestedCredentialData（仅当 AT=1）
...     ...     extensions（仅当 ED=1）
```

`signCount` 的位置恒为 33—36；位于其后的可选段影响的是段本身与末尾边界，
不会移动 `signCount` 的起始偏移。解析时必须依据标志位决定后续数据如何切分。

## 4.3 flags

一个字节中已定义的位置：

| bit | 名称 | 语义 |
|-----|------|------|
| 0x01 | UP | 用户在场（User Present）。必须为 1。 |
| 0x04 | UV | 用户验证（User Verified）。是否要求由账号策略决定。 |
| 0x40 | AT | 带有 attested credential data。 |
| 0x80 | ED | 带有 extension data。 |

- UP 必须为 1，否则拒绝，属于客户端错误。
- UV 是否必须为 1 取决于该账号的 UV 策略：策略要求 UV 时 UV 必须为 1；
  策略不要求时 UV 为 0 或 1 均可。
- 其余未定义位不参与校验。

## 4.4 signCount 读取

`signCount` 为 33—36 偏移处的大端 uint32。取值与校验规则见 `credentials.md` §2.4。
无论 AT、ED 如何组合，`signCount` 都从同一偏移读取；AT/ED 只决定该偏移之后
数据如何解释。

## 4.5 attestedCredentialData 与 extensions

- AT=1 时，`signCount` 之后是 attested credential data：
  - 16 字节 AAGUID；
  - 2 字节大端 credentialIdLength；
  - credentialIdLength 字节 credentialId；
  - 剩余部分为 COSE 公钥（CBOR 编码）。
- ED=1 时，在上述数据（若 AT=0 则为 `signCount`）之后是扩展段：
  - 按 CBOR 解析的 extension map。
- AT 与 ED 可以同时为 1；此时顺序固定为 attested credential data 在前、extensions 在后。
- 若标志位声明的段超出实际数据长度，解析失败，属于客户端错误。

## 4.6 断言时的数据形态

断言（`webauthn.get`）的 `authenticatorData` 通常不含 attested credential data；
AT 一般应为 0。若断言数据声明了 AT=1，解析仍须按上述布局进行，且后续签名校验
使用原始字节，不得因为「预料之外的段」而错位。

## 4.7 计数器规则

signCount 的回退、零值与落库规则见 `credentials.md` §2.4。
