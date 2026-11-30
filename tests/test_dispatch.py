"""Tests for the dispatch table and the machine loop."""

import pickle
import types

import pytest

from pkg.errors import OpcodeError, PolicyError
from pkg.intake.loader import load_blob, load_settings
from pkg.opvm.dispatch import TABLE, Machine
from pkg.opvm.opcodes import name_for_byte
from pkg.opvm.stack import Memo, Reader, Stack


def test_every_table_entry_is_callable():
    assert TABLE
    for name, handler in TABLE.items():
        assert callable(handler), name


def test_byte_table_maps_known_opcodes():
    assert name_for_byte(ord(".")) == "STOP"
    assert name_for_byte(0x80) == "PROTO"
    assert name_for_byte(0x93) == "STACK_GLOBAL"


def test_byte_table_reports_unknown_bytes():
    assert name_for_byte(0xFF) is None


def test_external_buffer_opcodes_have_no_handler():
    assert name_for_byte(0x97) == "NEXT_BUFFER"
    assert "NEXT_BUFFER" not in TABLE


def test_machine_reports_missing_stop(settings):
    machine = Machine(settings.allowlist)
    with pytest.raises(OpcodeError):
        machine.execute(b"\x80\x04N")


def test_machine_reports_unknown_opcode(settings):
    machine = Machine(settings.allowlist)
    with pytest.raises(OpcodeError):
        machine.execute(b"\x80\x04\xff.")


def test_stack_underflow_is_reported(settings):
    machine = Machine(settings.allowlist)
    with pytest.raises(OpcodeError):
        machine.execute(b"\x80\x04\x61.")


def test_stack_mark_helpers():
    stack = Stack()
    stack.push(1)
    stack.push_mark()
    stack.push(2)
    stack.push(3)
    assert stack.pop_mark() == [2, 3]
    assert stack.pop() == 1
    assert stack.is_empty()


def test_stack_pop_mark_without_mark():
    stack = Stack()
    stack.push(1)
    with pytest.raises(OpcodeError):
        stack.pop_mark()


def test_memo_rejects_missing_key():
    memo = Memo()
    with pytest.raises(OpcodeError):
        memo.get(3)


def test_memo_rejects_negative_key():
    memo = Memo()
    with pytest.raises(OpcodeError):
        memo.put(-1, "x")


def test_memo_next_index_is_contiguous():
    memo = Memo()
    assert memo.next_index() == 0
    memo.put(0, "a")
    memo.put(4, "b")
    assert memo.next_index() == 5


def test_reader_reports_truncation():
    reader = Reader(b"\x01")
    with pytest.raises(OpcodeError):
        reader.read_uint4()


def test_protocol_is_recorded(settings):
    machine = Machine(settings.allowlist)
    assert machine.execute(pickle.dumps(7, protocol=5)) == 7
    assert machine.protocol == 5
