# ddlsieve DDL specification

This document defines the behaviour ddlsieve is expected to implement. It is
normative: where the code and this document disagree, the code is wrong.

ddlsieve accepts a declarative schema — tables, and columns with a name, a
type, an optional default, an optional comment and an optional check
expression — and emits one migration script per target dialect. The script is
then executed statement by statement inside a single transaction.

Two dialects are supported: `postgres` and `mysql`.

## 1. Tenant-supplied names

### 1.1 Field names

A field name (column name) is supplied by the tenant through the platform's
field builder. It is therefore untrusted input and must be validated before it
is used to build SQL.

### 1.2 Allowed characters

A field name must match the following grammar:

```
name        := first rest*
first       := [A-Za-z_]
rest        := [A-Za-z0-9_]
```

Names are case sensitive. A name is at least one character long and at most 63
characters long. The empty string is not a valid name.

### 1.3 Reserved words

Field names may coincide with a SQL reserved word (for example `order`,
`select`, `group`). Because all identifiers are quoted (see §2.3), such a name
is not rejected; it is simply quoted.

### 1.4 Enforcement

Validation is performed by the naming policy. A name that does not match the
grammar in §1.2 is rejected before any SQL is produced. In particular a name
must not contain:

* whitespace of any kind,
* statement separators (`;`),
* comment introducers (`--`, `/*`),
* quoting characters (`` ` ``, `"`, `'`),
* parameter markers (`$`, `?`, `@`, `:`),
* non-ASCII code points.

Rejection is total: when any field name in the request is invalid the whole
request fails during schema validation, before the renderer runs. No partial
script is emitted and no statement reaches the database.

Validation is enabled by default for the command-line tool and for any caller
that builds a schema from a document. A caller may opt out explicitly, but the
default path must be strict.

## 2. Identifier quoting

### 2.1 Why quoting

The renderer always quotes identifiers. Quoting is not conditional on the
identifier looking "safe": a name is quoted whether or not it resembles a
keyword or contains unusual characters.

### 2.2 Identifier components

An identifier is one component of a dotted relation or column reference. The
renderer applies the dialect's quoting rule independently to each component.
Schema, table, column and constraint names are all identifiers.

### 2.3 Per-dialect quoting

| Dialect | Delimiter | Embedded delimiter |
|---|---|---|
| postgres | `"` (double quote) | a `"` inside the name is written twice (`""`) |
| mysql | `` ` `` (backtick) | a `` ` `` inside the name is written twice (`` `` ``) |

No dialect may be rendered with the other dialect's delimiter. In particular,
PostgreSQL does not accept backtick-quoted identifiers, and MySQL does not
accept double-quoted identifiers under its default `sql_mode`.

A quoted identifier therefore cannot terminate early: the doubling rule in
column three guarantees that the closing delimiter only appears where the
renderer placed it. This property must hold for every identifier the renderer
emits, including constraint names.

## 3. Values

### 3.1 Defaults are literals

A column default is a *string* supplied by the tenant. It is rendered as a SQL
string literal. It is never interpolated as raw SQL, and never interpreted as a
number, boolean or function call.

### 3.2 String literal escaping

A string literal is delimited by single quotes (`'`). Inside the literal:

* a single quote is written twice (`''`), for both dialects;
* every occurrence of the dialect's escape character must remain a literal
  character with the value the tenant supplied.

For PostgreSQL, a backslash is an ordinary character inside a standard string
literal (with the default `standard_conforming_strings = on`): it needs no
special handling and must survive unchanged.

For MySQL, a backslash begins an escape sequence inside a string literal under
the default `sql_mode`. A backslash that is meant to be data must therefore be
written as two backslashes (`\\`). Under the same rule a raw carriage return,
form feed, backspace or newline byte inside the literal is not data the server
will preserve byte for byte; to keep the tenant's value unchanged such a byte
must be written as the corresponding escape sequence (`\r`, `\f`, `\b`, `\n`)
rather than embedded directly. The value after parsing must equal the value
the tenant supplied.

Consequences that must hold for every dialect:

* `'it''s'` denotes the value `it's`;
* a value containing a semicolon stays a single literal;
* a value containing a backslash round-trips to the same string after the
  server parses it;
* a value containing `%`, `_` or other characters with special meaning in
  other contexts is still just data.

### 3.3 Empty default

An empty default is a present default whose value is the empty string. It
renders as `''` and is distinct from "no default at all".

## 4. Comments

### 4.1 Column comments

A column comment is tenant-supplied text. It follows the literal rules of §3.2
exactly: it is data, never SQL, and it may contain quotes, semicolons,
backslashes and newlines.

* MySQL attaches the comment inline to the column definition using the
  `COMMENT '...'` clause.
* PostgreSQL attaches the comment with a separate
  `COMMENT ON COLUMN <table>.<column> IS '...'` statement, emitted after the
  column has been added.

The comment text must round-trip unchanged through the server's parser.

## 5. Types

### 5.1 Portable type names

The declarative model uses portable type names (`text`, `string`, `integer`,
`bigint`, `boolean`, `timestamp`, `json`, `decimal`). Each dialect maps them
onto its own concrete type. An unknown portable type is a request error.

### 5.2 Dialect-specific spellings

The mapping is per dialect. A type that exists in one family need not exist
under the same spelling in the other; the renderer must not assume a single
shared mapping applies to both dialects.

## 6. Check constraints

### 6.1 Shape

A check expression is a SQL predicate supplied by the tenant. The renderer
places it in `CHECK (...)` and attaches it to the table as a named constraint.

### 6.2 Column references inside expressions

The expression may reference columns of the same table, including columns
whose names contain characters that require quoting. Every reference to a
column of the table must be quoted according to the target dialect before the
constraint is emitted.

The rewriting must be lexical, not textual-substitution based: only whole
identifier tokens are quoted, never characters inside string literals or
operators, and never part of a longer identifier. The meaning of the
expression must not change — an expression that was valid and meant a
particular predicate before quoting must mean the same predicate after.

Example: for a table with a column named `` odd`name ``, the expression
`` odd`name `` > 0 `` must become, for MySQL,
`` `odd``name` `` > 0 ``.

### 6.3 Constraint names

The generated constraint name is derived from the table and column names and
is itself quoted per §2.3.

## 7. Scripts and execution

### 7.1 Script splitting

A script is a sequence of statements separated by `;`. The splitter must
produce one element per statement, with surrounding whitespace removed and
empty elements discarded.

The separator is recognised only where it terminates a statement. A `;` that
appears:

* inside a single-quoted string literal,
* inside a quoted identifier (double quote or backtick),
* inside a line comment (`--` to end of line),
* inside a block comment (`/* ... */`),

does not separate statements. Escaped or doubled delimiters inside those
contexts do not end the context: `''` inside a literal, `""` inside a
double-quoted identifier and ``` `` ``` inside a backtick-quoted identifier
are literal delimiter characters, not the end of the token.

A script that ends without a trailing `;` is still split correctly. A script
ending with `;` must not yield a trailing empty statement.

### 7.2 Execution

Statements are executed in order inside one transaction. If any statement
fails, the transaction is rolled back and the error is reported together with
the 1-based index of the failing statement. On success the transaction is
committed.

Because a split error and an execution error are both reported to the caller,
a mis-split script must not be silently executed: executing the fragments of
one real statement produces a syntax error at the server, and the surrounding
transaction is rolled back.

### 7.3 Ordering

Within a table, columns are emitted in declaration order. For a `create`
table, the `CREATE TABLE` statement precedes comments and constraints. For an
`alter` table, each column's `ADD COLUMN` is followed, in PostgreSQL, by its
comment statement, and by its check constraint if one was declared.
