# Key format

A keymint API key is a single opaque bearer string. It is presented by the
integrating service on every request and is never stored in clear text on the
server side.

## 2.1 Shape

```
km_<env>_<id>_<secret>
```

The four fields are separated by a single underscore. The fields are:

| field  | allowed values                                              |
|--------|-------------------------------------------------------------|
| prefix | the literal `km`                                            |
| env    | exactly one of `prod`, `staging`, `dev`, all lowercase      |
| id     | exactly 8 characters from the lowercase base32 alphabet `a-z2-7` |
| secret | exactly 32 printable ASCII characters, never `_`            |

There is no length prefix, no checksum and no encoding layer around the
secret: a key is exactly `km_` + env + `_` + 8 + `_` + 32 characters long and
those lengths are part of the format, not a convention.

The alphabet reserved for `id` excludes `0`, `1`, `_`, `-` and every
uppercase letter. A string containing one of those characters in the id
position is not "almost right", it is not an id.

## 2.2 Field meanings

`env` names the deployment the key belongs to. Keys are not portable between
environments: the index is keyed by env and id together, so the same id
presented under a different env is a different record, found or not found on
its own.

`id` is the public, non-secret handle of the key. It is safe to log and it
appears in the control panel. Lookups are by id.

`secret` is the only secret part of the key.

## 2.3 Malformed input

Any input that does not match §2.1 exactly is **Malformed**. Malformed is a
terminal outcome: the request never reaches the index, never reaches the
digest comparison and never consults pepper material.

Do not "repair" input. Do not trim whitespace, do not downcase a field, do not
accept a shorter or longer id, do not accept a secret that contains a
separator, and do not infer the env from the tenant the request claims to
belong to. A client that sends a malformed key has a bug; guessing hides it
and turns a format error into a credential error.

Because the separator is `_` and the secret may not contain `_`, the split of
a well-formed key is unambiguous. This is the reason the secret alphabet
excludes the underscore.

## 2.4 Uniqueness

An id is unique. Two live keys never share an id, regardless of tenant.
Rotation mints a *new* id; the old id stays in the index until it is no longer
reachable.

## 2.5 Comparison rules

Ids are compared byte for byte and are **case sensitive**. `km_prod_ABCD1234_…`
and `km_prod_abcd1234_…` are not the same key, and the former is not a valid
key at all because `A` is outside the id alphabet.

Env strings are likewise compared exactly: `PROD`, `Prod` and `production` are
not `prod`.
