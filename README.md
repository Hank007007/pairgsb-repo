# gatecert

Short-lived SSH user certificates for the bastion fleet.

One process signs user certificates for people and services that have passed
MFA; another, running as a PAM hook on each bastion, decides whether a
presented certificate may log in to the target host and which local account
it becomes.

## Layout

```
gatecert/
  ca.py          CA keys, issuance, CA key ids
  cert.py        certificate parsing and CA signature verification
  authorize.py   the bastion decision
  revoke.py      key revocation list
  hosts.py       host policy loading and principal mapping
  audit.py       audit record rendering
  cli.py         `python -m gatecert` entry points
docs/
  cert-model.md      certificate layout, validity, principals, options
  host-policy.md     what a host trusts and how it maps accounts
  revocation.md      KRL identity, lifetime, order of evaluation
  audit.md           audit record contents
testdata/
  policies/          example host policy documents
  certs/             certificate vectors
tests/               pytest suite
```

## Running

```
python -m gatecert gen-ca --out ca.key
python -m gatecert issue --ca-key ca.key --key-id alice@example --principal alice \
    --valid-after 1700000000 --valid-before 4102444800
python -m gatecert check --cert cert.b64 --policy host.json
```

`check` exits `0` when the login is allowed and `1` when it is refused. The
decision, with its audit fields, is printed to stdout as one JSON line.

## Tests

```
python -m pytest -q -p no:cacheprovider
```

## Dependencies

Python 3.11+ and `cryptography` for ed25519. Nothing else.
