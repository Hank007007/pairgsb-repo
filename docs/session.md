# session.md — challenge 与会话

本文件规定 challenge 的生命周期、绑定关系与 discoverable 凭据的 userHandle 规则。

## 1.1 challenge 的签发与有效期

- challenge 由服务端随机生成，随 ceremony 下发给客户端。
- 有效期 5 分钟，从签发时刻起算。超过有效期的 challenge 必须被拒绝。
- challenge 绑定发起 ceremony 的 `user` 与用途：
  - 用途取 `register` 或 `login`；
  - 一个 challenge 只能在其定的用户与用途下被消费。
- 同一用户在同一用途下可以同时存在多个未消费的 challenge（例如两个标签页各自
  发起登录）。它们彼此独立，不能互相覆盖。

## 1.2 消费语义

- challenge 只能被消费一次。
- 消费发生在服务端对一次 ceremony 做出最终判断之时，无论该判断是成功还是失败，
  该 challenge 都视为已消费，之后对同一 challenge 的重放必须被拒绝。
- 并发场景下，同一个 challenge 至多只有一个请求能成功消费它；其余请求必须失败。

## 1.3 discoverable 凭据的 userHandle

对于 discoverable（resident）凭据，客户端在断言中提交的 `userHandle`：

- 若凭据注册时保存了 `userHandle`，则断言提交的 `userHandle` 必须与其逐字节相等；
- 不一致时拒绝。

## 1.4 会话签发

仅在整条断言校验（clientData、challenge、origin、rpIdHash、flags、签名、计数器、
userHandle）全部通过后，才签发登录会话。
