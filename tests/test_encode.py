"""Request framing, exercised with ordinary alphanumeric payloads."""

from caskwire.wire.encode import encode_command


def parse_command(payload, count):
    """Decode either framing into the argument list."""
    if payload.startswith(b"*"):
        _, rest = payload[1:].split(b"\r\n", 1)
        args = []
        for _ in range(count):
            header, rest = rest.split(b"\r\n", 1)
            length = int(header[1:])
            args.append(rest[:length])
            rest = rest[length + 2 :]
        return args
    line = payload[:-2] if payload.endswith(b"\r\n") else payload
    return line.split(b" ")


def test_command_ends_with_crlf():
    assert encode_command("GET", "alpha").endswith(b"\r\n")


def test_command_carries_all_arguments():
    payload = encode_command("MGET", "a", "b", "c")
    assert parse_command(payload, 4) == [b"MGET", b"a", b"b", b"c"]


def test_set_with_value():
    payload = encode_command("SET", "alpha", "bravo")
    assert parse_command(payload, 3) == [b"SET", b"alpha", b"bravo"]


def test_integer_arguments_are_stringified():
    payload = encode_command("SCAN", 0, "MATCH", "alpha", "COUNT", 128)
    assert parse_command(payload, 6) == [
        b"SCAN",
        b"0",
        b"MATCH",
        b"alpha",
        b"COUNT",
        b"128",
    ]


def test_payload_bytes_are_ascii_for_plain_values():
    payload = encode_command("SET", "alpha", "bravo")
    assert payload.isascii()
