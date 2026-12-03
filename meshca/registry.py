"""Mapping a workload's attested selectors onto a registration entry.

This module turns a set of attested selectors into the entry the issuance
path works with; the selector semantics themselves are in
docs/registration.md §2 and §3.
"""

from __future__ import annotations

from dataclasses import dataclass

from .errors import RegistrationError
from .selectors import parse_selector
from .store import RegistrationEntry, Registry


@dataclass(frozen=True)
class MatchResult:
    """The entry a workload resolved to, with the evidence for the decision."""

    entry: RegistrationEntry
    matched_selectors: tuple[str, ...]
    considered: int


def _normalise(selectors) -> frozenset[tuple[str, str, str]]:
    return frozenset(parse_selector(selector) for selector in selectors)


def _trust_domain_of(entry: RegistrationEntry) -> str:
    return entry.spiffe_id.split("/", 3)[2].lower()


def _matching_entries(
    attested: frozenset[tuple[str, str, str]],
    registry: Registry,
    trust_domain: str | None,
) -> list[RegistrationEntry]:
    """The enabled entries that apply to ``attested``.

    An entry's selectors are a conjunction (docs/registration.md 2.3):
    it applies only when *every* selector it declares is in the attested
    set.  Extra attested selectors do not prevent a match.
    """

    found: list[RegistrationEntry] = []
    for entry in registry.enabled_entries():
        if trust_domain is not None and _trust_domain_of(entry) != trust_domain.lower():
            continue
        if _normalise(entry.selectors) <= attested:
            found.append(entry)
    return found


def _select(
    candidates: list[RegistrationEntry],
) -> RegistrationEntry:
    """Pick the entry to use among the candidates.

    Specificity is the number of selectors an entry declares
    (docs/registration.md 3.1).  A unique most-specific candidate wins;
    a tie means the request is ambiguous and is rejected rather than
    broken by insertion order or ``entry_id``.
    """

    highest = max(len(entry.selectors) for entry in candidates)
    winners = [entry for entry in candidates if len(entry.selectors) == highest]
    if len(winners) == 1:
        return winners[0]
    ids = sorted(entry.entry_id for entry in winners)
    raise RegistrationError(
        f"{len(winners)} entries ({', '.join(ids)}) match with equal specificity; "
        "refusing to choose one",
        code="ambiguous_match",
    )


def match(
    selectors,
    registry: Registry,
    *,
    trust_domain: str | None = None,
) -> MatchResult:
    """Return the registration entry that applies to ``selectors``.

    ``selectors`` is the set of selectors produced by the workload attestors.
    ``trust_domain`` optionally narrows the candidate entries to one trust
    domain.

    Raises :class:`RegistrationError` with code ``no_match`` when no entry
    applies.
    """

    attested = _normalise(selectors)
    if not attested:
        raise RegistrationError("no attested selectors supplied", code="no_match")

    candidates = _matching_entries(attested, registry, trust_domain)
    if not candidates:
        raise RegistrationError(
            f"no registration entry matched {len(attested)} attested selector(s)",
            code="no_match",
        )

    best = _select(candidates)
    matched = tuple(
        sorted(selector for selector in best.selectors if parse_selector(selector) in attested)
    )
    return MatchResult(entry=best, matched_selectors=matched, considered=len(candidates))
