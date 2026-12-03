"""Reply parsing against a scripted stream, using well-formed replies."""

from caskwire.wire.reader import ProtocolError, ReplyReader, ServerError


class ScriptedSocket:
    def __init__(self, chunks):
        self._chunks = list(chunks)

    def recv(self, _size):
        if not self._chunks:
            return b""
        return self._chunks.pop(0)


def reader_for(payload):
    return ReplyReader(ScriptedSocket([payload]))


def test_simple_string():
    assert reader_for(b"+OK\r\n").read_reply() == "OK"


def test_integer():
    assert reader_for(b":42\r\n").read_reply() == 42


def test_bulk():
    assert reader_for(b"$5\r\nhello\r\n").read_reply() == b"hello"


def test_null_bulk():
    assert reader_for(b"$-1\r\n").read_reply() is None


def test_array_of_bulk():
    reply = reader_for(b"*2\r\n$1\r\na\r\n$1\r\nb\r\n").read_reply()
    assert reply == [b"a", b"b"]


def test_null_array():
    assert reader_for(b"*-1\r\n").read_reply() is None


def test_error_reply_is_surfaced():
    reply = reader_for(b"-ERR something happened\r\n").read_reply()
    assert isinstance(reply, ServerError)
    assert reply.code == "ERR"


def test_two_replies_from_one_stream():
    reader = reader_for(b"+OK\r\n:7\r\n")
    assert reader.read_reply() == "OK"
    assert reader.read_reply() == 7


def test_reply_split_across_chunks():
    reader = ReplyReader(ScriptedSocket([b"$5\r\nhe", b"llo\r\n"]))
    assert reader.read_reply() == b"hello"


def test_malformed_length_is_protocol_error():
    reader = reader_for(b"$abc\r\n")
    try:
        reader.read_reply()
    except ProtocolError:
        return
    raise AssertionError("expected ProtocolError")
