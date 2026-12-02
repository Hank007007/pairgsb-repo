# Elevgate

Elevgate is the internal just-in-time (JIT) privilege elevation service. Duty
staff do not hold standing production roles; they raise a request, have it
approved, and receive a time-bounded grant that a resource-side enforcer checks
before each privileged action.

The normative behaviour is specified in [`docs/grant-lifecycle.md`](docs/grant-lifecycle.md).
[`docs/design.md`](docs/design.md) explains the intent behind the components.
[`docs/incident-reports.md`](docs/incident-reports.md) records the two
production incidents that shaped the current policy.

## Layout

```
elevgate/
  roles.py       role/group directory, delegates, high-risk flags
  requests.py    request objects and scope parsing
  approvals.py   approver eligibility and quorum
  grants.py      issuance, effective scope, revocation, role-change hooks
  expiry.py      validity-window arithmetic
  use.py         resource-side enforcement
  audit.py       append-only audit log
tests/           pytest suite
```

`elevgate.Elevgate` wires these modules into a small in-memory deployment used
by the tests.

## Running

```
python -m pytest -q -p no:cacheprovider
```

The suite requires only the Python standard library and pytest.
