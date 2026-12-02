# ddlsieve design

## Purpose

ddlsieve turns the declarative field definitions a tenant enters in a
low-code platform into a migration script for a relational database. The
platform stores what the tenant asked for; ddlsieve decides how that request
is expressed as SQL for a particular database family, and executes it.

Two database families are supported: PostgreSQL and MySQL.

## Layers

The code is split so that each concern has one home.

```
cmd/ddlsieve          command-line entry point
internal/schema       declarative model, parsing, validation hook
internal/policy       naming policy for tenant-supplied identifiers
internal/render       dialect-neutral script construction
internal/dialect      per-dialect type mapping, identifier quoting, checks
internal/exec         statement splitting and transactional execution
```

### `internal/schema`

`schema.Column` is the unit the tenant builds: a name, a portable type, and
optional default, comment and check. `schema.Table` groups columns and records
whether the table is being created or altered. `schema.Schema` is the request.

The model does not know about SQL. It exposes `Validate`, which consults the
naming policy when validation is enabled for the request. The `Strict` flag is
a property of the embedding application: the command-line tool and any code
that parses a document choose it, and the default path is strict.

`Parse` decodes JSON without accepting unknown fields, so a typo in a field
name is reported rather than ignored.

### `internal/policy`

The naming policy is the only place that decides whether a tenant-supplied
name is acceptable. It is independent of the database family: a name that is
valid for one dialect is valid for both, because identifiers are quoted
everywhere. The grammar is defined in §1.2 of `ddl-spec.md`; the policy
implements it, rejecting anything outside it.

Keeping the policy separate from rendering matters because validation must
happen before generation: an invalid name should never reach the renderer, and
a rejected request should not produce a partially written script.

### `internal/render`

The renderer owns script structure: statement order, the `CREATE TABLE`
versus `ALTER TABLE ... ADD COLUMN` form, the `NOT NULL` / `DEFAULT` clauses,
comment placement (inline for MySQL, `COMMENT ON COLUMN` for PostgreSQL), and
constraint emission.

Anything that differs by database family is delegated to a `render.Dialect`:
the concrete type spelling, the check-expression rendering, and the quoting
rule. The renderer never hard-codes a dialect-specific delimiter or type.

Two primitives are shared by all callers and must be dialect-aware:

* identifier quoting — the renderer always quotes, and the delimiter and
  escaping of embedded delimiters differ per dialect;
* string literal rendering — defaults and comments are data, and the
  dialect's escape rules apply to how that data is written.

### `internal/dialect`

Each dialect provides its own type mapping and its own check rendering.
Check expressions reference columns of the table; a reference must be quoted
the way the target dialect quotes identifiers, without disturbing string
literals or operators inside the expression, and without changing what the
predicate means.

### `internal/exec`

A generated script is executed as a unit of work: split it into statements,
open a transaction, run each statement in order, commit on success, roll back
on the first failure and report which statement failed.

Splitting is the boundary between text and statements. It must understand the
lexical contexts that can contain a `;` without terminating a statement:
string literals, quoted identifiers, line comments and block comments. A
split that does not understand those contexts produces fragments, and the
server rejects them as syntax errors — the transaction then rolls back.

## Data flow

```
JSON document
  -> schema.Parse          (structure)
  -> Schema.Validate       (policy; strict by default)
  -> render.Generate       (script text)
       -> Dialect.TypeFor
       -> render.QuoteIdent
       -> render.RenderDefault
       -> Dialect.RenderCheck
  -> exec.SplitStatements  (statements)
  -> exec.Execute          (transaction)
```

Each arrow is a place where a malformed or malicious tenant value could turn
into broken SQL if that layer's contract is not honoured. The contracts are in
`ddl-spec.md`; the layering exists so that each contract has a single owner.

## Testing approach

Unit tests cover the ordinary path of each layer. Because the interesting
failures are about how generated SQL is *received*, end-to-end confidence
comes from feeding generated scripts to the real parsers of the target
databases rather than from string comparison alone.

## Non-goals

* ddlsieve does not invent types beyond the portable list.
* ddlsieve does not manage migrations after they have been applied.
* ddlsieve does not attempt to sanitise check expressions semantically; it
  quotes column references and otherwise preserves the tenant's predicate.
