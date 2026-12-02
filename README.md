# fmtward

Notification template rendering for the messaging service. Tenant
administrators author templates such as `Hi {user.name}`, and the service
renders them against a fixed context for email or SMS delivery.

The behaviour every release must provide is specified in
[`docs/template-spec.md`](docs/template-spec.md). Module layout and invariants
are in [`docs/design.md`](docs/design.md).

## Layout

```
fmtward/
  template.py     parse template text into text/field tokens
  render.py       substitute field values and return the body
  fields.py       field path grammar, whitelist and resolution
  limits.py       output budget
  store.py        rendered-body cache
  channels/email.py  delivery entry point
docs/             specification and design notes
tests/            pytest suite
```

## Running the tests

```
python -m pytest -q -p no:cacheprovider
```

The package has no runtime dependencies beyond the Python standard library
(3.10+). pytest is only needed for the test suite.
