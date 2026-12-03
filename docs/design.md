# bracketbend — Design Notes

bracketbend is the input-binding layer for a small set of internal HTTP
endpoints. It accepts the Rails/PHP-style bracket notation that the web and
mobile clients already emit, turns it into a structured value, checks that value
against the route's declaration, and hands the handler a clean object. It is the
only request-shaping layer in front of these handlers.

The behaviour is specified in two documents:

- `docs/param-binding.md` — name grammar, structural limits, prototype safety.
- `docs/api-schema.md` — schema format, validation, delivery, error shape.

This note describes the intended architecture and the lifecycle of a request. It
deliberately does not prescribe algorithms or code organization.

## Lifecycle

```
raw query / form payload
        │
        ▼
   parse        name grammar, limits, reserved names, structure
        │
        ▼
   validate     declared fields only, element-by-element
        │
        
   bind         defaults applied, undeclared data pruned
        │
        ▼
   handler(ctx)
```

The pipeline is linear. Each stage either produces a value for the next stage or
rejects the request with an `INVALID_PARAM` error. Rejection is terminal.

The stage boundaries exist for clarity, not for isolation: later stages must see
the same data that earlier stages produced, and the handler must receive exactly
what validation approved.

## Modules

### `src/parse.js`

Owns the transition from payload string to a structured tree. It is the only
place that reads the bracket grammar. Its responsibilities:

- Split the payload into pairs and percent-decode names and values.
- Enforce the structural limits: depth, pair count, array length.
- Enforce the key alphabet and the `[]`-only rule for arrays.
- Reject reserved prototype segments wherever they occur.
- Build a plain-object tree that is safe to hand to the rest of the system.

Parsing does not know about routes. It does, however, preserve repetition
information so that the validation stage can decide whether a repeated name is
legal (§4.3 of the parsing document).

Parsing is the earliest and cheapest place to reject malformed input, and the
only place that can prevent prototype pollution before it happens. A tree that
leaves this stage safely is the precondition for every later guarantee.

### `src/schema.js`

Holds the route table. A route maps a name to a set of dotted field declarations
with types and optional defaults, plus the handler. This module is data; it
contains no request logic. The route definitions are the single source of truth
for which fields may be delivered and what their types and defaults are.

### `src/validate.js`

Decides whether a parsed tree conforms to a route's declarations. It walks only
what the request actually contains, checks declared leaves against their types,
descends into arrays element by element, and raises the uniform error shape.
Validation never trusts inherited properties as request data. Errors identify a
schema path and never echo submitted values.

Validation consumes the parsed tree. It does not invent fields and does not
materialize defaults — those are delivery concerns.

### `src/bind.js`

Produces the object the handler receives. It applies defaults for absent declared
fields and removes everything the schema does not declare, recursively. Defaults
are materialized fresh for each request so that handler-side mutation cannot leak
across requests. The result of binding is the value passed to the handler.

### `src/router.js`

Wires the stages together. It resolves a route, parses the payload, validates it,
binds it, and invokes the handler with `ctx.params` set to the bound object. The
router is responsible for making sure the validate stage and the handler see one
consistent value.

### `src/errors.js`

Defines the error type and the uniform response projection: `{code, path}` and
nothing else. Keeping the projection in one place is what keeps submitted values
out of responses.

### `src/index.js`

Public entry point. Re-exports the route table, the dispatcher, and the error
helpers so that callers and tests do not reach into internals.

## Invariants

These hold for every accepted request and are worth stating independently of the
modules:

1. **One tree.** The parsed data, the validated data and the delivered data are
   one consistent value. A field removed for delivery is not visible to the
   handler; a field rejected by validation never reaches delivery.
2. **Declared only.** The handler sees exactly the fields the route declares,
   with defaults filled in. Nothing else, at any depth.
3. **No shared mutable state.** Nothing accepted or produced for one request is
   visible to another. Defaults included.
4. **No prototype writes.** Parsing never mutates a prototype; validation never
   reads through one; delivery never relies on one.
5. **Quiet errors.** Failures carry a code and a schema path. They never carry
   the submitted value.
6. **Bounded work.** Depth, pair count and array length are bounded before the
   tree is built, so malformed input cannot drive unbounded recursion.

## Integration

A deployment is a list of routes plus an HTTP adapter. The adapter collects the
query string and, for form posts, the body, joins them into one payload, and
calls the dispatcher. The dispatcher returns either the handler's result or an
`INVALID_PARAM` error which the adapter renders as a 4xx. No other middleware
performs parameter shaping, so the guarantees above are only as strong as this
pipeline.
