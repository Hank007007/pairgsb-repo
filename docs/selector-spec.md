# Selector specification

This document defines the behaviour that `metriselect` is expected to provide.
It is the reference used by the query gateway and by the front end; the package
APIs mirror it.

Throughout the document:

- *selector* is the ordered list of filters submitted by a tenant: zero or more
  label filters plus the metric name.
- *rendered query* is the PromQL string carried in `cache.Plan.Query`.
- *plan* is the value returned by `metriselect.Build`.

---

## 1. Inputs

A request is a `promql.Request`:

| Field        | Meaning                                                    |
|--------------|------------------------------------------------------------|
| `Metric`     | metric name selected by the request                        |
| `Matchers`   | ordered label filters, each `{Key, Op, Value}`             |
| `PolicyVer`  | version string of the tenant policy used for this request  |

A matcher operator is one of `=`, `!=`, `=~`, `!~`. Any other operator is
invalid input.

## 2. Value and name rendering

### 2.1 Matcher syntax

A label filter renders as `key<op>"value"`, where `value` is the raw filter
value after escaping. The value is always double-quoted.

### 2.2 Value escaping

The escaped form of a filter value is obtained by applying, in this order:

1. backslash (`\`) becomes `\\`;
2. double quote (`"`) becomes `\"`;
3. newline (U+000A) becomes `\n`;
4. carriage return (U+000D) becomes `\r`;
5. tab (U+0009) becomes `\t`.

All other characters are copied verbatim. Consequently the sequence of
characters between the surrounding quotes, when interpreted with the same five
rules, yields exactly the original value. A value containing a backslash
immediately before a quote, a trailing backslash, or a newline must survive the
round trip unchanged.

### 2.3 Metric position

A selector renders as `metric_name{label filters...}`. The metric name appears
in front of the opening brace. When there are no label filters the selector is
just `metric_name`.

### 2.4 Metric name grammar

A metric name is accepted only when it matches:

```
[a-zA-Z_:][a-zA-Z0-9_:]*
```

That is: the first character is an ASCII letter, underscore or colon; every
following character is an ASCII letter, digit, underscore or colon. Empty
names, names beginning with a digit, and names containing whitespace, quotes,
braces, backslashes or other punctuation are rejected before rendering. The
rendered metric name is the validated name, unchanged.

## 3. Rendering order

Label filters are rendered in request order, joined with `,`, with no spaces:
`metric{a="1",b!="2"}`.

## 4. Policy — allow lists

### 4.1 Label keys

A label key is allowed for a tenant only when it appears in the tenant's label
allow list. Keys beginning with `__` are reserved: they are never allowed,
regardless of the allow list, with no exceptions. In particular `__name__` is
not allowed as a label filter key. A selector carrying a non-allow-listed key,
or a reserved key, is rejected.

### 4.2 Metric names

A metric name is allowed for a tenant only when it appears in the tenant's
metric allow list. The label allow list and the metric allow list are distinct:
membership in one never implies membership in the other. A metric that is
present in the label allow list but absent from the metric allow list is
rejected.

### 4.3 Error propagation

Every rejection in this document is an error. `Build` returns the error to its
caller; it does not return a usable plan alongside an error, and it never
substitutes a default or partially rendered plan. Logging a rejection is not a
substitute for returning it.

## 5. Matchers

### 5.1 Count

A request may carry at most `MaxMatchers` label filters. A request with more is
rejected.

### 5.2 Operator applicability

`=` and `!=` are string equality comparisons and are permitted on any allowed
label key.

`=~` and `!~` are regular-expression matchers. They are permitted only on label
keys the tenant policy explicitly lists as regex-capable, and only when the
operator itself is allowed by that policy.

### 5.3 Regular-expression matchers

For a regular-expression matcher:

- the value is a Go regular expression (RE2 syntax);
- the expression is fully anchored: the rendered matcher must behave as if the
  expression were wrapped in `^(?:...)$`, so a pattern matches only the entire
  label value, not a substring;
- the value length is capped by `MaxRegexLen` (in bytes of the raw pattern);
- an invalid pattern is rejected.

A regex matcher on a label that is not regex-capable, on a reserved `__` key,
or with an operator the policy does not allow is rejected.

## 6. Size budget

### 6.1 Rendered selector size

The size limit applies to the rendered selector, i.e. the full text of
`Plan.Query`, measured in bytes after escaping and after the metric name is
placed in front of the braces.

If the rendered selector exceeds `MaxSelectorBytes`, the request is rejected.
The caller must not receive a plan whose `Query` exceeds the budget and must not
receive a plan marked `Truncated` as a substitute for rejection: `Truncated`
describes a plan that was shortened, and a shortened query is not a valid
result for an over-budget request.

The budget is checked against what is actually sent to the gateway, not against
the pre-escaping input lengths.

## 7. Plan cache

### 7.1 Cache key

Plans are memoised per engine instance. The key must separate otherwise
identical-looking requests whenever their rendered queries would differ.

### 7.2 Cache key composition

The cache key is derived from *all* of the following:

1. the metric name;
2. every matcher, in order, contributing its label key, operator and value;
3. the policy version (`PolicyVer`).

A key that omits the operator, the label key or the policy version is not
sufficient: `job="a"` and `job!="a"` are different queries; `job="a"` and
`zone="a"` are different queries; a change of policy version invalidates every
previously cached plan.

Two requests share a cache entry only when all of the above are equal.

### 7.3 Stored value

The stored value is the rendered query together with the plan metadata. A cache
hit returns the same `Plan` the build would have produced for the same request.
