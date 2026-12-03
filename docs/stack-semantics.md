# pamchain stack semantics

This document is the normative description of how a pamchain stack file is
parsed and evaluated. It describes required behaviour only; it does not
prescribe an implementation.

## 1. File format

A stack file is UTF-8 text. Blank lines and lines whose first non-blank
character is `#` are comments and are ignored.

Each remaining logical line is one entry:

```
<type> <control> <module> [argument ...]
```

* `type` is one of `auth`, `account`, `password`, `session`.
* `control` is one of the keywords `required`, `requisite`, `sufficient`,
  `optional`, or a bracketed action list described in §3.
* `module` names an entry in the module registry.
* arguments are whitespace-separated and are passed to the module function.

### 1.1 Line continuation

A physical line whose last non-whitespace character is a backslash continues
on the next physical line. The backslash and any whitespace after it are
removed; leading whitespace on the continuation line is discarded; the two
pieces are joined with a single space. Any number of continuation lines may
follow. A backslash that is not the last non-whitespace character of the
line is an ordinary character.

Continuation applies before tokenising: the result is one logical entry,
and the joined line's entry counts as one entry for jump purposes.

### 1.2 `include` and `substack`

An entry whose module word is `include` or `substack` names another stack
file instead of a registry module; the control field is still required:

```
auth    required  include   common-auth
session required  substack  local-session
```

The target name has no extension; `.stack` is appended when the file is
loaded. Target lookup is described in §4. For `include` the control field is
ignored; for `substack` it governs the single code the substack contributes
(§4.1).

## 2. Configuration-level `@include`

A line whose first non-blank character is `@include` pulls the named file
into the current file at that position:

```
@include common/global
```

`@include` is a textual splice of configuration: it may appear between
entries and contributes entries as if they had been written in place. It is
processed while the file is loaded, before evaluation. `@include` paths are
resolved relative to the directory of the file containing the directive
(§4.2).

`@include` is not a module type and has no control field. An `@include`
line has exactly one argument.

## 3. Control flags

### 3.1 Keyword controls

| Control | On success | On failure |
|---|---|---|
| `required` | continue; the entry contributes SUCCESS to the result | continue; the stack's result becomes AUTH_ERR unless a stronger failure is already recorded |
| `requisite` | continue; the entry contributes SUCCESS to the result | stop immediately; the stack's result is the module's failure code |
| `sufficient` | if no earlier entry has recorded a failure **and** no `requisite` entry remains later in the stack, stop immediately with SUCCESS; otherwise continue and contribute SUCCESS | continue; the entry contributes IGNORE |
| `optional` | continue; the entry contributes SUCCESS | continue; the entry contributes IGNORE |

A `sufficient` entry can only short-circuit to success when every entry
before it has succeeded (or been ignored without a recorded failure) **and**
no `requisite` entry remains later in the stack. A later `requisite` entry
must still be reached, because its failure has to fail the whole stack
(INC-1041). When a `requisite` remains, a `sufficient` success contributes
SUCCESS and evaluation continues.

`requisite` is the only keyword control that aborts on its own failure.
It never defers its failure to the end of the stack.

### 3.2 Bracketed action lists

A bracketed control has the form:

```
[action=value action=value ...]
```

Values are non-negative integers or the words `ok`, `done`, `bad`, `ignore`,
`reset`. The action names are the module return codes:

| Action | Return code |
|---|---|
| `success` | `PAM_SUCCESS` |
| `new_authtok_reqd` | `PAM_NEW_AUTHTOK_REQD` |
| `auth_err` | `PAM_AUTH_ERR` |
| `cred_insufficient` | `PAM_CRED_INSUFFICIENT` |
| `authinfo_unavail` | `PAM_AUTHINFO_UNAVAIL` |
| `maxtries` | `PAM_MAXTRIES` |
| `acct_expired` | `PAM_ACCT_EXPIRED` |
| `session_err` | `PAM_SESSION_ERR` |
| `cred_unavail` | `PAM_CRED_UNAVAIL` |
| `cred_expired` | `PAM_CRED_EXPIRED` |
| `user_unknown` | `PAM_USER_UNKNOWN` |
| `perm_denied` | `PAM_PERM_DENIED` |
| `try_again` | `PAM_TRY_AGAIN` |
| `ignore` | `PAM_IGNORE` |
| `abort` | `PAM_ABORT` |

Every action except `ignore` may be followed by `=N`. The default action,
used for any return code not named explicitly, is `bad`.

| Value | Meaning |
|---|---|
| `ok` | success; continue; a later `sufficient` may still short-circuit |
| `done` | success; return SUCCESS immediately, regardless of earlier failures |
| `bad` | failure; continue; record the return code as a stack failure |
| `ignore` | neither success nor failure; continue |
| `reset` | clear all recorded failures, then treat as `ok` |
| `N` (integer) | jump `N` entries forward from the entry after this one; `N=0` means the next entry. A jump past the end of the stack returns the current overall result. Jumps count **evaluated entries**, after `include` expansion, not physical source lines. |

An action word that is not in the table above is a configuration error and
must be reported while parsing; it must not be silently dropped. A value
that is neither one of the five words nor a non-negative integer is also a
configuration error.

### 3.3 Combining results

When evaluation reaches the end of the stack (or a jump past its end):

* If any failure was recorded, the result is the **highest-priority**
  failure code recorded, not simply the last one. Priority order is defined
  in §7.1.
* Otherwise, if at least one entry contributed SUCCESS or DONE, the result
  is SUCCESS.
* Otherwise the result is IGNORE.

## 4. Loading and nesting

### 4.1 `include` versus `substack`

The control field of an `include` entry is not used. The control field of a
`substack` entry decides what the substack's single result code does in the
caller, exactly as if that one code had come from a module:

* `required` — a failing substack records its code and evaluation continues.
* `requisite` — a failing substack aborts the calling stack immediately.
* `sufficient` — a succeeding substack may short-circuit under the same rule
  as a `sufficient` module entry (§3.1).
* `optional` — the substack's result is ignored on failure.
* a bracketed list — the substack's single code is mapped through the action
  list as if it were a module result.

`include` splices the target's entries into the current stack in place. The
included entries share the current stack's result accumulator and jump
positions: a `success=N` in the including stack counts the included entries
like its own, and a failure inside the included file is a failure of the
whole stack. An included file may contain entries of any module type, but
only entries matching the phase being evaluated run.

`substack` evaluates the target as a **separate stack**. The substack
computes its own result from its own entries and returns exactly one code
to the caller:

* SUCCESS if the substack's own overall result is SUCCESS;
* IGNORE if the substack recorded no success and no failure;
* the substack's failure code otherwise.

The substack's internal accumulator and jump positions are independent of
the caller's. A jump in the substack cannot reach past its end; a jump in
the caller counts the substack entry as one entry however many physical
entries the substack contains.

### 4.2 Path resolution

* A bare stack name passed to `include`/`substack` is resolved against the
  stack search path: the directory of the file that referenced it first,
  then the configured stack directory.
* An `@include` path is resolved against the directory of the file that
  contains the directive. It is **not** resolved against the process working
  directory. A relative `@include` must load the same file regardless of the
  directory the service was started from.
* An absolute path is used as given.

A missing target is a configuration error, not a runtime module failure.

### 4.3 Depth and cycles

Nesting of `substack` is limited to **16** levels below the service's
top-level stack. Attempting to open a 17th level is a configuration error.

Every stack currently being loaded is tracked. If a load would re-enter a
stack file that is already open in the current chain (a cycle), that is a
configuration error reported at load time; the interpreter must not recurse
until the recursion limit is hit.

The same depth and cycle rules apply to `@include` graphs.

## 5. Phase semantics

A request names one phase. Only entries of that type participate. Entries of
other types are skipped entirely (they neither succeed, fail, nor count as
jumps).

### 5.1 auth

`auth` uses the general rules of §3 and §7.

### 5.2 account and session

`account` and `session` have their own result rules, independent of `auth`:

* In `account` and `session`, a `sufficient` success **does not**
  short-circuit the stack. Evaluation continues to the end so that every
  entry is consulted. (A later `requisite` failure still fails the stack;
  a later `required` failure still fails the stack.)
* A `requisite` failure still aborts immediately in every phase.
* In `session`, an entry that successfully **opens** a session (module
  return SUCCESS with `open` requested, see §6.2) must be closed before the
  request completes if a later entry fails. Closing happens in reverse order
  of opening. A failure in a later entry does not skip the close of
  already-opened sessions.
* The overall result of `account`/`session` is computed by §3.3.

### 5.3 dispatch

The requested phase selects the entry type. A service request for `account`
must evaluate `account` entries and must not evaluate `auth` entries, and
vice versa.

## 6. Module arguments

### 6.1 Password phase token passing

Argument `try_first_pass`: if a previous password token is available in the
request, pass it to the module; if no token is available, **do not call the
module** and treat the entry as IGNORE.

Argument `use_first_pass`: if a previous token is available, pass it;
if not, the entry fails with `PAM_AUTH_ERR` without calling the module.

Argument `get_authtok` (or no token argument): the module is called without
a previous token; it may return `PAM_NEW_AUTHTOK_REQD`, which starts a token
exchange. A module must never be handed an empty placeholder token in place
of a missing one.

Other arguments are passed through unchanged.

### 6.2 Session open/close

Session modules accept an operation argument, `open` or `close`. The same
module may be opened once and closed once. `close` is only sent to modules
that were opened successfully, and only after the stack is no longer adding
new opens. If an `open` fails, no `close` is sent for that module.

## 7. Results

### 7.1 Failure precedence

When more than one failure code has been recorded, the reported result is
chosen by the following order, highest priority first:

1. `PAM_ABORT`
2. `PAM_PERM_DENIED`
3. `PAM_ACCT_EXPIRED`
4. `PAM_AUTHINFO_UNAVAIL`
5. `PAM_USER_UNKNOWN`
6. `PAM_MAXTRIES`
7. `PAM_AUTH_ERR`
8. `PAM_CRED_INSUFFICIENT`
9. `PAM_CRED_UNAVAIL`
10. `PAM_CRED_EXPIRED`
11. `PAM_SESSION_ERR`
12. `PAM_TRY_AGAIN`

Codes not in this list rank below all listed codes, except `PAM_SUCCESS`
and `PAM_IGNORE`, which are never failures.

### 7.2 Return codes

| Name | Value |
|---|---|
| `PAM_SUCCESS` | 0 |
| `PAM_AUTH_ERR` | 7 |
| `PAM_NEW_AUTHTOK_REQD` | 12 |
| `PAM_CRED_INSUFFICIENT` | 8 |
| `PAM_AUTHINFO_UNAVAIL` | 9 |
| `PAM_MAXTRIES` | 11 |
| `PAM_ACCT_EXPIRED` | 13 |
| `PAM_SESSION_ERR` | 14 |
| `PAM_CRED_UNAVAIL` | 15 |
| `PAM_CRED_EXPIRED` | 16 |
| `PAM_USER_UNKNOWN` | 10 |
| `PAM_PERM_DENIED` | 6 |
| `PAM_TRY_AGAIN` | 17 |
| `PAM_IGNORE` | 25 |
| `PAM_ABORT` | 26 |

`PAM_NEW_AUTHTOK_REQD` is a failure code for result precedence purposes but
does not abort a `required` entry's continuation.

## 8. Configuration errors

The following are configuration errors, reported as `ConfigError` while
loading or parsing, and never silently coerced:

* unknown action word or malformed value in a bracketed control;
* a bracket list with no `success` and no `default` action;
* `@include` with a missing or unreadable target;
* `include`/`substack` with a missing target;
* substack nesting deeper than 16;
* a cycle in `include`/`substack`/`@include` references;
* an unknown phase in a service request.
