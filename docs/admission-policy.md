# Admission policy

This document defines the checks the platform runs on a workload before it is
dispatched, and the fields the platform owns regardless of what a manifest
says. Decoding and key handling are defined in `decode-rules.md`.

## 7. Pipeline stages

### 7.1 Order of stages

A release request is processed in this order:

1. decode the base manifest;
2. decode each overlay in the order given on the command line;
3. combine the base with the overlays (base first, then each overlay in turn);
4. run admission against the combined result;
5. dispatch the combined result to the scheduler.

The object admission sees must be the object that is dispatched. A check that
runs on the base alone cannot vouch for a value an overlay introduced later.

### 7.2 Protected fields

Some fields belong to the platform. They are set by the platform's own base
manifest and may not be changed by an environment overlay, whatever the overlay
says. The protected paths are:

| Path | Notes |
| --- | --- |
| `service-account` | identity the workload runs as |
| `security-context` | pod-level security context, all fields |
| `containers[].image` | image reference, tag and digest |
| `containers[].security-context` | container-level security context, all fields |

When a base manifest defines a protected path, an overlay's value for that path
is ignored. An overlay may not introduce a protected path that the base leaves
unset either; the platform's base is the only source for these fields. Paths
outside the list merge normally, with the overlay's value winning.

Because protection is checked during the merge, the merged document — not the
base alone — is what admission and dispatch see.

## 8. Admission rules

### 8.1 Pod security

- `security-context.privileged` must not be `true`.
- `security-context.run-as-non-root`, when present, must be `true`.

### 8.2 Container security

For each container:

- `image` must be non-empty;
- the image reference must not end in the mutable tag `:latest`;
- `security-context.privileged` must not be `true`;
- `security-context.allow-privilege-escalation` must not be `true`;
- `security-context.run-as-non-root`, when present, must be `true`;
- `security-context.read-only-root-filesystem`, when present, must be `true`.

Image references are compared after scalar normalization (`decode-rules.md`
§5.1), so a tag written as `:Latest` or with padding is treated the same as
`:latest`.

## 9. Errors

Admission collects every violation in one pass and reports them together. Each
violation names the path that failed and the rule that rejected it. A request
with at least one violation is not dispatched.
