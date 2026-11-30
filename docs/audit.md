# 审计

## 4.1 写入时机

每次登录尝试结束（成功、密码错误、锁定、pepper 缺失）都要写一条审计记录。审计
写入失败不得改变登录结果。

## 4.2 允许的字段

审计记录里只允许出现：

- 用户 id（`user_id`）；
- 理由码（`reason`，取值见 §4.4）；
- 方案名（`scheme`，如 `scrypt` / `sha256` / `pbkdf2` / `none`）。

不允许出现：salt、摘要（digest）、密码明文、密码长度、记录原文、pepper 内容。
`detail` 之类的自由文本字段如果存在，也不得携带上述任何一项。

## 4.3 落盘格式

审计以 JSONL 追加写入审计文件，一行一条。

## 4.4 理由码枚举

```
login_ok
bad_password
user_not_found
locked
pepper_missing
rehash_done
rehash_failed
```

`user_not_found` 只允许出现在审计里；对外（`LoginResult.reason` 与任何外部文案）
必须表现为 `bad_password`。审计只写用户 id，不判断该 id 是否存在。
