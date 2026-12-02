"""Existing baseline scenarios (normal paths only)."""


def test_person_in_group_holding_target_role_is_listed(service, make_request):
    service.directory.add_group("db-ops-oncall")
    service.directory.add_group_member("db-ops-oncall", "dave")
    service.directory.add_role_member("db-ops", "db-ops-oncall")
    request = make_request()

    names = service.eligible(request)

    assert "dave" in names


def test_direct_role_member_is_listed(service, make_request):
    request = make_request()

    names = service.eligible(request)

    assert "bob" in names
