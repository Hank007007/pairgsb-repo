# iamweave

iamweave 是内部云控制台的授权求值器：给一个主体、动作、资源 ARN 和一组请求上下文，返回 `allow` / `deny` 以及命中的策略 id。策略分身份策略、权限边界、资源策略、SCP、会话策略五层，另有一条审计旁路。

## 目录

```
docs/               求值、ARN、条件、审计口径
internal/arn        资源 ARN 解析
internal/policy     策略加载、动作/资源匹配、条件求值、变量展开
internal/authz      多层合并、边界求交、结论缓存
internal/audit      审计行输出
testdata/policies/  样例策略
```

## 用法

```go
pol, err := policy.LoadPolicy("identity:alice", src)
if err != nil {
    return err
}

ev := &authz.Evaluator{
    Policies: []*authz.PolicySet{{
        Version:          "v1",
        IdentityPolicies: []*policy.Policy{pol},
        AccountHasSCP:    true,
        SCPs:             scps,
    }},
    Cache: authz.NewDecisionCache(),
    Audit: audit.NewWriter(os.Stdout),
}

d, err := ev.Evaluate(authz.Request{
    Principal: "user:alice",
    Action:    "s3:GetObject",
    Resource:  "arn:aws:s3:::demo/reports/q1.csv",
    Context: policy.Context{
        "aws:PrincipalTag/team":       {"platform"},
        "aws:SourceIp":                {"10.1.2.3"},
        "aws:MultiFactorAuthPresent": {"true"},
    },
    Account: "123456789012",
    Source:  "console",
})
```

## 口径

求值与匹配的全部口径见 `docs/`：

- `docs/evaluation.md`：合并规则、顺序、缓存
- `docs/arn.md`：ARN 结构与通配
- `docs/conditions.md`：条件操作符与变量
- `docs/policy-format.md`：策略语法与加载校验
- `docs/audit.md`：审计行

## 测试

```
go test ./...
```

## 依赖

仅 `gopkg.in/yaml.v3`。
