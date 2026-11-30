# mailfold 设计说明

本文说明模块划分、数据流与各层之间的约定。**行为口径**以三份规范为准：

- `threading.md` —— 收信侧的解析与归并
- `reply-compose.md` —— 出站侧的头部与正文生成
- `address-policy.md` —— 地址规范化与域策略

本文不重复规范条文，只说明这些条文落在哪些模块、彼此如何衔接。

---

## 1. 数据流

```
             ┌──────────────── 收信 ────────────────┐
 原始邮件 ──▶│ 解析身份字段 (thread/ids.py)          │
             │   ├─ Message-ID / In-Reply-To         │
             │   └─ References                       │
             │ 主题归一化 (thread/subject.py)        │
             │ 地址规范化 (addr/policy.py)           │
             │ 归并判定   (thread/group.py)          │
             │   ├─ References 命中                  │
             │   ├─ 折叠主题命中                     │
             │   └─ 参与者 Jaccard (thread/similarity.py)
             └───────────────────┬───────────────────┘
                                 ▼
                             Thread 表
                                 │
             ┌──────────────── 出站 ────────────────┐
             │ 选收件人   (compose/reply.py)         │
             │ 生成头部   (compose/header.py)        │
             │ 组引用正文 (compose/forward.py)       │
             └───────────────────────────────────────┘
```

一条消息进入系统后只有一个身份（`Message-ID`），只能属于一条会话；
出站消息的父指针必须指回收信侧判定出的那一条会话中的消息。

---

## 2. 模块职责

### `mailfold/thread/ids.py`

消息标识的唯一解析入口。`parse_message_ids` 负责把任意头部值变成干净的标识列表；
`parse_in_reply_to` 复用同一套判定但要的是"第一个"而不是"最后 20 个"；
`format_references` 是唯一的出站拼装入口。

**约定**：compose 层不得自己切分或拼接标识串，必须经过这里，
否则收信侧与出站侧对"什么算一个合法标识"会分叉。

### `mailfold/thread/subject.py`

`strip_prefixes` 只负责剥前缀，`fold` 负责比较用的归一化。
两者是两步流水线，顺序不可交换：先剥、再折。
折叠只处理 ASCII 大小写与空白，非 ASCII 的大小写保留。

### `mailfold/thread/group.py`

会话表与归并判定。`assign_thread` 按 `threading.md` §4.1 的优先级依次尝试
References、折叠主题、参与者相似度，最后新建。
每次成功归并都要把新邮件的参与者与主题并入会话的索引（§4.4）。

### `mailfold/thread/similarity.py`

纯函数 `jaccard`。调用方负责先把地址规范化成参与者键。

### `mailfold/addr/policy.py`

`canonical_address` 是把"原文地址"变成"比较用键"的唯一入口：
显示名剥离、`+tag` 剥离、域 UTS46 化都在这里完成。
`allowed_sender_domain` 使用同一套域归一化后再与白名单比较。

**约定**：任何地方只要比较地址（参与者集合、白名单、去重），都必须用规范键；
投递地址本身保持原样。

### `mailfold/compose/reply.py`

`pick_recipient` 决定回复发给谁：`Reply-To` 优先，但它必须过白名单；
否则回退 `From`；都不行就是不可投递。
`build_reply` 组装头部，`In-Reply-To` / `References` 走 `thread/ids.py`，
`Subject` 走 `compose/header.py`，`Cc` 默认不出现。

### `mailfold/compose/forward.py`

`build_forward` 生成引用头与引用正文。引用头只含 `From`/`To`/`Date`/`Subject`，
且每个值要防止换行注入；正文逐行加引用标记。

### `mailfold/compose/header.py`

`emit_subject` 对同一输入幂等；`emit_message_id` 把会话根 ID 编进结果以便按根追踪。

---

## 3. 跨层约定

1. **单一解析入口**：标识解析只在 `thread/ids.py`，地址解析只在 `addr/policy.py`。
2. **比较用键 vs 投递值**：规范化产出的是键，不是发信地址。
3. **失败要显式**：不可投递、地址非法、头部残缺都要有明确的返回值或异常，
   不能静默降级成"发出去但少了字段"。
4. **不可信输入**：所有头部都可能被伪造；解析不得因畸形输入崩溃，
   畸形片段丢弃，其余照常处理。

---

## 4. 演示与样本

`demo/run.py` 读取 `testdata/mails/`，按文件名顺序喂给 `assign_thread`，
打印每条样本归入的会话，再对最后一条样本生成回复与转发头部
样本覆盖：根消息、带 `In-Reply-To` 的回复、References 中混入垃圾的回复、
带外部 `Reply-To` 的回复、带 `Cc` 与伪造正文头的转发、带 `+tag` 的外部主题回复。
