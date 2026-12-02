# bucketward design notes

This note describes the intended behaviour of bucketward. It is deliberately
implementation-free: it says what each stage must guarantee, not how the code
achieves it. The authoritative source is `docs/policy-semantics.md`.

## Layers

```
request ──► principal/caller assembly ──► policy store
                                             │
                      ┌──────────────────────┼──────────────────────┐
                      ▼                      ▼                      ▼
               bucket policy         identity policy       global deny table
                      └──────────────────────┼──────────────────────┘
                                             ▼
                                   statement matching
                                 (principal, action, resource,
                                  NotAction/NotResource, conditions)
                                             ▼
                                   decision combination
                                             ▼
                                     cache (per request)
```

## Stage contracts

### ARN layer (`arn.py`)

- `parse_arn` splits on the first five `:` only; the resource field may contain
  `:` and `/`.
- `match_resource` treats `*` as any run of characters and `?` as exactly one
  character. All other characters — `.`, `+`, `(`, `[` included — are literal.
  The pattern must consume the whole value; a prefix match is not a match.
- Action matching shares the same semantics, so `s3:Get*` covers
  `s3:GetObject` but not `s3:GetObjectAcl` unless the pattern says so.

### Policy layer (`policy.py`)

- A document is either a statement list or an object with `Statement`.
- `raw_statements` preserves `Action`/`NotAction` and `Resource`/`NotResource`
  as written.
- `flatten_statements` turns those into positive/negated selectors: a statement
  with `NotAction` selects every action the pattern set does not cover; a
  statement with `NotResource` selects every resource the pattern set does not
  cover. Evaluation should consume the flattened form so both spellings behave
  identically.

### Condition layer (`conditions.py`)

- Values come from the evaluation context. Session tags are read from the
  context's tag map, exposed as `aws:PrincipalTag/<key>`; source IP as
  `aws:SourceIp`; TLS as `aws:SecureTransport`.
- Per-key: any listed value matching is enough (OR).
- Per-block: every key must match (AND).
- `IpAddress` is CIDR containment, not string equality.
- `Null` is true when the key is absent and false when present; the policy value
  flips the expectation.
- `ForAllValues:` quantifies over the context values for that key; an empty set
  vacuously matches.
- `...IfExists` passes when the key is absent and evaluates normally otherwise.

### Principal layer (`principal.py`)

- A caller is one of: AWS identity (root or session ARN), service principal,
  federated identity, or anonymous.
- `AWS`, `Service`, and `Federated` entries match their respective caller kind.
- `"Principal": "*"` matches all callers, anonymous included.
- `NotPrincipal` inverts the match across every principal kind present in the
  block.

### Evaluation layer (`evaluate.py`)

- A statement applies when principal, action, resource, and conditions all
  match.
- A source's verdict is deny if any applying `Deny` exists, allow if any
  applying `Allow` exists, otherwise neutral.
- Global denies apply to every request and override everything.
- Same account: bucket OR identity allow is sufficient.
- Cross account: bucket AND identity allow is required.
- Anonymous requests are only allowed by an explicit `Allow` with
  `"Principal": "*"` in the bucket policy; no identity policy is consulted.
- All statements of a source are considered before a verdict is reached.

### Gateway layer (`gateway.py`)

- Assembles the caller, context, and account relationship from the request.
- Caches decisions keyed by everything that can change the outcome: caller
  identity, action, resource, the context fields conditions consult, and the
  policy versions of the documents involved.
- Replacing a policy document bumps its version, which must make old entries
  unreachable.
