# fmtward design notes

This note describes module responsibilities and the invariants they uphold.
The normative behaviour lives in [`template-spec.md`](template-spec.md); this
file only explains how the package is arranged.

## Modules

| Module | Responsibility |
|---|---|
| `fmtward/template.py` | Turn template text into tokens; reject malformed text. Owns the placeholder grammar of §2.1. |
| `fmtward/fields.py` | Field path grammar and whitelist (§3). Exposes `validate_path()` and the resolver used by rendering. |
| `fmtward/render.py` | Join literal text and resolved values; enforce the output budget (§4, §5). |
| `fmtward/limits.py` | Output budget constant and byte measurement (§5.2). |
| `fmtward/store.py` | Process-wide body cache keyed by everything that affects output (§8). |
| `fmtward/channels/email.py` | Caller-facing delivery entry point (§7). |
| `fmtward/errors.py` | Error hierarchy (§6). |

## Flow

```
email.send(tenant_id, template, context)
  └─ store.render_message(tenant_id, template, context)
       ├─ cache lookup by (tenant, template, context)
       └─ on miss: render(template, context)
            ├─ template.parse(template)      -> tokens
            ├─ fields validation + lookup    -> values
            └─ limits.check_size(body)       -> body
```

## Invariants

1. Parsing happens once, before any value is read. A syntax error prevents
   all field access.
2. Every placeholder path is checked against both the grammar and the
   whitelist before lookup.
3. Lookup walks mappings only. The renderer never exposes Python object
   attributes.
4. Substitution produces final text. The renderer does not parse its own
   output.
5. The budget is applied to the produced body.
6. A cache entry is only reused for identical tenant, template and context.
7. Errors propagate to the channel caller; nothing is partially returned or
   cached.

## Dependencies

The package uses the Python standard library only.
