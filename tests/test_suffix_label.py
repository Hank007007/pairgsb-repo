from sigilpin.scoping import is_suffix_label


def test_exact_host_is_itself():
    assert is_suffix_label("example.com", "example.com") is True


def test_dotted_subdomain_matches():
    assert is_suffix_label("login.example.com", "example.com") is True


def test_partial_label_does_not_match():
    assert is_suffix_label("evil-example.com", "example.com") is False
