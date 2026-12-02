# bucketward policy semantics

This document is the normative reference for how bucketward evaluates an
authorization request. It describes *what* the evaluator must conclude, not how
the code is arranged.

A request carries:

- a **principal** — an account root (`arn:aws:iam::111122223333:root`), an
  assumed-role session (`arn:aws:sts::111122223333:assumed-role/Admin/alice`),
  a service principal (`cloudtrail.amazonaws.com`), or an anonymous caller;
- an **action** (`s3:GetObject`, `s3:PutObject`, ...);
- a **resource** ARN;
- a **request context** — source IP, whether the transport is TLS, session
  tags, and request headers.

Three policy sources may contribute statements:

1. the **bucket policy** attached to the target bucket,
2. the **identity policies** attached to the principal,
3. a **global explicit-deny table** evaluated alongside every request.

Every policy document is JSON with the shape

```json
{
  "Version": "2012-10-17",
  "Statement": [ { "Sid": "...", "Effect": "Allow", ... } ]
}
```

`Statement` may be a single object or a list.

## 2. Decision model

### 2.1 Default deny

If no statement produces an allow, the request is denied.

### 2.2 Allow

A statement allows a request when its `Effect` is `Allow` and its principal,
action, resource, and condition all match.

### 2.3 Explicit deny

A statement whose `Effect` is `Deny` wins over every allow, no matter which
policy document it appears in and no matter where it sits in the statement
list. Evaluation must consider all applicable statements before concluding;
an allow found early does not end the evaluation.

## 3. Combining policy sources

### 3.1 Same account and cross account

Let the principal's account be the account in its ARN and the bucket's account
be the account in the bucket ARN.

- **Same account:** the request is allowed if *either* the bucket policy or the
  identity policies allow it (union).
- **Cross account:** the request is allowed only if *both* the bucket policy and
  the identity policies allow it (intersection).

In both cases an explicit deny from any source denies the request.

### 3.2 Global explicit-deny table

The global table is a list of deny statements that are evaluated for every
request regardless of account relationship. A match denies.

## 4. Resources and actions

### 4.1 ARN structure

An ARN has six colon-separated fields: `arn:partition:service:region:account:resource`.
The resource field may itself contain `:` and `/`; it is matched as a whole.

### 4.2 Wildcards and anchoring

`*` matches any sequence of characters (including the empty sequence). `?`
matches exactly one character. Every other character is literal, including
`.` and `+`. Matching is anchored: a pattern must cover the entire value, so
`arn:aws:s3:::reports/*` covers `arn:aws:s3:::reports/a/b` but not
`arn:aws:s3:::reports-private/a`.

`ArnLike` in a condition uses the same matching rules and applies to ARN-valued
context keys.

### 4.3 NotAction and NotResource

`NotAction` and `NotResource` invert the element they name: a statement with
`NotAction` applies to every action except the listed ones; a statement with
`NotResource` applies to every resource except the listed ones. The inversion
happens before principal, condition, and effect are considered. A statement
carries either `Action` or `NotAction`, never both; likewise `Resource` or
`NotResource`.

## 5. Conditions

### 5.1 Operators

A condition block maps context keys to operators to values:

```json
"Condition": { "IpAddress": { "aws:SourceIp": ["10.0.0.0/8"] } }
```

Supported operators:

| Operator | Meaning |
|---|---|
| `StringEquals` | exact string equality |
| `StringLike` | wildcard string match (`*`, `?`) |
| `ArnLike` | wildcard ARN match (§4.2) |
| `IpAddress` | the context value is an IP address contained in one of the given CIDR blocks |
| `Null` | tests whether the context key is absent; `"true"` matches absence, `"false"` matches presence |

Within one key, multiple values are OR-ed: the key matches if any value
matches. Across keys, the conditions are AND-ed: every key must match.

### 5.2 Set operators

The `ForAllValues:` prefix requires the condition to hold for every value the
context key carries; an empty set matches. The `IfExists` suffix makes the
condition pass when the key is absent. Both may be written with a base operator,
e.g. `ForAllValues:StringEquals`.

## 6. Principals

### 6.1 Principal keys

A `Principal` block may contain:

- `AWS` — account roots, assumed-role session ARNs, or `*`;
- `Service` — service principals such as `cloudtrail.amazonaws.com`;
- `Federated` — federated identity providers.

Each key is matched against the corresponding kind of caller. A statement with
`"Principal": "*"` matches every caller, including anonymous ones.

### 6.2 NotPrincipal

`NotPrincipal` inverts principal matching across all principal kinds. A
statement with `NotPrincipal` applies to every caller *not* named in the block.
The inversion applies equally to `AWS`, `Service`, and `Federated` entries.

## 7. Anonymous requests

### 7.1 Identifying anonymous callers

A caller with no principal ARN and no service identity is anonymous.

### 7.2 Anonymous authorization

Anonymous requests are denied unless an applicable statement explicitly allows
them, which requires both `"Principal": "*"` and an `Allow` effect. Anonymous
requests never satisfy an identity-policy requirement, since there is no
identity to attach one to.

## 8. Context keys

### 8.1 Session tags

Session tags supplied with an assumed-role session are exposed to conditions as
`aws:PrincipalTag/<tag-key>`. Values are read from the evaluation context's
session tags, not only from request headers. A missing tag behaves like any
other missing context key.

## 9. Evaluation cache

### 9.1 Purpose

Repeated identical decisions may be cached for the lifetime of a policy
version.

### 9.2 Key composition

A cache key must incorporate everything that can change the decision: the
principal, the action, the resource, and the request context that conditions
consult. Two different principals must never share a cached decision.

### 9.3 Invalidation

When any policy document version changes, decisions computed under the old
version are no longer valid and must not be served. Versions are bumped by the
policy store whenever a document is replaced.
