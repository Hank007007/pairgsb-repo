"""Stack, mark stack and memo used by the opcode machine.

The machine keeps a single value stack.  ``MARK`` pushes a sentinel onto
that stack; the helpers below let handlers slice everything above the most
recent sentinel without having to track indices by hand.
"""

from ..errors import OpcodeError


class Mark:
    """Sentinel pushed by the ``MARK`` opcode."""

    __slots__ = ()

    def __repr__(self):
        return "<mark>"


MARK = Mark()


class Stack:
    """Value stack with a marker sentinel."""

    def __init__(self):
        self._items = []

    def push(self, value):
        self._items.append(value)

    def pop(self):
        if not self._items:
            raise OpcodeError("stack underflow")
        return self._items.pop()

    def top(self):
        if not self._items:
            raise OpcodeError("stack underflow")
        return self._items[-1]

    def push_mark(self):
        self._items.append(MARK)

    def pop_mark(self):
        """Remove and return every value pushed after the last mark."""
        for index in range(len(self._items) - 1, -1, -1):
            if self._items[index] is MARK:
                values = self._items[index + 1:]
                del self._items[index:]
                return values
        raise OpcodeError("mark not found on stack")

    def drop_mark(self):
        values = self.pop_mark()
        del values

    def is_empty(self):
        return not self._items

    def __len__(self):
        return len(self._items)


class Memo:
    """Integer-keyed memo used by the ``*GET`` and ``*PUT`` opcodes."""

    def __init__(self):
        self._slots = {}

    def put(self, key, value):
        if not isinstance(key, int) or key < 0:
            raise OpcodeError("memo key must be a non-negative integer")
        self._slots[key] = value

    def get(self, key):
        try:
            return self._slots[key]
        except KeyError:
            raise OpcodeError("memo key %s is not populated" % (key,)) from None

    def next_index(self):
        if not self._slots:
            return 0
        return max(self._slots) + 1

    def __len__(self):
        return len(self._slots)


class Reader:
    """Cursor over the blob bytes."""

    def __init__(self, data):
        self.data = data
        self.pos = 0

    def _take(self, count):
        end = self.pos + count
        if end > len(self.data):
            raise OpcodeError("truncated input", self.pos)
        chunk = self.data[self.pos:end]
        self.pos = end
        return chunk

    def read(self, count):
        return self._take(count)

    def read_byte(self):
        return self._take(1)[0]

    def read_uint1(self):
        return self.read_byte()

    def read_uint2(self):
        return int.from_bytes(self._take(2), "little")

    def read_uint4(self):
        return int.from_bytes(self._take(4), "little")

    def read_uint8(self):
        return int.from_bytes(self._take(8), "little")

    def read_int4(self):
        return int.from_bytes(self._take(4), "little", signed=True)

    def read_float8(self):
        import struct

        return struct.unpack(">d", self._take(8))[0]

    def read_line(self):
        end = self.data.find(b"\n", self.pos)
        if end < 0:
            raise OpcodeError("unterminated line", self.pos)
        line = self.data[self.pos:end]
        self.pos = end + 1
        return line

    def eof(self):
        return self.pos >= len(self.data)
