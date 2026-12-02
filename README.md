# jsonsieve

Schema-driven intake for JSON emitted by legacy upstream systems. The pipeline

1. parses a UTF-8 payload with a token-stream parser that keeps object member
   order and duplicate-key occurrences (`jsonsieve/parser.py`);
2. canonicalises keys and numbers (`jsonsieve/normalize.py`);
3. validates the document against a tenant path whitelist
   (`jsonsieve/schema.py`);
4. assembles a durable record and computes its persistence identity
   (`jsonsieve/store.py`).

The normative behaviour is described in:

* [`docs/intake-schema.md`](docs/intake-schema.md) — parsing, numbers,
  whitelists, duplicate-key policy;
* [`docs/normalize.md`](docs/normalize.md) — canonicalisation order, structural
  limits, reserved keys;
* [`docs/store.md`](docs/store.md) — persistence records and identity.

## Install and test

```sh
python -m pip install -e .[test]
python -m pytest -q -p no:cacheprovider
```

Only the Python standard library and pytest are required.

## Usage

```python
from jsonsieve import Intake, TenantSchema

schema = TenantSchema.from_mapping(
    {"tenant": "acme", "whitelist": ["id", "user.role"], "required": ["id"]}
)
intake = Intake(schema=schema)

result = intake.submit(b'{"id": 7, "user": {"role": "admin"}}')
print(result.record.identity)
```

Lenient mode is `Intake()` with no schema. Failures raise subclasses of
`jsonsieve.JsonSieveError`; each carries a stable `code` and a JSON Pointer
`path` (see `docs/intake-schema.md` §7).

## Layout

```
jsonsieve/          package
  parser.py         token-stream parser and structural limits
  normalize.py      key/number canonicalisation
  schema.py         tenant whitelist validation
  store.py          record assembly and persistence identity
  pipeline.py       end-to-end Intake
  errors.py         error hierarchy and stable codes
docs/               normative contracts
tests/              baseline tests
```
