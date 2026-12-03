"""Baseline tests for the registry: the ordinary single-selector lookup."""

from __future__ import annotations

import pytest

from meshca.errors import RegistrationError
from meshca.registry import match
from meshca.store import RegistrationEntry, Registry


def ledger_entry(**overrides):
    fields = dict(
        entry_id="ledger",
        selectors=("unix:uid=1001",),
        spiffe_id="spiffe://example.org/payments/ledger",
        dns_names=("ledger.payments.svc",),
    )
    fields.update(overrides)
    return RegistrationEntry.create(**fields)


def test_match_returns_single_matching_entry():
    registry = Registry()
    registry.add_entry(ledger_entry())
    result = match(["unix:uid=1001"], registry)
    assert result.entry.entry_id == "ledger"
    assert result.entry.spiffe_id == "spiffe://example.org/payments/ledger"
    assert result.matched_selectors == ("unix:uid=1001",)


def test_match_with_two_selectors_naming_the_same_entry():
    registry = Registry()
    registry.add_entry(ledger_entry(selectors=("unix:uid=1001", "k8s:ns=payments")))
    result = match(["unix:uid=1001", "k8s:ns=payments"], registry)
    assert result.entry.entry_id == "ledger"
    assert result.matched_selectors == ("k8s:ns=payments", "unix:uid=1001")


def test_no_match_raises_registration_error():
    registry = Registry()
    registry.add_entry(ledger_entry())
    with pytest.raises(RegistrationError) as excinfo:
        match(["unix:uid=2002"], registry)
    assert excinfo.value.code == "no_match"


def test_entries_keep_insertion_order():
    registry = Registry()
    registry.add_entry(ledger_entry(entry_id="first"))
    registry.add_entry(ledger_entry(entry_id="second", selectors=("unix:uid=2002",)))
    assert [entry.entry_id for entry in registry.list_entries()] == ["first", "second"]


def test_entry_requires_selectors():
    with pytest.raises(RegistrationError):
        RegistrationEntry.create(
            entry_id="empty",
            selectors=(),
            spiffe_id="spiffe://example.org/payments/ledger",
        )
