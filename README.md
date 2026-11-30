# hashmigrate

公司内网统一账号的凭据库。库里同时保存着三个年代写出的记录：

- `sha256$<salt>$<digest>` —— 最早的加盐 SHA-256；
- `pbkdf2$<salt>$<iterations>$<digest>` —— 五年前的 PBKDF2；
- `scrypt$<salt>$<n>$<r>$<p>$<pv>$<digest>` —— 当前的 scrypt（早期记录可能缺 `pv` 段）。

登录成功的那一刻，库会把记录顺手升级到当前策略，而不是等下一次批量迁移。

## 目录

```
hashmigrate/
  config.py      Config：pepper 环 + 当前签发策略
  records.py     PasswordRecord、encode、decode
  hashing.py     hash_password、check_password
  policy.py      needs_rehash、should_lock、record_failure
  store.py       CredentialStore（load / save）
  login.py       authenticate
  audit.py       audit.Record 与 JSONL 追加写入
  errors.py      PepperMissing
docs/            五份规范（策略、验证流程、迁移、审计、事故）
fixtures/        演示用记录库
demo/            login_demo.py
tests/           pytest
```

## 规范

实现口径只以 `docs/` 下五份文档为准：`hash-policy.md`、`verify-flow.md`、
`migration.md`、`audit.md`、`incidents.md`。`docs/design.md` 是设计说明，描述的是
正确行为，不是现状。

## 运行

```
python -m pytest -q -p no:cacheprovider
python demo/login_demo.py
```
