# Markup policy

This document defines what `toksieve` accepts from user-supplied rich text and
what it writes back. The tokenizer lives in `internal/tok`; the allow-list and
the renderer live in `internal/sanitize`.

The policy is stated in terms of observable behaviour. It does not prescribe
how the two layers divide the work, only what the emitted markup must mean.

## 1. Scope

Comments are composed in a rich text box and stored as HTML. Input is
untrusted. Only the elements and attributes in §6 may reach storage; anything
else is reduced to its text content or removed outright.

## 2. Tokenization

### 2.1 States

A document is scanned in four states: character data, tag, raw text, and
comment. Character data ends at the next `<` that begins markup; a `<` that
does not begin markup is ordinary text.

### 2.2 Tag names

A start or end tag name is a run of ASCII letters, digits and hyphens. Names
may be written in any ASCII case.

### 2.3 Name comparison

Tag names are compared ASCII case-insensitively everywhere they are compared:
for allow-list lookup, for pairing an end tag with its start tag, and when
deciding which element a raw text region belongs to. An end tag closes an open
element only when the two names are equal under that comparison. `<SCRIPT>` and
`</script>` therefore denote the same element.

A start tag written with a trailing slash (`<script/>`, `<br />`) is closed by
that slash. It does not open an element that later input must close.

### 2.4 Attributes

An attribute is a name, optionally followed by `=` and a value. Values may be
double-quoted, single-quoted, or unquoted. The name ends at whitespace, `=`,
`>` or `/`.

Attribute values are recorded as written between the quotes. Character
references inside a value are not resolved during tokenization; see §3.5 and
§7.1.

## 3. Allow-list

### 3.1 Elements

Only the elements listed in §6 may be emitted. Any other start or end tag is
rejected; the character data between such tags is still eligible for output.

### 3.2 Attributes

Only the attributes listed for an element in §6 may be emitted. Any other
attribute on an otherwise permitted element is dropped. The element itself
survives.

### 3.3 Attribute names

Attribute names are compared ASCII case-insensitively and are emitted in lower
case.

### 3.4 Nested and repeated markup

Each token is judged on its own. An end tag is judged by its name alone; it is
not required to match a currently open element, because the policy does not
maintain an element stack.

### 3.5 Link values

For attributes that carry a URL (`href`), the value is examined as follows:

1. Character references in the value are resolved.
2. Leading whitespace and leading control characters (code points below
   U+0020) are removed.
3. If what remains begins with a scheme — a run of ASCII letters, digits, `+`,
   `-` or `.` followed by `:` — the scheme is compared ASCII case-insensitively
   against `http`, `https` and `mailto`.
4. A value with no scheme is a relative reference and is permitted.

A link value whose scheme is not in that set causes the containing element to
be rejected.

### 3.6 Duplicate attributes

A start tag in which the same attribute name appears more than once violates
this policy. The element is rejected in full. Implementations must not pick one
of the repeated values and proceed: the two layers would then be free to pick
different ones.

## 4. Raw text elements

### 4.1 Which elements

`script` and `style` are raw text elements: their content is character data,
not markup, and contains no tags. Their content is never emitted, because
neither element is in §6.

### 4.2 End of a raw text region

A raw text region ends only at an end tag whose name equals the element's name
under §2.3, after optional whitespace and an optional `/`. Any other `</`
sequence — a different name, a prefix of the name, or a name followed by
something other than `>` — is part of the raw text.

A self-closing start tag (§2.2) opens no region at all.

## 5. Comments

### 5.1 Termination

A comment runs from `<!--` to the first `-->` or `--!>`, whichever comes
first. Everything after the terminator is scanned afresh as ordinary input.

### 5.2 Body

The comment body is carried through unchanged except as required by §8.
Markup inside a comment is not interpreted.

## 6. Allowed elements and attributes

| Element | Attributes |
|---|---|
| `a` | `href`, `title` |
| `b` | — |
| `blockquote` | — |
| `br` | — |
| `code` | — |
| `em` | — |
| `i` | — |
| `li` | — |
| `ol` | — |
| `p` | — |
| `pre` | — |
| `strong` | — |
| `ul` | — |

## 7. Rendering

### 7.1 One value, one decision

What the renderer writes for an attribute must be the value that the
allow-list examined. The renderer must not re-derive the decision from the
raw source text, nor re-derive a different value from it. If a value is
decoded for inspection, the decoded value is the value that is written.

### 7.2 Text

Character data is written back in escaped form: `&`, `<` and `>` are written
as `&amp;`, `&lt;` and `&gt;`. Text that was escaped in the input stays
escaped in the output and is displayed literally, never re-interpreted as
markup.

### 7.3 Attributes

Attribute values are always written double-quoted, with `&`, `"`, `'`, `<`
and `>` escaped as `&amp;`, `&quot;`, `&#39;`, `&lt;` and `&gt;`.

### 7.4 Tags

Tags are written in lower case. Attributes are written in the order they
appeared. A start tag that was written self-closing keeps a trailing `/`.

## 8. Output guarantees

Given any input, the output:

- contains no element or attribute outside §6;
- contains no link whose scheme is outside §3.5;
- contains no character data that a browser would parse as markup;
- contains no comment body that would terminate its own comment early.

The output must be safe to insert into a page with no further processing.
