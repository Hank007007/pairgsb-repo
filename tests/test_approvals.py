"""Existing baseline scenarios (normal paths only)."""


def test_single_approval_approves_a_normal_target(service, make_request):
    request = make_request()
    service.approve(request, "bob", scope="read")

    assert request.state == "approved"
    assert [a.approver for a in request.approvals] == ["bob"]


def test_approval_events_are_recorded(service, make_request):
    request = make_request()
    service.approve(request, "bob", scope="read")

    recorded = service.audit.by_type("approval.recorded")
    assert [e.actor for e in recorded] == ["bob"]
    assert [e.type for e in service.audit.events()] == [
        "request.created",
        "approval.recorded",
        "request.approved",
    ]
