"""Existing baseline scenarios (normal paths only)."""

from elevgate import Elevgate


def test_each_stage_leaves_a_trail(service, make_request):
    request = make_request()
    service.approve(request, "bob", scope="read")
    grant = service.issue(request)
    decision = service.use(grant.grant_id, "read")

    assert decision.allowed
    assert [e.type for e in service.audit.events()] == [
        "request.created",
        "approval.recorded",
        "request.approved",
        "grant.issued",
        "grant.used",
    ]
    assert service.audit.by_grant(grant.grant_id)


def test_events_have_increasing_sequence_numbers(service, make_request):
    request = make_request()
    service.approve(request, "bob", scope="read")

    seqs = [e.seq for e in service.audit.events()]

    assert seqs == sorted(seqs)
    assert len(seqs) == len(set(seqs))


def test_new_service_starts_empty():
    svc = Elevgate()
    assert svc.audit.events() == []
