# Escaping model

This document describes the behaviour the rendering library is expected to
provide. It is the reference for reviewers and for anyone changing the
parser, the escape functions or the integration entry points. It describes
what correct output looks like; it does not describe how any of it is
implemented.

## 1. Scope

Templates are authored by operations staff in the admin console and stored as
plain text. A template mixes literal markup with placeholders written as
`{{name}}`, where `name` is a dotted path into the data bound at render time.

A template can be rendered to an operations page fragment, to an email body,
or to the preview pane. All three destinations consume the same template and
the same data and are expected to behave the same way.

## 2. Contexts

### 2.1 Context is a property of the template

A placeholder is interpreted according to where it appears in the template,
not according to the data bound to it. The parser determines that position
while reading the template. A placeholder that appears in character data is
HTML text; one that appears inside a quoted attribute value is an attribute
value of the attribute that contains it; one that appears inside a
`<script>` element is JavaScript source.

The same name may occur more than once in a template, and each occurrence is
handled according to its own position. For example, `{{x}}` in body text and
`{{x}}` in `title="{{x}}"` must be escaped differently even though they read
the same field.

### 2.2 Recognised contexts

| Context | Where it occurs |
| --- | --- |
| HTML text | Character data between tags |
| Attribute value | Inside a quoted attribute value in a start tag |
| JavaScript string | Inside a `<script>` element |

## 3. HTML escaping

### 3.1 Character data

A placeholder in character data is escaped so that its value can never open
an element, close an element or start a comment.

### 3.2 Required replacements for text

In HTML text the five characters `&`, `<`, `>`, `"` and `'` are replaced with
their entity forms. The quote characters are escaped in text as well as in
attributes, so the same value is safe if it is ever moved into markup.

### 3.3 Attribute values

A placeholder inside an attribute value is escaped so that its value cannot
terminate the attribute, open a new attribute, or leave the tag. The value
must not be able to introduce characters that the HTML parser treats as
markup. The quote characters `"` and `'` are escaped as well as `&`, `<` and
`>`, so a value cannot close either style of quoted attribute.

### 3.4 Quoting requirement

Attribute values in a template are written with quotes. A placeholder inside
a quoted value — whether the surrounding quotes are double or single — is an
attribute value and is escaped for that context; the choice of quote
character does not change the classification. The examples in this document
use double quotes.

An attribute value that is not quoted at all — `<a href={{u}}>` — is not a
valid template. It must be rejected when the template is compiled, before any
data is bound, rather than being rendered under some default assumption.
Rejection is a compile-time error reported to the console.

## 4. Links

### 4.1 Link policy

A value may be placed into a navigation attribute (`href`, `src`, `action`,
`formaction`, `poster`, `cite`) only when it satisfies the link policy:

* The scheme is `http` or `https`, or
* The scheme is `mailto`, or
* The scheme is `tel`, or
* The value is a relative path that begins with exactly one `/`.

Everything else — including `javascript:`, `data:`, `vbscript:`, values with
an unknown scheme, values with leading whitespace or control characters, and
values that merely contain an allowed scheme after another scheme — is
rejected. A rejected link renders as inert text; it never appears in the
attribute.

The policy is applied the same way by the page entry point, the email entry
point and the preview entry point. There is one policy and all three consult
it.

## 5. Inline JavaScript

### 5.1 JavaScript string context

A placeholder inside a `<script>` element is escaped for a JavaScript string
literal. Escaping covers the quote character that delimits the literal, the
other quote character, and the backslash. It also handles:

* the sequence `</`, so the value cannot close the surrounding `<script>`
  element, and
* U+2028 LINE SEPARATOR and U+2029 PARAGRAPH SEPARATOR, which terminate
  string literals in JavaScript but are not line terminators in HTML.

The output must not allow the value to leave the string literal or end the
script block.

## 6. Trusted markup

### 6.1 Literal template markup

Markup written directly in the template is emitted as-is. It is authored by
the template owner, not by the bound data.

### 6.2 Composed fragments

Some callers build a fragment programmatically and want it inserted without
escaping. The library exposes a marker type for exactly this purpose.

### 6.3 Only the library's marker counts

Only an instance of the library's exported trusted-markup type bypasses
escaping. The type is constructed by the library; a value cannot become an
instance by being shaped like one. A plain object or string arriving from
bound data — including an object carrying fields such as `__safe`, `safe`,
`trusted` or a `toString` that returns markup — is ordinary data and is
escaped like any other value.

## 7. Linkify

### 7.1 Order

Plain-text link detection runs on character data after that data has been
HTML-escaped. Linkify only adds anchors; it must not undo escaping or
reintroduce raw characters.

### 7.2 Link policy applies

Every link produced by linkify is subject to the link policy in §4.1. A URL
found in text that does not satisfy the policy is left as plain text. The
matched value is escaped again before it is placed into the generated
attribute, so a match that contains characters meaningful to markup cannot
break out of the anchor.

## 8. Entry points

### 8.1 Shared machinery

The page, email and preview entry points all use the same compiler and the
same escape functions. A template rendered through any of the three must
produce the same escaped output for the same data. An entry point may not
carry its own context parser, its own escape rules, or its own link check.

## 9. Compilation and caching

### 9.1 Compilation result

Compiling a template produces the ordered text and slot segments together
with the context assigned to each slot. Compilation depends only on the
template source.

### 9.2 Cache validity

A compiled template is valid only for the template content it was produced
from. When a template is edited, later renders must use a compilation of the
new content, including the new context assignments. A cached compilation may
only be reused when it corresponds to the current content of that template.

### 9.3 Failure

A template that violates §3.4 fails at compile time. The error is reported
with the template id so the console can show it to the author.
