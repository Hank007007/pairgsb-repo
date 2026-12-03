# mintmount — file contract

This document is about the bytes on disk: where they may live, who may read
them, and what a reader can observe. It applies to every file mintmount
creates, including temporary files it only intends to keep for a moment.

## 1. Where files live

The state directory is the only place mintmount writes. Output files are named
by configuration and may sit in a subdirectory of the state directory (one
lease, one file is the common case). Nothing outside that tree is mintmount's
business.

## 2. Paths

### 2.1 Confinement

Every path mintmount touches must resolve beneath the configured root. This
holds for the path as configured, for the path after joining, and for the
temporary file used to prepare a replacement. Two shapes are specifically out
of bounds:

- a sibling that merely shares a textual prefix with the root (`/run/mm` vs
  `/run/mm-evil` is not inside `/run/mm`), and
- a path that includes a symbolic link pointing outside the root.

Resolution is lexical and symlink-aware at the same time: a path is accepted
only if its components, after following links as they exist at that moment,
remain under the root. A check performed when the process starts and never
again is not enough — the directory tree can change underneath a long-running
sidecar, so the check belongs immediately before the write (or removal) that
uses the path.

The comparison is on whole path components, not on raw string prefixes, and
it treats the root itself as inside.

### 2.2 Temporary file names

The intermediate file used for atomic replacement is created in the same
directory as its destination (the rename must not cross filesystems) and has a
name that cannot be confused with a configured output. It is removed if it is
still around after the replacement, whether the operation succeeded, failed,
or the process died between the two.

### 2.3 Permissions

The configured mode is the only acceptable mode for a credential file, and it
must hold from the instant the path first becomes visible. There is no
interval — however short, however unlikely to be sampled — in which the file
is world-readable and then becomes private. A reader that opens the file as
soon as it appears must find the configured mode already in force, and a
process killed at any point must leave behind either the previous version at
the old mode or the new version at the configured mode.

The same applies to intermediate files: if such a file is exposed, it is
exposed at the configured mode.

Ownership is not managed; the process runs as the application's user and
creates everything as that user.

## 3. Content

### 3.1 Templates are total

A template is rendered against exactly one lease response. If the template
mentions a key the response does not contain, that is a hard error: the
sidecar does not guess, does not substitute a placeholder, and does not write
a file that mentions the missing key in any rendered form. The error reaches
the caller. Any previous version of that output stays exactly as it was.

### 3.2 Encoding

Output is UTF-8 text assembled by the template. No newline is added or
removed beyond what the template produces. File mode is per §2.3; file type is
a regular file.

## 4. Durability

A successful replacement means a subsequent open of the destination sees the
new content. The intermediate file's data is flushed before the replacement
becomes visible, so a crash immediately after a successful replacement does
not leave a destination whose bytes were never written.

## 5. Removal

When a file is withdrawn because its lease expired, the destination path must
cease to name a readable file. Removal follows §2.1 and §2.3 in the obvious
way: only paths under the root are removed, and nothing about the removal
widens permissions on anything else.

## 6. Summary table

| Rule | Requirement |
|---|---|
| §2.1 | Every path resolves under the root; symlinks never escape; checked at use. |
| §2.2 | Temp files are same-directory, non-colliding, and cleaned up. |
| §2.3 | Configured mode in force from first visibility, including temp files. |
| §3.1 | Missing template key is a hard error; previous output untouched. |
| §3.2 | UTF-8 text, regular file. |
| §4 | Data flushed before the replacement is visible. |
| §5 | Expired credentials are removed, not emptied or stubbed. |
