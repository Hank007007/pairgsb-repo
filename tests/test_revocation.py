from __future__ import annotations

from gatecert.revoke import Krl


def test_added_entry_is_found_by_ca_and_serial():
    krl = Krl()
    krl.add("ca-staging", 42)

    assert krl.is_revoked_for("ca-staging", 42) is True


def test_unknown_entry_is_not_found():
    krl = Krl()
    krl.add("ca-staging", 42)

    assert krl.is_revoked_for("ca-staging", 43) is False
    assert krl.is_revoked_for("ca-prod", 42) is False


def test_entries_round_trip_through_json():
    krl = Krl()
    krl.add("ca-staging", 7)
    restored = Krl.from_json(krl.to_json())

    assert restored.is_revoked_for("ca-staging", 7) is True
