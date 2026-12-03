# notchlog-sink

A small event forwarder.  Applications hand a plain ``dict`` to
``notchlog.dispatch`` and the library turns it into one of three wire
formats depending on the event type:

| event type | sink | format |
|---|---|---|
| ``auth`` | ``notchlog.sinks.syslog`` | RFC 5424 syslog over TCP |
| ``audit`` | ``notchlog.sinks.jsonl`` | one JSON object per line |
| ``alert`` | ``notchlog.sinks.cef`` | CEF for the SIEM |
| ``debug`` | ``notchlog.sinks.jsonl`` | one JSON object per line |

Everything is wired together in ``notchlog/router.py``.  Field handling
lives in ``notchlog/schema.py`` and ``notchlog/sanitize.py`` so that the
three sinks share a single cleaning path.

## Usage

```python
import notchlog

notchlog.dispatch(
    {
        "ts": "2026-03-01T10:00:00Z",
        "host": "web-01",
        "app": "portal",
        "severity": "warning",
        "event": "auth",
        "msg": "login failed",
        "actor": "alice",
        "extra": {"src_ip": "10.0.0.5"},
    }
)
```

Targets are configured through a ``dict``:

```python
targets = {
    "syslog": {"host": "127.0.0.1", "port": 514},
    "jsonl": {"path": "audit.jsonl"},
    "cef": {"host": "127.0.0.1", "port": 5140},
}
```

## Layout

```
notchlog/
  __init__.py
  schema.py        field whitelist, severity labels
  sanitize.py      shared cleaning and byte truncation
  router.py        event type -> sink
  transport.py     small TCP helper
  sinks/
    syslog.py
    jsonl.py
    cef.py
docs/log-fields.md
tests/
```

## Tests

```
python -m pytest -q -p no:cacheprovider
```
