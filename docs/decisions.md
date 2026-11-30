# Caching and Policy Reload

Decision caching keeps the hot path cheap. Policy reloads must never let a stale
decision survive. This document is normative.

## §1 Decision cache

### §1.1 What is cached

A decision is the outcome (allow or deny) for one (request, policy) pair. The
cached value is just the outcome; identity headers are rebuilt from the token on
every allowed request.

### §1.2 Cache key

A cache key must include all of the following:

- the **subject** (`sub`),
- a **hash of the scope set** the token carries,
- the **route id**,
- the **method** of the request, and
- the **policy version** currently loaded.

Two requests that differ in any of these must not share a cache entry. In
particular, the same subject asking with a different scope set, or with a
different method, must be recomputed rather than served a stale outcome.

### §1.3 Version in the key

The policy version is part of the key. When the version changes, previously
computed keys no longer match, so old entries cannot be served.

### §1.4 Time to live

- **Deny** outcomes are cached for at most **10 seconds**.
- **Allow** outcomes are cached for at most **60 seconds**.

The two lifetimes differ because a deny is more likely to be the result of a
transient condition and must recover sooner. Both are upper bounds, not
targets.

## §2 Policy reload

### §2.1 Trigger

The policy table is reloaded when the policy file changes and on an explicit
reload signal.

### §2.2 Version bump and invalidation

Every successful reload **increments** the policy version. Because the version
is part of every cache key (§1.3), incrementing it invalidates every previously
cached decision. Reload must not rely solely on dropping a pointer to a cache:
the version change is what makes old entries unreachable.

### §2.3 Failed reload

A reload that fails to parse or validate leaves the previous policy in place and
does not change the version.
