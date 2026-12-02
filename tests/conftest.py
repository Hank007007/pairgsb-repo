"""Shared fixtures for the test suite."""

from __future__ import annotations

import pytest

from elevgate import Elevgate


@pytest.fixture
def service():
    svc = Elevgate()
    svc.directory.add_role("db-ops", grants={"read", "write"})
    svc.directory.add_role("namespace-ops", grants={"read", "exec"})
    svc.directory.add_role(
        "db-prod-admin", grants={"read", "write", "drop"}, high_risk=True
    )
    for person in ("alice", "bob", "carol", "dave"):
        svc.directory.add_person(person)
    svc.directory.add_role_member("db-ops", "bob")
    svc.directory.add_role_member("db-ops", "carol")
    svc.directory.add_role_member("db-prod-admin", "bob")
    svc.directory.add_role_member("db-prod-admin", "carol")
    return svc


@pytest.fixture
def make_request(service):
    def _make(**overrides):
        payload = dict(
            requester="alice",
            target_role="db-ops",
            scope="read",
            duration_seconds=3600,
            reason="prod incident 4711",
        )
        payload.update(overrides)
        return service.request(**payload)

    return _make
