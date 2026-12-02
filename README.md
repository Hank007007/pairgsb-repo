# rotorch

rotorch is an internal credential rotation orchestrator. It rotates credentials
for a handful of backends:

| Backend | Credential |
|---|---|
| `database` | database account passwords |
| `objectstore` | object storage access key / secret key |
| `webhook` | webhook signing secrets |
| `apikey` | third-party API keys |

A rotation round is planned by `rotorch.planner`, executed by
`rotorch.executor`, and recorded by `rotorch.audit`. Failed rounds can be
reverted with `rotorch.rollback`.

## Layout

```
docs/rotation.md          behavioural specification
rotorch/planner.py        dependency graph and execution order
rotorch/executor.py       per-step generate / apply / finish flow
rotorch/audit.py          append-only audit trail
rotorch/rollback.py       audit-driven rollback
rotorch/backends/         one adapter per backend, shared contract in base.py
tests/                    test suite
```

## Running the tests

```
python -m pytest -q -p no:cacheprovider
```

The project targets Python 3.10+ and uses only the standard library; `pytest`
is the only test-time dependency.

## Usage

```python
from rotorch import AuditLog, Executor, Step, plan
from rotorch.backends import DatabaseBackend, ObjectStoreBackend

backends = [ObjectStoreBackend(), DatabaseBackend()]
audit = AuditLog()
executor = Executor(backends, audit)

steps = plan([
    Step("rotate-objectstore", "objectstore"),
    Step("rotate-database", "database", depends_on=("rotate-objectstore",)),
])
executor.run(steps, rotation_id="round-2024-06-01")
```

See `docs/rotation.md` for the behavioural contract that a rotation round must
satisfy.
