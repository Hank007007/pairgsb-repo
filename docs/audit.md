# Audit log

## 5.1 Purpose

Every verify call produces exactly one audit line, whether it succeeded or
failed. The line is the only durable record of who tried to use which
credential, so it is write-ordered with the decision, not batched behind it.

## 5.2 Contents

A line carries:

- the tenant, when known (empty for `Malformed` and `NotFound`)
- the env of the presented key, when it parsed
- the id of the presented key, when it parsed
- the reason code
- the caller-supplied request id, when present
- a timestamp

A line **never** carries:

- the secret, in any form, whole or partial
- the presented key string, whole or partial
- the stored digest
- any pepper material

The id is public (it is printed in the control panel) and is the right handle
for correlating an audit line with a record. When a record could not be found
the id is still recorded: it is what lets an operator answer "was someone
guessing ids" without ever having stored a secret.

"Partial" is not a loophole. Logging `km_prod_abcd1234_h7k2…` is logging a
credential fragment; it is forbidden.

## 5.3 Structure

The audit sink is a structured emitter. Fields are set by name. Free-form
`detail` strings assembled by concatenation are a defect waiting to happen:
the moment someone interpolates the presented key into a message, the secret
is in the log. Prefer a typed record whose secret-bearing field does not
exist.

## 5.4 Reason codes

The reason code is a fixed enumeration. No dynamic strings, no formatting of
user input, no `fmt.Sprintf` with a variable in the code position. The set is:

```
Malformed
NotFound
Revoked
Expired
ScopeDenied
PepperGone
allow
```

Downstream dashboards and alerting key off these strings. A new code is a
schema change, not a log message.

## 5.5 Retention and access

Audit lines are append-only. They are readable by tenant operators for their
own tenant and by platform operators for all tenants. Because they contain
ids and reason codes but no secrets, they may be retained longer than request
logs and may be shipped to a third-party log store.
