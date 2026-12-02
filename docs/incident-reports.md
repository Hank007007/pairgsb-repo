# Incident reports

Two historical incidents explain why the evaluator is structured the way it is.

## INC-1042 — cross-account read allowed with only a bucket grant

A partner account requested `s3:GetObject` on an object in a shared bucket.
The bucket policy granted the partner account read access. The partner's
identity policy granted nothing. The gateway returned the object.

The root cause was that the evaluator consulted only the bucket policy when the
caller's account differed from the bucket's account, and returned allow on the
first matching statement. The identity side was never evaluated, and the
cross-account rule — both sides must allow — was never applied.

The semantics document (§3.1) now states explicitly that a cross-account
request is allowed only when both the bucket policy and the identity policies
allow it.

## INC-1057 — IP restriction in a condition had no effect

A bucket policy restricted access to the office range:

```json
"Condition": { "IpAddress": { "aws:SourceIp": "10.0.0.0/8" } }
```

Requests originating from outside the range continued to succeed. The
condition evaluator compared the request's source IP string against the CIDR
string as plain text, so even an in-range address never matched, and the
condition was quietly satisfied in the direction that let traffic through.

The semantics document (§5.1) now defines `IpAddress` as CIDR containment
rather than string equality.
