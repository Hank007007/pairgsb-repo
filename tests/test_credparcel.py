"""Behavioural tests for the ordinary paths through credparcel."""

from __future__ import annotations

from datetime import datetime, timedelta, timezone

import pytest

from credparcel import LeaseError, Service


NOW = datetime(2026, 1, 15, 12, 0, 0, tzinfo=timezone.utc)


def make_service() -> Service:
    return Service()


class TestIssue:
    def test_issue_returns_a_lease_with_credential(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=15),
            now=NOW,
        )

        assert lease.lease_id
        assert lease.subject == "svc-a"
        assert lease.role == "reader"
        assert lease.scopes == frozenset({"read:invoices"})
        assert lease.issued_at == NOW
        assert lease.expires_at == NOW + timedelta(minutes=15)
        assert lease.credential_version

    def test_requested_ttl_is_clamped_to_role_maximum(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(hours=5),
            now=NOW,
        )

        assert lease.expires_at == NOW + timedelta(hours=1)

    def test_requested_scopes_are_narrowed_to_the_role(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices", "write:invoices"],
            requested_ttl=timedelta(minutes=15),
            now=NOW,
        )

        assert lease.scopes == frozenset({"read:invoices"})

    def test_scopes_outside_the_role_are_rejected(self) -> None:
        svc = make_service()
        with pytest.raises(LeaseError) as excinfo:
            svc.issue(
                subject="svc-a",
                role="reader",
                scopes=["write:invoices"],
                requested_ttl=timedelta(minutes=15),
                now=NOW,
            )

        assert excinfo.value.code == "scope_not_permitted"

    def test_unknown_role_is_rejected(self) -> None:
        svc = make_service()
        with pytest.raises(LeaseError) as excinfo:
            svc.issue(
                subject="svc-a",
                role="nonexistent",
                scopes=["read:invoices"],
                requested_ttl=timedelta(minutes=15),
                now=NOW,
            )

        assert excinfo.value.code == "unknown_role"


class TestRenew:
    def test_renew_extends_expiry(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="editor",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        renewed = svc.renew(
            lease.lease_id,
            requested_ttl=timedelta(minutes=30),
            now=NOW + timedelta(minutes=10),
        )

        assert renewed.lease_id == lease.lease_id
        assert renewed.issued_at == lease.issued_at
        assert renewed.expires_at == NOW + timedelta(minutes=40)

    def test_renewing_an_expired_lease_is_rejected(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=10),
            now=NOW,
        )

        with pytest.raises(LeaseError) as excinfo:
            svc.renew(
                lease.lease_id,
                requested_ttl=timedelta(minutes=10),
                now=NOW + timedelta(hours=2),
            )

        assert excinfo.value.code == "lease_expired"

    def test_renew_with_same_scopes_keeps_them(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices", "read:reports"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        renewed = svc.renew(
            lease.lease_id,
            requested_ttl=timedelta(minutes=30),
            now=NOW + timedelta(minutes=5),
            scopes=["read:invoices", "read:reports"],
        )

        assert renewed.scopes == lease.scopes

    def test_unknown_lease_is_rejected(self) -> None:
        svc = make_service()
        with pytest.raises(LeaseError) as excinfo:
            svc.renew(
                "L-9999",
                requested_ttl=timedelta(minutes=5),
                now=NOW,
            )

        assert excinfo.value.code == "unknown_lease"


class TestResolve:
    def test_resolve_returns_the_minted_credential(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        credential = svc.resolve(lease.lease_id, now=NOW)

        assert credential.version == lease.credential_version
        assert credential.scopes == lease.scopes

    def test_second_resolve_is_served_from_cache(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        first = svc.resolve(lease.lease_id, now=NOW)
        second = svc.resolve(lease.lease_id, now=NOW + timedelta(seconds=5))

        assert first.secret == second.secret
        stats = svc.cache_stats()
        assert stats["hits"] >= 1

    def test_resolve_of_an_expired_lease_is_rejected(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=10),
            now=NOW,
        )

        with pytest.raises(LeaseError) as excinfo:
            svc.resolve(lease.lease_id, now=NOW + timedelta(hours=1))

        assert excinfo.value.code == "lease_expired"


class TestRevocation:
    def test_revoke_lease_blocks_resolution(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        count = svc.revoke_lease(lease.lease_id, now=NOW)
        assert count == 1
        assert svc.is_revoked(lease.lease_id)

        with pytest.raises(LeaseError) as excinfo:
            svc.resolve(lease.lease_id, now=NOW)

        assert excinfo.value.code == "lease_revoked"

    def test_revoke_unknown_lease_is_rejected(self) -> None:
        svc = make_service()
        with pytest.raises(LeaseError) as excinfo:
            svc.revoke_lease("L-9999", now=NOW)

        assert excinfo.value.code == "unknown_lease"


class TestCredentialRotation:
    def test_rotate_mints_a_new_version(self) -> None:
        svc = make_service()
        lease = svc.issue(
            subject="svc-a",
            role="reader",
            scopes=["read:invoices"],
            requested_ttl=timedelta(minutes=30),
            now=NOW,
        )

        version = svc.rotate_credential(lease.lease_id, now=NOW)

        assert version != lease.credential_version
        assert svc.get_lease(lease.lease_id).credential_version == version
