from sparqseal import iri


def test_encode_wraps_iri():
    assert iri.encode("http://example.org/asset/1") == "<http://example.org/asset/1>"


def test_build_iri_keeps_path_and_fragment():
    assert (
        iri.build_iri("https://data.example.org/ns#name")
        == "<https://data.example.org/ns#name>"
    )
