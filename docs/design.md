# Design

`toksieve` converts untrusted rich text into a smaller, safe fragment of HTML.
It is deliberately split in two: one layer reads the source text, the other
decides what may leave the process. The split exists so that the decision
logic can be reasoned about without a parser in the way — but it only holds if
both layers agree on what a value *is*.

## Layers

### Tokenizer (`internal/tok`)

`Tokenize` walks the source once and emits a flat slice of tokens:

| Kind | Payload |
|---|---|
| `Text` | character data, character references resolved |
| `StartTag` | name, attribute list, self-closing flag |
| `EndTag` | name |
| `RawText` | body of a raw text element, verbatim |
| `Comment` | body between the delimiters |

The tokenizer is the only component that sees the original bytes. Its output
is meant to be self-describing: after tokenization no downstream component
needs to re-read the source to know what a token contains.

Two consequences follow, and both are part of the contract:

- Character data is decoded in the tokenizer, because the tokenizer already
  had to decide where the text run ended. Nothing downstream should decode it
  a second time.
- Attribute values are *not* decoded in the tokenizer. The tokenizer only
  delimits them, because the same value is needed in raw form for the writer
  and in decoded form for the policy. Resolving them in one shared place keeps
  the two views from drifting.

### Policy (`internal/sanitize/policy.go`)

`CheckStartTag` and `CheckEndTag` map a token to a `Result`. The policy owns
three decisions:

1. whether the element is allowed at all;
2. which attributes survive on it;
3. whether a link value is acceptable.

Decisions 1 and 2 are list lookups. Decision 3 is a small normalization
pipeline followed by a scheme check. The normalization is the interesting part:
a link value is compared in the form a browser would act on, not in the form it
was typed.

### Renderer (`internal/sanitize/render.go`)

`Sanitize` walks the token slice and writes the tokens the policy admits. The
renderer owns escaping and formatting only. It is not a second policy: the
moment it forms its own opinion about whether a value is safe, the two layers
can disagree and the output reflects whichever one ran last.

## Shared invariants

1. **One value, one decision.** An attribute value is decoded once, in one
   place, and both the policy and the renderer use that decoded value. A value
   is never checked in one form and written in another.

2. **Names compare case-insensitively.** Element names, attribute names and
   URL schemes are compared under ASCII case folding. Case is a presentation
   detail, never a way to address a different entry in a table or to open a
   different element than the one being closed.

3. **A token is judged whole.** The policy returns a verdict for the token;
   the renderer acts on that verdict. There is no per-attribute bypass around
   the policy, and a rejected token is not partially rendered.

4. **Escaping is decided at the boundary.** Text and attribute values are
   written escaped, from the decoded value. Escaped input therefore stays
   escaped: writing decoded text verbatim would turn data back into markup.

5. **A region ends where the specification says it ends.** Raw text ends at a
   matching end tag; a comment ends at either comment terminator. A scanner
   that misses the real end of a region carries the rest of the document into
   it, and the output inherits the mistake.

## Tests

Tests cover representative input: single-level markup, lower-case names,
plain values. The policy is exercised directly through `CheckStartTag`,
`CheckEndTag` and `schemeOf`, and end to end through `Sanitize`.
