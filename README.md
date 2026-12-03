# leafcustody

Short-lived X.509 identities for cluster workloads.

A workload asks the internal CA for a leaf certificate that carries its SAN
identity. The leaf is intentionally short-lived. A background daemon keeps
renewing it ahead of expiry while the process keeps serving traffic over mTLS.
Peers authenticate each other with the internal CA chain plus a public-key
fingerprint pin, so the cluster does not have to trust an arbitrary public CA.

## Layout

```
internal/ca        issuing CA and SAN whitelist enforcement
internal/rotate    renewal daemon and on-disk material
internal/verify    chain validation and public-key pinning
internal/tlsconf   client and server tls.Config assembly
cmd/leafctl        small command line front end
docs/              design notes (normative)
```

## Quick start

```sh
go build ./...
go test ./...
go run ./cmd/leafctl -dir ./material -san api.corp.internal -allow '*.corp.internal'
```

`leafctl` creates a demo CA, issues one leaf for the requested SAN, writes the
material (`tls.crt`, `tls.key`, `ca.crt`) into `-dir`, then runs the renewal
daemon until interrupted.

## Material layout

The file names below are a deployment contract shared with other tooling in
the cluster. Do not rename them.

| file | contents |
|---|---|
| `tls.crt` | leaf certificate first, then the issuing CA certificate |
| `tls.key` | PKCS#8 private key for the leaf |
| `ca.crt` | CA certificate in PEM form |

## Design notes

`docs/cert-rotation.md` is the normative description of how issuing,
renewal, pinning and mTLS are expected to behave.
