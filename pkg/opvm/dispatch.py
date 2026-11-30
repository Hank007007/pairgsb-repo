"""Dispatch table and the machine that walks an opcode stream.

The table is seeded from :data:`pkg.opvm.opcodes.REGISTRY`, which is filled
in as a side effect of importing the handler module.  A few entries are bound
here instead, because they need the reader or the stack in a shape the
registry handlers do not assume.
"""

from ..errors import OpcodeError, PolicyError
from ..policy import resolve_global
from .opcodes import REGISTRY, name_for_byte
from .stack import Memo, Reader, Stack


class Machine:
    """Execute an opcode stream against a policy."""

    def __init__(self, allowlist, persistent_load=None):
        self.allowlist = allowlist
        self.stack = Stack()
        self.memo = Memo()
        self.reader = None
        self.protocol = 0
        self.result = None
        self.stopped = False
        self._persistent_load = persistent_load

    # -- helpers used by handlers ------------------------------------------

    def as_text(self, value, what):
        """Coerce a stack value to text, or reject it."""
        if isinstance(value, str):
            return value
        if isinstance(value, bytes):
            try:
                return value.decode("utf-8")
            except UnicodeDecodeError:
                raise PolicyError("%s is not valid text" % (what,)) from None
        raise PolicyError("%s is not text" % (what,))

    def load_persistent(self, pid):
        if self._persistent_load is None:
            return pid
        return self._persistent_load(pid)

    @property
    def offset(self):
        """Offset of the byte currently being dispatched."""
        return self.reader.pos if self.reader is not None else 0

    # -- main loop ----------------------------------------------------------

    def execute(self, data):
        self.reader = Reader(data)
        try:
            while not self.stopped:
                if self.reader.eof():
                    raise OpcodeError("stream ended without STOP", self.reader.pos)
                offset = self.reader.pos
                name = name_for_byte(self.reader.read_byte())
                if name is None:
                    raise OpcodeError("unrecognised opcode", offset)
                handler = TABLE.get(name)
                if handler is None:
                    raise OpcodeError("unsupported opcode", offset)
                handler(self)
        except (OpcodeError, PolicyError):
            raise
        except Exception:
            raise OpcodeError("object could not be reconstructed", self.reader.pos) from None
        return self.result


def _op_stack_global(machine):
    """Reconstruct a global from a module name and a member name that are
    already on the stack."""
    name = machine.as_text(machine.stack.pop(), "global name")
    module = machine.as_text(machine.stack.pop(), "module name")
    machine.stack.push(resolve_global(module, name))


def _op_reduce_legacy(machine):
    args = machine.stack.pop()
    func = machine.stack.pop()
    if not isinstance(args, tuple):
        raise OpcodeError("REDUCE arguments are not a tuple", machine.reader.pos)
    machine.stack.push(func(*args))


def _op_newobj_legacy(machine):
    args = machine.stack.pop()
    cls = machine.stack.pop()
    if not isinstance(args, tuple):
        raise OpcodeError("NEWOBJ arguments are not a tuple", machine.reader.pos)
    machine.stack.push(cls.__new__(cls, *args))


TABLE = dict(REGISTRY)
TABLE.update(
    {
        "STACK_GLOBAL": _op_stack_global,
        "REDUCE": _op_reduce_legacy,
        "NEWOBJ": _op_newobj_legacy,
    }
)
