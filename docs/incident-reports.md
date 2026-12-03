# Incident reports

Two incidents from the mesh's history. They are the reason several rules in
`registration.md` and `svid-issuance.md` are stated as MUSTs rather than
left to implementation taste.

## INC-2023-014 — shared UID, wrong identity

**Summary.** A batch host ran two workloads under the same Unix UID, 1001.
One of them, a reporting sidecar, was registered with the selector
`unix:uid=1001` alone. The other, the payments ledger, was registered with
`unix:uid=1001` **and** `k8s:sa=ledger`.

**What happened.** The ledger came up first and obtained an SVID for
`spiffe://example.org/payments/ledger`, as intended. The reporting sidecar
came up on the same host moments later and asked for an SVID. Its attested
selectors were `unix:uid=1001` plus its own service account. The matching
step treated an entry's selector list as a set of alternatives and accepted
the ledger entry because `unix:uid=1001` matched. The sidecar was issued the
ledger's identity and spent the next eight hours able to read ledger
balances over mTLS.

**Why the rules exist.** The conjunction rule (`registration.md` §2.3) and
the specificity rule (§3.1) both come from this incident. So does the ban on
order-based tie-breaking: the reporting sidecar's own entry existed and was
more specific, but it was inserted after the ledger's entry and lost.

**Residual lesson.** The UID was never a workload identity. It was a
collision. Any selector that two workloads can share is a weak selector, and
an entry that relies on one must be combined with a selector that tells them
apart.

## INC-2024-007 — self-asserted SAN

**Summary.** A compromised workload, still holding a valid SVID, asked for a
replacement. Its CSR carried a `subjectAltName` extension listing
`payments-db.internal` alongside its own name.

**What happened.** The CSR validator checked the self-signature and the key
type, then handed the request on. The signer built the certificate from the
request: the SPIFFE ID it had been given and the DNS SAN list that had been
passed through. The requested SAN was copied verbatim. The resulting SVID
was valid for `payments-db.internal`, and the workload used it to reach a
database it had no business reaching. The registration entry had authorised
no such name; the allow-list was never consulted because the CSR's own
extension was treated as part of the request.

**Why the rules exist.** `svid-issuance.md` §5.3 requires a CSR carrying
unauthorised extensions to be rejected whole. `registration.md` §5.1 closes
the DNS allow-list, and §5.4 states that a CSR cannot widen it. The related
finding from the review was that the identity the service *computed* from the
entry and the identity it *signed* were two different values; that is why
`svid-issuance.md` §7 requires the reported identity, the SANs and the
lifetime to be the ones in the certificate.
