# passreforge

`passreforge` is the password verification library extracted from the authentication
service. It understands two stored hash layouts:

- the current `scrypt` layout, and
- the historical `pbkdf2_sha256` layout.

Both layouts record which versioned pepper key was used to build the digest. When a
login succeeds, the stored record may be rewritten using the current policy and the
current pepper version.

## Layout

```
passreforge/
  hashfmt/
    format.py      stored-string parsing, serialization and key derivation
    pepper.py      versioned pepper keyring
  login/
    verify.py      verification entry point and AuthResult
    policy.py      parameter floor, target parameters, defaults
    migrate.py     upgrade decision and new-string generation
service/
  login.py         login adapter and storage write-back
docs/
  hash-format.md   stored-string layout
  hash-policy.md   parameters, pepper rotation, upgrade and error handling
  design.md        design overview
tests/             normal-path tests
```

## Requirements

Python 3.10 or newer. The library uses only the standard library; the test suite uses
pytest.

## Running the tests

```
python -m pytest -q -p no:cacheprovider
```

## Documentation

- `docs/hash-format.md` defines the two stored-string layouts and their fields.
- `docs/hash-policy.md` defines the parameter floor, pepper rotation rules, upgrade
  behavior and the error contract for the login layer.
- `docs/design.md` describes the responsibilities of each module and the expected
  end-to-end behavior.
