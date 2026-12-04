# 策略文件字段说明

`policies/tables.json` 是 rowgate 的唯一策略来源。本文件只描述字段含义与
取值约定；行为口径以 `docs/rls-design.md` 为准。

## 顶层字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `version` | integer | 策略版本号。每次重载后版本递增，见 §6.1。 |
| `default` | object | 未在表条目中显式给出的字段，从此处继承。 |
| `tables` | object | 以表名为键的规则集合。键名不区分大小写。 |

## 表条目字段

| 字段 | 类型 | 说明 |
|---|---|---|
| `tenant_column` | string \| null | 承载租户归属的列名。为 `null` 表示该表没有租户列。 |
| `restricted` | boolean | 是否为受限表。受限表对任何角色都不返回行，见 §4.1。 |
| `cross_tenant_roles` | string[] | 允许跨租户读取的角色名（不带命名空间前缀）。 |

## `default` 块

`default` 使用与表条目相同的字段。表条目中缺省的字段取 `default` 中的值。
注意 `default` 描述的是「字段缺省值」，不是「未登记表的处理方式」；未登记表
的处理见 §4.1。

## 示例

```json
{
  "version": 3,
  "default": {
    "tenant_column": null,
    "restricted": false,
    "cross_tenant_roles": []
  },
  "tables": {
    "orders": {
      "tenant_column": "tenant_id",
      "restricted": false,
      "cross_tenant_roles": ["admin", "support"]
    },
    "audit_log": {
      "tenant_column": "tenant_id",
      "restricted": true,
      "cross_tenant_roles": ["admin"]
    }
  }
}
```

上例中 `audit_log` 是受限表：`admin` 虽然列在 `cross_tenant_roles` 中，也不能
跨租户读取它。

## 角色命名

会话中的角色统一带 `role:` 前缀存储（例如 `role:admin`），而策略文件中的
`cross_tenant_roles` 使用不带前缀的角色名（例如 `admin`）。两者比较时应当
按同一表示进行，见 §4.3。
