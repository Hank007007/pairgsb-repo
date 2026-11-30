# Certificate model

gatecert issues short-lived SSH user certificates. A certificate is a single
binary blob in the OpenSSH certificate wire format: a **body**, followed by
the signing key blob, followed by the signature blob. Every field inside the
body is length-prefixed; integers are big-endian. Strings are UTF-8.

The normative behavior for each section below is what a conforming
implementation must produce or accept. Where this document and an
implementation disagree, this document wins.

## 1. Certificate body

### 1.1 Field layout

In order, the body contains:

| field | type | notes |
|---|---|---|
| key type | string | `ssh-ed25519-cert-v01@openssh.com` |
| nonce | string | 8 random bytes |
| embedded public key | string | the certified user key blob |
| serial | uint64 | see §2.1 |
| certificate type | uint32 | `1` = user certificate |
| key id | string | free-form label chosen by the issuer |
| principals | string list | see §1.3 |
| valid after | uint64 | UTC seconds, see §1.2 |
| valid before | uint64 | UTC seconds, see §1.2 |
| critical options | option list | see §2.3 |
| extensions | option list | see §2.5 |
| reserved | string | empty |
| comment | string | free-form |
| signature key | string | the issuing CA public key blob |
| signature | string | Ed25519 signature over the body |

An option list is a uint32 count followed by that many `(name: string,
value: string)` pairs. A string list is a uint32 count followed by that many
strings.

### 1.x Parsing

Parsing must reject a blob whose key type is not the certificate key type,
whose certificate type is not a user certificate, or which is truncated or
otherwise malformed. Parsed option names must be kept as separate names and
values: a critical option named `force-command` with value `uptime` is the
pair `("force-command", "uptime")`, never a single joined token. Consumers
compare option names and values individually.

## 1.2 Validity period

`valid_after` and `valid_before` are **UTC seconds since the Unix epoch**, as
integers. They are not local time. A host in any time zone must interpret
them identically: the instant represented is the same everywhere, and the
comparison is made against the host's own clock expressed in UTC.

The validity interval is **half-open**: `[valid_after, valid_before)`.

* At `t == valid_after` the certificate is valid.
* At `t == valid_before` the certificate is **not** valid.
* Before `valid_after` the certificate is **not** valid, even though it has
  already been signed. A freshly issued certificate that starts a few seconds
  in the future must not be accepted early.
* After `valid_before` the certificate is **not** valid.

Comparison is: valid when `valid_after <= t < valid_before`.

## 1.3 Principals

A certificate carries one or more principals. A certificate with an empty
principal list is meaningless and must not be issued; issuance fails with an
error.

## 1.4 Principal matching

A host accepts a certificate when at least one of its principals is accepted
by the host policy. Principal comparison is **literal, byte-for-byte
equality** by default. Wildcards, prefixes, suffixes, and regular expressions
are **not** implied.

Only when the host policy explicitly enables `principal_patterns` may a
policy entry be treated as a pattern; even then the pattern language is the
one the host policy document defines, and a literal entry still matches only
itself. Enabling `principal_patterns` never makes an unrelated principal
match a literal entry.

## 2. Issuance

### 2.1 Serial numbers

The serial is a uint64. It must not be `0`; issuance with serial `0` fails
with an error.

Within one CA, serial numbers are unique. Two certificates signed by the same
CA must never share a serial. Across different CAs the serial space is
independent: the same serial may legitimately appear once per CA, and the
pair `(CA key id, serial)` identifies a certificate globally.

### 2.2 CA key id

Every CA has a stable **key id**: a string derived from the CA's public key
blob. The same CA always yields the same key id; different CAs (for example
the staging and production environments) yield different key ids. The key id
is what revocation lists and audit records use to name the issuing CA.

### 2.3 Critical options

Critical options are demands the certificate places on the accepting host. A
host must refuse a certificate carrying a critical option it does not
explicitly support. In particular:

* `force-command` — the value is a command line. The host permits the
  certificate only if the host policy lists `force-command` in
  `allow_options` **and** the listed value equals the certificate's value as
  one whole string. A command that merely starts with, contains, or extends
  the allowed value is not equal and must be refused. For example, with
  `uptime` allowed, `uptime;id` is refused.
* `source-address` — the value is a comma-separated list of CIDR blocks. The
  host permits the certificate only if the presented source IP falls inside
  at least one listed block. A malformed list or an address outside every
  block is refused. When the host has no source IP to check, the option
  cannot be satisfied and the certificate is refused.
* `verify-required` — the value is empty. It requires that the presented
  certificate be MFA-backed; the host policy decides how that is evidenced.

Any critical option not present in the host's `allow_options` map causes
refusal, regardless of its value.

### 2.4 Issuance inputs

The signing service accepts the CA, a key id, a non-empty principal list, the
validity window, an optional serial, critical options, extensions, and a
comment. It refuses an empty principal list and serial `0`.

The service understands exactly three critical options: `force-command`,
`source-address`, and `verify-required`. A request naming any other critical
option is refused at issuance; the service does not emit an option it cannot
describe. Accepting a certificate is still the host's decision (§2.3): a host
that does not list an option in `allow_options` refuses the certificate even
when issuance accepted it.

### 2.5 Extensions

Extensions are capabilities. A certificate without the `permit-pty` extension
does not grant a pty; the bastion must start the session without one. The
recognized extensions are `permit-pty`, `permit-agent-forwarding`,
`permit-port-forwarding`, `permit-X11-forwarding`, and `permit-user-rc`. A
present extension is expressed as the extension name with an empty value.
Unknown extensions are ignored for authorization purposes; they never widen
permissions.
