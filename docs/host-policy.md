# Host policy

Each target host carries a policy document maintained by its owning team. The
document is JSON. gatecert reads it with `load_host_policy` and applies it on
the bastion before a session is established. Every clause below is normative.

## 3.1 Trusted CAs

A host lists its trusted CAs in `allowed_cas`, an array of CA public key blobs
(base64 of the wire-format `ssh-ed25519` blob, or the full
`ssh-ed25519 <base64>` line).

A certificate is acceptable only when its signature was produced by one of
the keys in `allowed_cas`, **and** the signature verifies over the
certificate body. Verifying a certificate against a public key embedded in
the certificate itself proves nothing: any party can self-sign. The embedded
key identifies the certified user key and is never the trust anchor. A
certificate signed by a CA outside `allowed_cas`, including one signed by the
user's own key, is refused.

## 3.2 Principals allowed

`allow_principals` lists the principal values the host accepts. An empty list
means the host accepts no principal through this field; a host meant to be
permissive enumerates its principals.

The certificate must carry at least one principal that the host accepts. See
§1.4 for the matching rules.

## 3.3 Principal to local account mapping

`principal_map` is an ordered list of rules. Each rule is either
`{"pattern": "...", "account": "..."}` or `["<pattern>", "<account>"]`.

* Every pattern is **anchored**: it must describe the whole principal. A rule
  written `^svc-.*` matches the principal `svc-deploy` and does not match
  `x-svc-deploy`. A pattern authored as `svc-.*` is interpreted exactly as
  written; the rule author is responsible for the anchors, and the matcher
  does not silently add or remove them. In practice the matcher anchors the
  compiled expression to the full string so that no rule can match an
  interior substring.
* The **first** rule that matches, in document order, is authoritative.
  Later matching rules are not consulted.
* The account is the rule's account field, with capture-group expansion
  available through `\1` or the whole match through `$0`.
* If no rule matches, the principal has no mapping and the login is
  **refused**. There is no fallback account, no implicit mapping to the
  principal name, and no mapping by prefix.

## 3.4 Critical options allow-list

`allow_options` maps a critical option name to the list of values the host
permits for it. `"force-command": ["uptime"]` permits the exact command
`uptime` and nothing else. `"source-address": ["10.0.0.0/8", "192.168.0.0/16"]`
permits source addresses in either range. A critical option whose name is
absent from the map is refused. Behavior of the individual options is in
§2.3.

## 3.5 Deny overrides allow

`deny_principals` lists principal values the host refuses unconditionally. A
principal listed here is refused even if it also appears in
`allow_principals`, matches a mapping rule, or is otherwise acceptable. Deny
is evaluated before any allow path.

## 3.6 No policy, no entry

If no host policy governs the presented host, or the policy does not accept
the certificate under the clauses above, the login is refused. There is no
default-allow path.
