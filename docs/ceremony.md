# ceremony.md — ceremony 与 clientData

本文件规定注册（registration）与断言（assertion）两种 ceremony 对客户端数据的处理口径。

## 3.1 clientData.type

`clientDataJSON` 中的 `type` 字段表明本次 ceremony 的用途：

- 注册 ceremony 只接受 `webauthn.create`；
- 断言 ceremony 只接受 `webauthn.get`；
- 其他值一律拒绝，返回客户端错误。

服务端不因为某个 `type` 在另一种 ceremony 中「看起来合法」而放行。

## 3.2 challenge

`clientDataJSON` 中的 `challenge` 字段必须与本次会话签发出去的那串逐字节相等
（经过 base64url 编码后按字符串比较，不忽略长度、大小写或填充差异）。

challenge 只能使用一次：无论随后的校验成功还是失败，只要服务端针对该 challenge
完成了一次消费，它就不能再次被接受。重放的断言必须被拒绝。

## 3.3 会话绑定

challenge 绑定到发起 ceremony 的 `user` 与用途（`register` / `login`）。
一个为注册签发的 challenge 不能用于登录，反之亦然；一个用户的 challenge 不能被
另一个用户消费。

## 3.4 origin

`clientDataJSON.origin` 必须与允许的 origin 表中的某一项完全一致：

- 比较按 scheme、host、port 三段进行，全部相等才算匹配；
- 不做前缀、后缀或子串匹配；
- `https://app.example.com.evil.com` 与 `https://app.example.com` 是两个不同的 origin；
- 端口缺省时按 scheme 的默认端口归一化（`https` → 443，`http` → 80）。

## 3.5 type 与 challenge 的比较时机

两者都属于 `clientData` 的校验步骤。challenge 的「是否已签发、是否已用过」还依赖
会话状态，见 `session.md`。

## 3.6 客户端参数

`state`、`txAuthSimple`、`txAuthGeneric` 等客户端自定义参数由客户端自行维护，
服务端不读取、不比较、不持久化。服务端只依赖本文件中列明的字段。

## 3.7 clientDataJSON 解析

`clientDataJSON` 是 JSON 对象，至少包含 `type`、`challenge`、`origin` 三个字符串字段。
未知字段必须被忽略；类型不符或缺少必填字段属于客户端错误。
