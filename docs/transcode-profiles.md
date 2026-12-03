# Transcode profiles and request handling

This document defines the intended behaviour of the media transcode service. It
states requirements only; it deliberately does not prescribe code structure or
algorithms beyond what the contract needs.

## 1. Request model

A transcode request is submitted either to the asynchronous worker
(`cmd/worker`) or to the synchronous thumbnail endpoint (`cmd/api`). Both entry
points accept the same logical request:

| Field        | Meaning                                                    |
|--------------|------------------------------------------------------------|
| `source_key` | Key of the uploaded source object                           |
| `preset`     | Named rendering preset                                      |
| `format`     | Output container (`mp4`, `webm`, `jpg`)                     |
| `resolution` | Output size written as `widthxheight`                       |
| `bitrate`    | Optional video bitrate expression                           |
| `watermark`  | Optional watermark text                                     |

## 2. Validation

### §2.1 Preset and format

`preset` must be one of the supported preset names. `format` must be one of the
supported output containers. Unknown values are rejected before any rendering
work begins.

### §2.2 Bitrate

See §3.2.

### §2.3 User-controlled values never reach the command line unchecked

Every user-controlled field — source key, preset, format, resolution, bitrate
and watermark — must pass validation in the `profile` package before any value
derived from it is placed into an ffmpeg argument vector. Validation is a
precondition of rendering, not a suggestion: a request that fails validation
must not produce an ffmpeg invocation.

Validation is not merely "the field is present". Each field has a syntactic
contract (§3.1, §3.2, §4.4, §6.1) and the full request must satisfy all of them
together.

### §2.4 Complete request validation

Validating a request means validating the request as a whole. A check that
verifies only one field does not satisfy §2.3. The entry points described in
§9.1 depend on this.

## 3. Output geometry and rate

### §3.1 Resolution

A resolution is exactly two decimal integer segments joined by a single
lowercase `x`:

```
widthxheight
```

Both segments are decimal integers in the inclusive range 1..8192. The
following are **not** valid resolutions:

- `1920x1080x2` — three segments (trailing data is not ignored)
- `0x1080` — width below the minimum; zero is not a valid dimension
- `1e3x100` — exponent notation is not an integer literal
- `1920X1080` — the separator is lowercase `x`
- `1920x` — missing height
- empty string, whitespace, signs, or any non-ASCII digits

A resolution that fails any of these conditions is rejected.

### §3.2 Bitrate

A bitrate is one or more ASCII decimal digits followed by an optional single
unit suffix, either `k` or `M` (lowercase k, uppercase M). The empty string
means "not specified" and is allowed. Examples of valid values: `800`, `800k`,
`5M`. Examples of invalid values: `8Mbit`, `800K`, `-1`, `1.5M`, `M`, ` 800`.

Invalid bitrate expressions are rejected.

## 4. Watermark

### §4.1 Placement

When a watermark is supplied, the rendered output carries it as an overlay.

### §4.2 Empty watermark

An empty watermark means "no overlay". This is a valid request and the
filtergraph contains no watermark segment.

### §4.3 Size

Watermark font size derives from the selected preset.

### §4.4 Allowed characters

Watermark text may contain only printable characters and spaces. In addition,
the following characters are **not** allowed anywhere in the text:

- `:` (colon)
- `,` (comma)
- `'` (single quote)
- `\` (backslash)
- `%` (percent)
- newline (`\n`), carriage return (`\r`) and any other control character

The intent is that the watermark is inert data: whatever the text, it cannot
change the structure of the filtergraph. A request whose watermark violates
these rules is rejected.

## 5. Presets

Supported presets are `standard` and `promo`. A preset determines the watermark
font size and may later determine other rendering defaults. Unknown presets are
rejected.

## 6. Filtergraph

### §6.1 Structure

The filtergraph is a comma-separated list of segments. Each segment is
`name=parameters`. For this service the graph contains:

- at most one `drawtext` segment, present only when a watermark is set
- exactly one `scale` segment

Within a segment's parameters, the characters comma, colon, single quote and
backslash are structural. They must not appear as literal user data inside a
segment. Therefore no user-controlled value may be interpolated into the graph
in a way that can introduce one of those characters into a segment.

Consequence: given a valid request, parsing the graph on commas yields a
predictable number of segments (one or two), and the text of the watermark
cannot create an additional segment or terminate a quoted region early. This
property must hold whether the watermark is accepted by §4.4 or not: if the text
is accepted, it does not alter the segment structure; if it cannot be represented
safely, the request is rejected.

### §6.2 Escaping is not a substitute for validation

Escaping applied at one call site does not satisfy §2.3 or §6.1 for other call
sites. Every path that builds a filtergraph must uphold the same invariant.

## 7. Destination paths

### §7.1 Layout

An output path is derived from the source key: the source key's extension is
replaced by the requested output format, and the result is resolved beneath the
configured output root.

### §7.2 Containment

The resolved destination must lie inside the output root directory:

- the path is normalised with `filepath.Clean` (and, where relevant, made
  absolute) before the containment check
- containment is decided on path components, not raw string prefixes, so a
  sibling directory whose name merely begins with the root's name is outside the
  root
- `..` segments that climb out of the root are rejected
- after cleaning, the destination must equal the root or be a descendant of it

Examples that must be rejected when the root is `/out`:

- `/out/../out2/x.mp4`
- `/out2/x.mp4`
- `/out/../../etc/passwd`

Examples that must be accepted:

- `/out/x.mp4`
- `/out/uploads/clip.mp4`

A destination outside the root is an error; nothing is written.

## 8. Deduplication

### §8.1 Cache key inputs

Two requests may share a rendered result only when all of the following are
identical:

- source key
- output format
- the final filtergraph actually handed to ffmpeg
- the watermark text
- the watermark/layout version

The key must be unambiguous: distinct input tuples must not collide. Concatenating
fields without a separator that cannot occur in a field is not sufficient; the
key must preserve field boundaries.

### §8.2 Consequences

- Requests that differ only in the raw spelling of a parameter but produce the
  same final filtergraph and watermark may share a result (dedupe is based on
  what is rendered, not on how it was typed).
- Requests that produce different final filtergraphs, or that carry different
  watermark text, must not share a result.
- Changing the watermark/layout version invalidates previously cached entries.
- The same key derivation is used by every entry point that consults the cache.

## 9. Entry points

### §9.1 Identical validation

The asynchronous worker and the synchronous thumbnail endpoint must apply the
same validation to the same request. Given one request, both must reach the same
accept/reject decision for the same reason. Neither entry point may use a
weaker check than the other.

### §9.2 Synchronous execution

The synchronous endpoint builds an ffmpeg invocation and executes it directly,
passing arguments as a vector. It must not route the request through a shell
(`sh -c` or equivalent), because shell parsing would re-interpret user data that
validation or argument-vector construction was meant to contain. The
asynchronous worker likewise executes ffmpeg directly with an argument vector.

### §9.3 Errors

Validation failures are reported as client errors (the synchronous endpoint
responds 400) and the asynchronous worker logs and skips the job. Rendering
failures are reported separately (the synchronous endpoint responds with a
gateway-style error). In no case does a request that fails validation reach
ffmpeg.
