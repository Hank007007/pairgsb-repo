# Pickle policy for cache-node intake

Cache nodes exchange objects by serialising them and dropping the blob into a
shared directory.  This layer reads those blobs back and reconstructs only
the classes that the operator has allowed.

Because the allowlist has to be consulted, the layer does not call the
standard library `pickle` module.  Instead it runs its own opcode machine:
`pkg/intake/loader.py::load_blob` is the entry point, the machine lives in
`pkg/opvm/` (`dispatch.py` holds the opcode table, `stack.py` holds the value
stack and memo, `opcodes.py` holds the individual handlers), and the policy
lives in `pkg/policy/allowlist.py` with its configuration in
`config/allowlist.yaml`.

This document describes what the layer is supposed to do.  It deliberately
does not describe how any of it is implemented.

## 2. Entries

### 2.1 Exact names and namespace entries

The `allow` list in `config/allowlist.yaml` accepts two shapes of entry:

- an **exact entry** naming one specific class or function with its module,
  written in full, e.g. `datetime.date`;
- a **namespace entry** whose last component is a single `*`, e.g.
  `legacy.cache.*`.

The two shapes are different things and must be told apart when the file is
read, not conflated into one string.  An exact entry matches exactly one
dotted name.  A namespace entry covers the set of names described in §2.4
and nothing outside it.

The distinction has to survive configuration loading: a namespace entry that
has been rewritten into a bare prefix by the loader no longer carries enough
information to match correctly.

### 2.4 Namespace entries cover direct members only

`x.*` means: every object whose dotted name is `x.` followed by exactly one
component.  It means nothing more.

So `x.Thing` and `x.Other` are covered.  `x.sub.Thing` is not: `sub` is a
module below `x`, and `sub.Thing` is not a direct member of `x`.  A blob
naming `db.models_evil.User` is likewise not covered by `db.models.*` — the
prefix `db.models` is not the prefix of that name; the name is rooted at a
different module.

Matching a namespace entry is therefore a comparison of whole leading
components plus a check that exactly one component follows, not a raw
prefix comparison of characters.

## 5. Reconstruction

### 5.3 Every path to a callable goes through the allowlist

The machine executes opcodes in sequence.  Several of them can turn a value
from the stream into something that is then invoked, instantiated, or
otherwise made to run code:

- a global reference written inline in the stream;
- a global reference assembled from names that arrived on the stack;
- a reduce-style instruction that calls a function with an argument tuple;
- a new-object instruction that instantiates a class;
- an object instruction for the pre-protocol-1 form;
- a build instruction that applies state to an object that was produced
  earlier, including objects retrieved from the memo;
- a persistent-reference instruction whose result is used for any of the
  above.

This list is not an enumeration of opcode names; it is a statement about
outcomes.  Any instruction that can yield a callable, or that can cause a
callable to be invoked, must have its target checked against the allowlist
at the moment of use — not only at the moment a global was first defined.
The check belongs to the use, because the same value can reach different
instructions, and a value stored in the memo can be fetched again and fed to
another instruction later in the same stream.

The check applies to the value actually about to be used, identified by its
module and qualified name, independent of the protocol used to encode the
blob.  A payload that is refused when written at one protocol version must
be refused when the same content is written at any other.

## 7. Persistent references

### 7.2 Unregistered ids are fatal

A persistent reference names an object held outside the blob by an id.  The
intake layer resolves the id against the `persistent` mapping in the config.

If the id is not present in that mapping, the whole blob is refused.  It is
not acceptable to substitute a placeholder, to skip the reference, or to
continue decoding and report the problem only at the end: by then the
reconstructed value is a partial object that callers may treat as valid.

A refusal on this path is a policy failure and carries the same message
constraints as §9.

## 8. Protocol coverage

The same logical payload can be written at protocol 0, 2, 4 or 5, and the
encoder chooses different instructions in each case.  The policy is a
property of the payload, not of the encoding: where one protocol uses an
inline global reference and another assembles the same reference from
stack values, both must reach the same decision.

## 9. Error reporting

A rejected blob raises an exception whose message explains the rule that
was violated and, where useful, a structural detail such as a stream offset
or a memo index.

Messages must never contain the raw bytes of the blob, nor fragments of
them, nor decoded payload strings.  Bytes can contain credentials, personal
data, or terminal control sequences, and the intake log is shipped off the
node.  Name the rule, not the content.

## 10. Scope

Only the classes and functions listed in the configuration may be
reconstructed.  Container types that the machine builds without importing
anything (lists, tuples, dicts, sets, numbers, text, bytes) need no entry.
Everything else does.

Configuration entries are additive.  An object is accepted when at least
one entry covers it, and rejected when none does.
