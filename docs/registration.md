# Registration entries

Normative. Where this document says **MUST**, **MUST NOT** or **SHOULD**, the
issuance service is expected to behave accordingly. Section numbers are
stable and are referenced from code comments and incident reports.

## 1. The entry

### 1.1 Fields

A registration entry is the unit of authorisation. It is stored in the
registry and has exactly these fields:

| field | type | meaning |
|---|---|---|
| `entry_id` | string | stable identifier, unique within the registry |
| `selectors` | list of selector strings | the workloads this entry applies to (see §2) |
| `spiffe_id` | string | the SPIFFE ID this entry authorises |
| `dns_names` | list of strings | the DNS SANs this entry authorises (see §5) |
| `ttl_seconds` | integer or null | optional lifetime override (see `svid-issuance.md` §2.2) |
| `enabled` | boolean | disabled entries are never used for issuance |
| `metadata` | string map | operator annotations, ignored by issuance |

The field names above are part of the stored representation and are not to be
renamed.

### 1.2 Uniqueness

Two entries MUST NOT share a `spiffe_id`. Two entries MAY declare overlapping
selector sets; §3.1 defines how that is resolved.

## 2. Selectors

### 2.1 Grammar

A selector is a string of the form

```
<type>:<key>=<value>
```

where `<type>` and `<key>` match `[a-z0-9][a-z0-9_.-]*` and `<value>` is a
non-empty run of non-whitespace characters that does not contain `=`.
Selectors are compared as opaque strings after parsing; the service does not
interpret `<value>`.

### 2.2 Attested selectors

The workload attestors produce, per workload, a **set** of selectors. Sets
have no duplicates and no ordering. The same workload may present different
subsets of its selectors on different requests, depending on which attestors
ran.

### 2.3 Combining selectors — AND within an entry, OR across entries

Within one registration entry, `selectors` is a conjunction: the entry applies
to a workload only when **every** selector listed on the entry is present in
the workload's attested set. An entry that lists `k8s:ns=payments` and
`k8s:sa=ledger` does **not** apply to a workload that only attests
`k8s:ns=payments`.

Across entries, a workload may satisfy more than one entry; that case is
resolved by §3.1, not by treating the entry list as a disjunction.

The attested set may contain selectors that no entry lists. Extra attested
selectors never prevent a match; they are simply not part of the entry's
conjunction.

### 2.4 Empty conjunctions

An entry MUST declare at least one selector. An entry with an empty selector
list is invalid and MUST be rejected when stored.

## 3. Matching

### 3.1 Specificity and conflicts

Given the attested set, the candidate entries are those that are enabled, are
in an accepted trust domain, and whose entire selector list is a subset of the
attested set (§2.3).

- If exactly one candidate exists, it is the match.
- If several candidates exist, the **most specific** one wins. Specificity is
  the number of selectors the entry declares. A candidate that declares a
  strict superset of another candidate's selectors is more specific and wins.
- If two candidates are equally specific and neither is a superset of the
  other, the request is **ambiguous** and MUST be rejected. Insertion order,
  `entry_id` ordering and any other tie-breaker MUST NOT be used; silently
  picking one of two equally specific entries is how a workload ends up with
  another workload's identity.
- Entries whose `enabled` field is false are not candidates at all.

### 3.2 Trust domain filter

A match is only considered within the trust domain the signer serves. Entries
for other trust domains are not candidates.

### 3.3 No match

If no candidate exists the request MUST be rejected with a distinct error. The
service MUST NOT fall back to a default entry, a wildcard entry, the
first-inserted entry or the entry with the most selectors in common.

## 4. SPIFFE ID

### 4.1 Shape

A SPIFFE ID is `spiffe://<trust-domain>/<path>`. The trust domain is
case-insensitive; the path is compared verbatim, including case.

### 4.2 The workload does not choose its identity

The workload's selectors, via the matched entry, determine the identity. A
request that carries a `spiffe_id` is stating a preference, not a fact.

The service MUST reject the request unless the requested SPIFFE ID:

- has the same trust domain as the matched entry, and
- has exactly the path of the matched entry.

Partial paths, sibling paths, deeper paths, percent-encoded variants of the
path and paths that merely share a prefix are all outside the entry. The
service MUST NOT "normalise" a requested identity onto the entry's identity,
and MUST NOT issue for a requested identity it has not verified.

The identity that is signed into the certificate MUST be the entry's identity,
not the value echoed by the request.

### 4.3 Requests without a SPIFFE ID

If a request omits `spiffe_id`, the entry's identity is used. This is the only
case in which the request does not have to be compared.

## 5. DNS names

### 5.1 The allow-list is closed

The DNS names an SVID may present come from the matched entry's `dns_names`.
A request may ask for zero or more of them. The service MUST reject the
request when it asks for a name that is not on the entry's list.

Matching against the allow-list is exact and case-insensitive on the ASCII
form; the service does not expand wildcards, does not accept a parent domain
as a stand-in for a specific name, and does not treat a name with a trailing
dot as equal to the same name without one.

### 5.2 Ordering and duplicates

The entry's `dns_names` are a set. The service MUST return all of them as the
identity's DNS names — not a prefix of the list, not the first one. The order
in which they appear in the certificate is not significant; duplicates are not.

### 5.3 Empty allow-list

An entry with an empty `dns_names` list authorises no DNS SANs. A request for
any DNS name is then rejected. Entries without DNS names are legitimate: many
workloads only need the SPIFFE ID.

### 5.4 What the CSR asks for

DNS names that appear inside the CSR's own requested extensions are not part
of the request's `dns_names` field. They are covered by
`svid-issuance.md` §5.3, which treats unrequested extensions as a rejection
condition. A CSR MUST NOT be able to widen the allow-list.
