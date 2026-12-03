# pamchain design notes

This document records the intended behaviour of pamchain: the model the
implementation is meant to realise. It describes invariants and observable
outcomes, not code structure.

## Purpose

pamchain evaluates a service's authentication stack the way a PAM
configuration layer does. A service (`login`, `sshd`, `sudo`, …) is a stack
file; a request names a phase and is answered with one PAM result code.

## Data model

* A **stack file** is a list of entries. Each entry has a phase
  (`auth`, `account`, `password`, `session`), a control, a module name and
  arguments.
* An **action map** is what a bracketed control parses to: a mapping from
  every module result name to one of `ok`, `done`, `bad`, `ignore`,
  `reset`, or a non-negative jump count. Any result code not named falls back
  to the `default` action, and the default default is `bad`.
* A **loaded stack** is the entry list after `@include` splicing. A
  **flattened stack** additionally expands `include` in place and keeps
  `substack` as a single reference.
* A **request context** carries the user, the password token (if any), and an
  audit trail of module calls and session operations.

## Invariants

### Parsing

1. Every action name in a bracketed control is meaningful. A name outside the
   documented set, a non-numeric non-word value, or a bracket list with
   neither `success` nor `default` is a `ConfigError`.
2. Line continuation works whenever the backslash is the last
   non-whitespace character; indentation on the continuation line is
   discarded, and the joined result is one logical entry.
3. `include`/`substack` entries are structurally distinct from module
   entries; neither is handed to the module registry.

### Evaluation

4. A `requisite` failure terminates the stack immediately with that code.
   Nothing after it runs.
5. A `sufficient` success may short-circuit only if no failure is already
   recorded **and** no `requisite` entry remains later in the stack.
6. A bracketed jump counts evaluated entries after `include` expansion, not
   physical source lines. `success=0` advances one entry; a jump past the
   end returns the accumulated result.
7. When several failures have been recorded, the reported code is the
   highest-priority one per the §7.1 ordering, not the most recent.
8. `done` returns success immediately even if earlier failures were
   recorded; `reset` clears recorded failures and continues.
9. `include` contributes its entries to the caller's accumulator and jump
   space. `substack` computes an independent result and contributes exactly
   one code to the caller.
10. Substack depth is capped at 16; a cycle in `include`/`substack`/`@include`
    is diagnosed at load time. Neither may be discovered by exhausting the
    interpreter stack.
11. `@include` is resolved against the directory of the file that contains
    the directive, so the loaded configuration does not depend on the
    process working directory.

### Phases

12. The requested phase selects which entries run; entries of other phases
    are skipped entirely.
13. `account` and `session` consult every entry: a `sufficient` success does
    not end the stack. Their overall result still follows §3.3.
14. In `session`, every module that opened successfully is closed exactly
    once, in reverse open order, before the request completes — including
    when a later entry fails.
15. In `password`, `try_first_pass` with no previous token does not call the
    module (the entry is IGNORE). `use_first_pass` with no previous token
    fails with `PAM_AUTH_ERR` without calling the module. A module is never
    passed an empty placeholder in place of a missing token.

### Service boundary

16. `authenticate` evaluates the phase it is given. A request for `account`
    must not run `auth` entries.
17. Stack contents are re-read when the underlying files change; a cached
    parse may not outlive an edit to the service stack or any file it
    includes.

## Observable outcomes (examples)

| Situation | Expected result |
|---|---|
| `sufficient` succeeds, a later `requisite` would fail | stack fails with the requisite's code |
| `required` fails then `sufficient` succeeds, no later requisite | SUCCESS |
| `[success=3 default=ignore]` after an `include` of two entries | jump counts the expanded entries |
| mutual `substack` references | `ConfigError` at load time |
| service started from another directory, relative `@include` | same fragment loaded |
| `account` request against a stack whose only auth entry fails | account entries decide the result |
| password stack `try_first_pass` with no token | module not called, entry IGNORE |
| session entry fails after a keyring module opened | keyring receives `close` |

## Non-goals

pamchain is an evaluator, not an authentication backend. Modules are
simulated; the interesting surface is the stack language and its evaluation
rules.
