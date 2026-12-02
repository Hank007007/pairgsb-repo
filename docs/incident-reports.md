# Incident reports

Two production incidents involving aclwarden are summarised below. Both were
traced to the permission decision layer rather than to the storage backend.

## IR-2024-011 — named user gained group access in a shared directory

**Symptom.** A shared project directory carried an ACL that granted a named
user read-only access while the directory's owning group had read, write and
execute. The named user expected read access. Auditing showed the user was able
to create, modify and remove files in the directory.

**What the audit found.** The user was a member of the owning group as well as
being named in the ACL. The decision layer combined the bits from the named
user entry and the entry matched through the group membership, so the user
received the union of the two permission sets rather than the permissions
granted to them as the named user. The requested behaviour is the one described
in §2.2 of `acl-semantics.md`: the matching category determines the permission
set and later categories contribute nothing.

**Remediation.** None of the affected objects were modified during the period
of exposure, but the directory's ACL was corrected and the access reviewed. The
audit recommended re-testing the decision layer with callers that are both
named users and members of the owning group.

## IR-2024-019 — stale decision after ACL replacement

**Symptom.** After an operator replaced the ACL on a directory to remove a
contractor's access, the contractor could still read the directory for several
hours. The ACL itself reflected the intended state; `getfacl` showed no access
for the contractor.

**What the audit found.** The gateway kept a per-request decision cache. The
cache key was derived from the node and the requested operation only, so a
decision recorded for one caller was returned for another caller opening the
same node, and a decision recorded before the ACL replacement continued to be
returned after it. The required behaviour is described in §7 of
`acl-semantics.md`: a decision is valid only for the identity, the full group
set, the requested bits and the ACL version that produced it, and any ACL or
mode change invalidates cached decisions for the node.

**Remediation.** The cache was flushed by hand pending the decision-layer work.
The audit recommended exercising the gateway with two distinct callers and with
an ACL change between two otherwise identical requests.
