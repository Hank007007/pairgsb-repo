# Design notes

`routelathe` separates the routing contract from the mechanisms that carry it
out. The normative description of behaviour lives in
[routing-spec.md](routing-spec.md); this note records how the pieces are meant
to fit together.

## Responsibilities

| Module | Responsibility |
|---|---|
| `lib/router.js` | Public surface: accept registrations, own the route table, delegate dispatch. |
| `lib/validate.js` | Decide whether a pattern string is structurally admissible. |
| `lib/compile.js` | Turn an admitted pattern into a matcher plus its capture names. |
| `lib/params.js` | Decode captured segments into route parameters. |
| `lib/host.js` | Decide whether a request host satisfies a host pattern. |
| `lib/match.js` | Choose among candidate routes and assemble the match result. |
| `lib/cache.js` | Reuse compilation work across registrations. |
| `lib/errors.js` | Registration error type. |

## Boundaries

- **Registration is the validation gate.** A pattern that is not structurally
  admissible must never reach the route table, regardless of the environment
  the process runs in. Validation is part of the contract, not a development
  convenience.
- **Patterns describe literals plus two tokens.** Only a whole-segment `:name`
  or a whole-segment, final `*name` has special meaning. All remaining text is
  matched as written, so punctuation is data rather than syntax.
- **Decoding happens once.** A captured segment is percent-decoded a single
  time. Values that would be `.` or `..` after that single decode are not
  acceptable path segments. A rejected path fails the request rather than
  falling through.
- **Hosts are compared on labels.** Case and an optional port do not affect the
  comparison, and a pattern matches only at a label boundary.
- **Reuse is scoped to identity.** Sharing compiled work or handlers is allowed
  only between registrations that agree on tenant, host, method and pattern.
  Routes are otherwise independent, and a match always returns the handler that
  belongs to the selected route.
- **Specificity outranks registration order.** When more than one route accepts
  a request, a static segment beats a parameter, and a parameter beats a
  wildcard, compared left to right. Registration order only breaks ties.

## Match result

`dispatch` and `matchRoute` return `{ handler, params, route }` or `null`. The
shape of this result is part of the public contract and is stable.
