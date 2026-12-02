"""Existing baseline scenarios (normal paths only)."""


def test_request_scope_round_trips_through_approval(service, make_request):
    request = make_request(scope="read+write")
    service.approve(request, "bob", scope="read+write")

    grant = service.issue(request)

    assert request.scope == {"read", "write"}
    assert request.approvals[0].scope == {"read", "write"}
    assert grant.scope >= request.approvals[0].scope


def test_services_are_isolated():
    from elevgate import Elevgate

    first = Elevgate()
    second = Elevgate()
    first.directory.add_role("temp", grants={"read"})
    assert "temp" in first.directory.roles
    assert "temp" not in second.directory.roles
