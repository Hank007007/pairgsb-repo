"""Opcode handlers and registration.

Every handler is a function of one argument, the machine.  Handlers read
their operands from ``machine.reader`` and manipulate ``machine.stack`` /
``machine.memo``.  Registration is explicit through :func:`opcode`; the
dispatch table in :mod:`pkg.opvm.dispatch` is built from :data:`REGISTRY`.

Policy helpers live next to the handlers that need them:

``require_target``
    Ask the allowlist about a dotted name and raise :class:`PolicyError`
    when it is not covered.

``_guard_callable``
    Ask the allowlist about a live callable before the machine invokes it.

Both helpers are independent of the stack so they can be exercised on
their own.
"""

import ast
import codecs

from ..errors import OpcodeError, PolicyError
from ..policy import is_allowed, policy_target, resolve_global
from ..policy.allowlist import normalize_module

REGISTRY = {}


def opcode(name):
    """Register ``handler`` under ``name``."""

    def register(handler):
        if name in REGISTRY:
            raise RuntimeError("opcode %s registered twice" % (name,))
        REGISTRY[name] = handler
        return handler

    return register


def require_target(machine, target):
    """Raise :class:`PolicyError` unless ``target`` is allowlisted."""
    if not is_allowed(target, machine.allowlist.entries):
        raise PolicyError("target is not on the allowlist")
    return target


def _guard_callable(entries, candidate):
    """Validate ``candidate`` against the allowlist before it is called.

    Returns the candidate unchanged when it is allowed so call sites can
    write ``_guard_callable(entries, obj)(*args)``.
    """
    if not callable(candidate):
        raise PolicyError("object is not callable")
    try:
        target = policy_target(candidate)
    except PolicyError:
        raise PolicyError("callable has no importable name") from None
    if not is_allowed(target, entries):
        raise PolicyError("callable is not on the allowlist")
    return candidate


# ---------------------------------------------------------------------------
# stream framing
# ---------------------------------------------------------------------------


@opcode("PROTO")
def _proto(machine):
    version = machine.reader.read_uint1()
    if version > 5:
        raise OpcodeError("unsupported protocol version", machine.offset)
    machine.protocol = version


@opcode("FRAME")
def _frame(machine):
    machine.reader.read_uint8()


@opcode("STOP")
def _stop(machine):
    if machine.stack.is_empty():
        raise OpcodeError("stream ended with an empty stack", machine.offset)
    machine.result = machine.stack.pop()
    machine.stopped = True


# Single-character opcodes are written in the stream as their ASCII byte.
# The dispatch table is keyed by the textual names above; the machine reads
# the byte and asks :func:`name_for_byte` which name it stands for.


# ---------------------------------------------------------------------------
# scalars
# ---------------------------------------------------------------------------


@opcode("NONE")
def _none(machine):
    machine.stack.push(None)


@opcode("POP")
def _pop(machine):
    machine.stack.pop()


@opcode("DUP")
def _dup(machine):
    machine.stack.push(machine.stack.top())


@opcode("MARK")
def _mark(machine):
    machine.stack.push_mark()


@opcode("POP_MARK")
def _pop_mark(machine):
    machine.stack.pop_mark()


@opcode("NEWTRUE")
def _newtrue(machine):
    machine.stack.push(True)


@opcode("NEWFALSE")
def _newfalse(machine):
    machine.stack.push(False)


@opcode("INT")
def _int(machine):
    line = machine.reader.read_line().strip()
    if line == b"00":
        machine.stack.push(False)
    elif line == b"01":
        machine.stack.push(True)
    else:
        try:
            machine.stack.push(int(line))
        except ValueError:
            raise OpcodeError("invalid integer literal", machine.offset) from None


@opcode("BININT")
def _binint(machine):
    machine.stack.push(machine.reader.read_int4())


@opcode("BININT1")
def _binint1(machine):
    machine.stack.push(machine.reader.read_uint1())


@opcode("BININT2")
def _binint2(machine):
    machine.stack.push(machine.reader.read_uint2())


@opcode("LONG")
def _long(machine):
    line = machine.reader.read_line().strip()
    if line.endswith(b"L"):
        line = line[:-1]
    try:
        machine.stack.push(int(line))
    except ValueError:
        raise OpcodeError("invalid long literal", machine.offset) from None


@opcode("LONG1")
def _long1(machine):
    length = machine.reader.read_uint1()
    raw = machine.reader.read(length)
    machine.stack.push(int.from_bytes(raw, "little", signed=True))


@opcode("LONG4")
def _long4(machine):
    length = machine.reader.read_int4()
    if length < 0:
        raise OpcodeError("negative long length", machine.offset)
    raw = machine.reader.read(length)
    machine.stack.push(int.from_bytes(raw, "little", signed=True))


@opcode("FLOAT")
def _float(machine):
    line = machine.reader.read_line().strip()
    try:
        machine.stack.push(float(line))
    except ValueError:
        raise OpcodeError("invalid float literal", machine.offset) from None


@opcode("BINFLOAT")
def _binfloat(machine):
    machine.stack.push(machine.reader.read_float8())


# ---------------------------------------------------------------------------
# text and bytes
# ---------------------------------------------------------------------------


@opcode("STRING")
def _string(machine):
    line = machine.reader.read_line()
    if len(line) >= 2 and line[:1] == line[-1:] and line[:1] in (b"'", b'"'):
        line = line[1:-1]
    try:
        decoded = codecs.escape_decode(line)[0]
    except ValueError:
        raise OpcodeError("invalid string literal", machine.offset) from None
    machine.stack.push(decoded.decode("latin-1"))


@opcode("BINSTRING")
def _binstring(machine):
    length = machine.reader.read_uint4()
    machine.stack.push(machine.reader.read(length).decode("latin-1"))


@opcode("SHORT_BINSTRING")
def _short_binstring(machine):
    length = machine.reader.read_uint1()
    machine.stack.push(machine.reader.read(length).decode("latin-1"))


@opcode("UNICODE")
def _unicode(machine):
    line = machine.reader.read_line()
    machine.stack.push(line.decode("raw-unicode-escape"))


@opcode("BINUNICODE")
def _binunicode(machine):
    length = machine.reader.read_uint4()
    machine.stack.push(machine.reader.read(length).decode("utf-8", "surrogatepass"))


@opcode("SHORT_BINUNICODE")
def _short_binunicode(machine):
    length = machine.reader.read_uint1()
    machine.stack.push(machine.reader.read(length).decode("utf-8", "surrogatepass"))


@opcode("BINUNICODE8")
def _binunicode8(machine):
    length = machine.reader.read_uint8()
    machine.stack.push(machine.reader.read(length).decode("utf-8", "surrogatepass"))


@opcode("BINBYTES")
def _binbytes(machine):
    length = machine.reader.read_uint4()
    machine.stack.push(machine.reader.read(length))


@opcode("SHORT_BINBYTES")
def _short_binbytes(machine):
    length = machine.reader.read_uint1()
    machine.stack.push(machine.reader.read(length))


@opcode("BINBYTES8")
def _binbytes8(machine):
    length = machine.reader.read_uint8()
    machine.stack.push(machine.reader.read(length))


@opcode("BYTEARRAY8")
def _bytearray8(machine):
    length = machine.reader.read_uint8()
    machine.stack.push(bytearray(machine.reader.read(length)))


# ---------------------------------------------------------------------------
# containers
# ---------------------------------------------------------------------------


@opcode("EMPTY_LIST")
def _empty_list(machine):
    machine.stack.push([])


@opcode("LIST")
def _list(machine):
    machine.stack.push(machine.stack.pop_mark())


@opcode("APPEND")
def _append(machine):
    value = machine.stack.pop()
    target = machine.stack.top()
    if not isinstance(target, list):
        raise OpcodeError("APPEND target is not a list", machine.offset)
    target.append(value)


@opcode("APPENDS")
def _appends(machine):
    values = machine.stack.pop_mark()
    target = machine.stack.top()
    if not isinstance(target, list):
        raise OpcodeError("APPENDS target is not a list", machine.offset)
    target.extend(values)


@opcode("EMPTY_TUPLE")
def _empty_tuple(machine):
    machine.stack.push(())


@opcode("TUPLE")
def _tuple(machine):
    machine.stack.push(tuple(machine.stack.pop_mark()))


@opcode("TUPLE1")
def _tuple1(machine):
    machine.stack.push((machine.stack.pop(),))


@opcode("TUPLE2")
def _tuple2(machine):
    second = machine.stack.pop()
    first = machine.stack.pop()
    machine.stack.push((first, second))


@opcode("TUPLE3")
def _tuple3(machine):
    third = machine.stack.pop()
    second = machine.stack.pop()
    first = machine.stack.pop()
    machine.stack.push((first, second, third))


@opcode("EMPTY_DICT")
def _empty_dict(machine):
    machine.stack.push({})


@opcode("DICT")
def _dict(machine):
    values = machine.stack.pop_mark()
    if len(values) % 2:
        raise OpcodeError("DICT received an odd number of items", machine.offset)
    result = {}
    for index in range(0, len(values), 2):
        result[values[index]] = values[index + 1]
    machine.stack.push(result)


@opcode("SETITEM")
def _setitem(machine):
    value = machine.stack.pop()
    key = machine.stack.pop()
    target = machine.stack.top()
    if not isinstance(target, dict):
        raise OpcodeError("SETITEM target is not a dict", machine.offset)
    target[key] = value


@opcode("SETITEMS")
def _setitems(machine):
    values = machine.stack.pop_mark()
    if len(values) % 2:
        raise OpcodeError("SETITEMS received an odd number of items", machine.offset)
    target = machine.stack.top()
    if not isinstance(target, dict):
        raise OpcodeError("SETITEMS target is not a dict", machine.offset)
    for index in range(0, len(values), 2):
        target[values[index]] = values[index + 1]


@opcode("EMPTY_SET")
def _empty_set(machine):
    machine.stack.push(set())


@opcode("ADDITEMS")
def _additems(machine):
    values = machine.stack.pop_mark()
    target = machine.stack.top()
    if not isinstance(target, set):
        raise OpcodeError("ADDITEMS target is not a set", machine.offset)
    target.update(values)


@opcode("FROZENSET")
def _frozenset(machine):
    machine.stack.push(frozenset(machine.stack.pop_mark()))


# ---------------------------------------------------------------------------
# memo
# ---------------------------------------------------------------------------


@opcode("PUT")
def _put(machine):
    line = machine.reader.read_line().strip()
    try:
        index = int(line)
    except ValueError:
        raise OpcodeError("invalid memo index", machine.offset) from None
    machine.memo.put(index, machine.stack.top())


@opcode("BINPUT")
def _binput(machine):
    machine.memo.put(machine.reader.read_uint1(), machine.stack.top())


@opcode("LONG_BINPUT")
def _long_binput(machine):
    machine.memo.put(machine.reader.read_uint4(), machine.stack.top())


@opcode("MEMOIZE")
def _memoize(machine):
    machine.memo.put(machine.memo.next_index(), machine.stack.top())


@opcode("GET")
def _get(machine):
    line = machine.reader.read_line().strip()
    try:
        index = int(line)
    except ValueError:
        raise OpcodeError("invalid memo index", machine.offset) from None
    machine.stack.push(machine.memo.get(index))


@opcode("BINGET")
def _binget(machine):
    machine.stack.push(machine.memo.get(machine.reader.read_uint1()))


@opcode("LONG_BINGET")
def _long_binget(machine):
    machine.stack.push(machine.memo.get(machine.reader.read_uint4()))


# ---------------------------------------------------------------------------
# object construction
# ---------------------------------------------------------------------------


@opcode("GLOBAL")
def _global(machine):
    module = machine.as_text(machine.reader.read_line(), "module name").strip()
    name = machine.as_text(machine.reader.read_line(), "global name").strip()
    target = "%s.%s" % (normalize_module(module), name)
    require_target(machine, target)
    machine.stack.push(resolve_global(module, name))


@opcode("STACK_GLOBAL")
def _stack_global(machine):
    """Reconstruct a global from module and member names on the stack.

    Protocol 4+ encodes the same reference with two stack strings instead
    of inline lines.  The assembled dotted name is checked against the
    allowlist at the moment the reference is used, so this path reaches
    the same decision as :data:`GLOBAL` (policy sections 5.3 and 8).
    """
    name = machine.as_text(machine.stack.pop(), "global name").strip()
    module = machine.as_text(machine.stack.pop(), "module name").strip()
    require_target(machine, policy_target((module, name)))
    machine.stack.push(resolve_global(module, name))


@opcode("REDUCE")
def _reduce(machine):
    args = machine.stack.pop()
    func = machine.stack.pop()
    if not isinstance(args, tuple):
        raise OpcodeError("REDUCE arguments are not a tuple", machine.offset)
    _guard_callable(machine.allowlist.entries, func)
    machine.stack.push(func(*args))


@opcode("NEWOBJ")
def _newobj(machine):
    args = machine.stack.pop()
    cls = machine.stack.pop()
    if not isinstance(args, tuple):
        raise OpcodeError("NEWOBJ arguments are not a tuple", machine.offset)
    if not isinstance(cls, type):
        raise OpcodeError("NEWOBJ target is not a class", machine.offset)
    _guard_callable(machine.allowlist.entries, cls)
    machine.stack.push(cls.__new__(cls, *args))


@opcode("NEWOBJ_EX")
def _newobj_ex(machine):
    kwargs = machine.stack.pop()
    args = machine.stack.pop()
    cls = machine.stack.pop()
    if not isinstance(args, tuple) or not isinstance(kwargs, dict):
        raise OpcodeError("NEWOBJ_EX arguments are malformed", machine.offset)
    if not isinstance(cls, type):
        raise OpcodeError("NEWOBJ_EX target is not a class", machine.offset)
    _guard_callable(machine.allowlist.entries, cls)
    machine.stack.push(cls.__new__(cls, *args, **kwargs))


@opcode("OBJ")
def _obj(machine):
    args = machine.stack.pop()
    cls = machine.stack.pop()
    if not isinstance(args, tuple):
        raise OpcodeError("OBJ arguments are not a tuple", machine.offset)
    _guard_callable(machine.allowlist.entries, cls)
    machine.stack.push(cls(*args))


@opcode("INST")
def _inst(machine):
    module = machine.as_text(machine.reader.read_line(), "module name").strip()
    name = machine.as_text(machine.reader.read_line(), "class name").strip()
    target = "%s.%s" % (normalize_module(module), name)
    if not is_allowed(target, machine.allowlist.entries):
        raise PolicyError("global reference is not on the allowlist")
    obj = resolve_global(module, name)
    args = machine.stack.pop_mark()
    machine.stack.push(obj(*args))


def apply_state(obj, state):
    """Apply a ``BUILD`` state to ``obj``."""
    setstate = getattr(obj, "__setstate__", None)
    if setstate is not None:
        setstate(state)
        return
    if isinstance(state, tuple) and len(state) == 2:
        dict_state, slots_state = state
        if dict_state:
            obj.__dict__.update(dict_state)
        if slots_state:
            for key, value in slots_state.items():
                setattr(obj, key, value)
        return
    obj.__dict__.update(state)


@opcode("BUILD")
def _build(machine):
    """Apply stream state to the object on top of the stack.

    The receiving object is a reconstructed value about to be used, so
    its policy target is checked here as well -- including when it was
    fetched back from the memo (policy section 5.3).
    """
    state = machine.stack.pop()
    target = machine.stack.top()
    target_class = target if isinstance(target, type) else type(target)
    require_target(machine, policy_target(target_class))
    apply_state(target, state)


# ---------------------------------------------------------------------------
# persistent references
# ---------------------------------------------------------------------------


@opcode("PERSID")
def _persid(machine):
    pid = machine.reader.read_line()
    machine.stack.push(machine.load_persistent(machine.as_text(pid, "persistent id")))


@opcode("BINPERSID")
def _binpersid(machine):
    pid = machine.stack.pop()
    machine.stack.push(machine.load_persistent(machine.as_text(pid, "persistent id")))


# ---------------------------------------------------------------------------
# byte table
# ---------------------------------------------------------------------------

# Single-character opcodes travel as one ASCII byte.  The handlers above are
# keyed by name; this table maps the byte seen in the stream onto that name.
_BYTE_NAMES = {
    0x49: "INT",
    0x4a: "BININT",
    0x4b: "BININT1",
    0x4d: "BININT2",
    0x4c: "LONG",
    0x8a: "LONG1",
    0x8b: "LONG4",
    0x53: "STRING",
    0x54: "BINSTRING",
    0x55: "SHORT_BINSTRING",
    0x42: "BINBYTES",
    0x43: "SHORT_BINBYTES",
    0x8e: "BINBYTES8",
    0x96: "BYTEARRAY8",
    0x4e: "NONE",
    0x88: "NEWTRUE",
    0x89: "NEWFALSE",
    0x56: "UNICODE",
    0x8c: "SHORT_BINUNICODE",
    0x58: "BINUNICODE",
    0x8d: "BINUNICODE8",
    0x46: "FLOAT",
    0x47: "BINFLOAT",
    0x5d: "EMPTY_LIST",
    0x61: "APPEND",
    0x65: "APPENDS",
    0x6c: "LIST",
    0x29: "EMPTY_TUPLE",
    0x74: "TUPLE",
    0x85: "TUPLE1",
    0x86: "TUPLE2",
    0x87: "TUPLE3",
    0x7d: "EMPTY_DICT",
    0x64: "DICT",
    0x73: "SETITEM",
    0x75: "SETITEMS",
    0x8f: "EMPTY_SET",
    0x90: "ADDITEMS",
    0x91: "FROZENSET",
    0x30: "POP",
    0x32: "DUP",
    0x28: "MARK",
    0x31: "POP_MARK",
    0x67: "GET",
    0x68: "BINGET",
    0x6a: "LONG_BINGET",
    0x70: "PUT",
    0x71: "BINPUT",
    0x72: "LONG_BINPUT",
    0x94: "MEMOIZE",
    0x63: "GLOBAL",
    0x93: "STACK_GLOBAL",
    0x52: "REDUCE",
    0x62: "BUILD",
    0x69: "INST",
    0x6f: "OBJ",
    0x81: "NEWOBJ",
    0x92: "NEWOBJ_EX",
    0x80: "PROTO",
    0x2e: "STOP",
    0x95: "FRAME",
    0x50: "PERSID",
    0x51: "BINPERSID",
}

# Bytes the machine recognises as names but leaves to the dispatcher to
# refuse (external buffers, extension registry).
_RESERVED_NAMES = {
    0x97: "NEXT_BUFFER",
    0x98: "READONLY_BUFFER",
    0x82: "EXT1",
    0x83: "EXT2",
    0x84: "EXT4",
}


def name_for_byte(byte):
    """Return the opcode name for ``byte`` or ``None``."""
    return _BYTE_NAMES.get(byte) or _RESERVED_NAMES.get(byte)
