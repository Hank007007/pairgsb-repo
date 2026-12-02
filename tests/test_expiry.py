"""Existing baseline scenarios (normal paths only)."""

from datetime import timedelta

from elevgate import clock


def test_fresh_grant_is_usable_within_window(service, make_request):
    request = make_request(duration_seconds=3600)
    service.approve(request, "bob", scope="read")
    grant = service.issue(request)

    moment = clock.parse_datetime(grant.start_at) + timedelta(minutes=5)
    decision = service.use(grant.grant_id, "read", now=moment)

    assert decision.allowed


def test_immediate_issuance_does_not_request_a_future_start(service, make_request):
    request = make_request()
    service.approve(request, "bob", scope="read")
    grant = service.issue(request)

    assert grant.start_at is not None
    assert grant.start_at <= clock.utc_iso()
