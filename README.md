# mailfold

mailfold 是邮件网关里负责**把一封新邮件塞进用户已有会话**的那一层。

它同时做两件相反方向的事：

- **收信侧**：读 `Message-ID`、`In-Reply-To`、`References`、`Subject`、`From`/`To`/`Cc`，
  配合会话表、参与者表、折叠主题索引，决定这封邮件归入哪条 thread。
- **出站侧**：回复或转发时，生成 `In-Reply-To` / `References` 串、选择收件人、
  决定引用原文的层级、生成 `Subject` 与 `Message-ID`。

两侧必须共用同一套「这是同一串 / 我该指回哪封」的判定。任何一侧放宽，
伪造的 `References` 或 `Reply-To` 就能把回复引到别处。

## 规范文档

| 文档 | 内容 |
|---|---|
| [`docs/threading.md`](docs/threading.md) | 标识解析、主题归一化、会话归并、参与者相似度 |
| [`docs/reply-compose.md`](docs/reply-compose.md) | 回复/转发的收件人、引用头、Subject、Message-ID |
| [`docs/address-policy.md`](docs/address-policy.md) | 地址规范化、`+tag`、IDN、发件域白名单 |
| [`docs/design.md`](docs/design.md) | 模块划分与数据流概览 |

规范描述的是**正确行为**，代码以规范为准。

## 目录

```
mailfold/
  thread/
    ids.py          parse_message_ids / parse_in_reply_to / format_references
    subject.py      strip_prefixes / fold
    group.py        Thread / assign_thread
    similarity.py   jaccard
  addr/
    policy.py       canonical_address / allowed_sender_domain
  compose/
    reply.py        pick_recipient / build_reply
    forward.py      build_forward
    header.py       emit_subject / emit_message_id
demo/run.py         读 testdata/mails/ 打印归并结果与生成的头部
testdata/mails/     邮件样本
tests/              pytest 用例
```

## 运行

```bash
python demo/run.py
python -m pytest -q -p no:cacheprovider
```

只依赖标准库与 pytest。
