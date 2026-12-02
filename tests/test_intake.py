import io
import json

import pytest

from typethaw import (
    CodecNotFound,
    Intake,
    IntakeConfig,
    Record,
)
from typethaw.codecs import registered_tags
from tests.helpers import (
    field_compressed,
    field_record,
    field_varint,
    frame,
)


def test_decode_single_raw_frame():
    stream = io.BytesIO(frame(b"raw", b"hello"))
    intake = Intake()
    assert intake.decode(stream, intake.config.max_frame_bytes) == 1


def test_decode_json_frame():
    payload = json.dumps({"a": 1}).encode()
    stream = io.BytesIO(frame(b"json", payload))
    seen = []
    intake = Intake(sink=seen.append)
    intake.decode(stream, intake.config.max_frame_bytes)
    assert seen == [{"a": 1}]


def test_decode_trusted_record_frame():
    payload = field_varint(1, 1) + field_varint(2, 2)
    seen = []
    intake = Intake(sink=seen.append)
    intake.decode(io.BytesIO(frame(b"trusted", payload)),
                  intake.config.max_frame_bytes)
    assert len(seen) == 1
    assert isinstance(seen[0], Record)
    assert seen[0].get(1) == 1


def test_decode_several_frames_in_order():
    stream = io.BytesIO(frame(b"raw", b"a") + frame(b"raw", b"b"))
    seen = []
    intake = Intake(sink=seen.append)
    assert intake.decode(stream, intake.config.max_frame_bytes) == 2
    assert seen == [b"a", b"b"]


def test_decode_empty_stream():
    intake = Intake()
    assert intake.decode(io.BytesIO(b""), intake.config.max_frame_bytes) == 0


def test_unknown_tag_is_rejected():
    intake = Intake()
    with pytest.raises(CodecNotFound):
        intake.decode(io.BytesIO(frame(b"nope", b"x")),
                      intake.config.max_frame_bytes)


def test_process_nested_record_frame():
    payload = field_record(1, field_varint(2, 3))
    value = Intake().process(b"trusted", payload)
    assert value.get(1).get(2) == 3


def test_process_compressed_record_frame():
    payload = field_compressed(1, field_varint(2, 3))
    value = Intake().process(b"trusted", payload)
    assert value.get(1).get(2) == 3


def test_run_decodes_frames_within_limit():
    config = IntakeConfig(max_frame_bytes=1024)
    intake = Intake(config)
    stream = io.BytesIO(frame(b"raw", b"x" * 10) + frame(b"raw", b"y" * 10))
    assert intake.run(stream) == 2


def test_registered_tags_include_builtins():
    tags = registered_tags()
    assert b"trusted" in tags
    assert b"raw" in tags
    assert b"json" in tags


def test_resolve_unknown_tag_raises():
    from typethaw.codecs import resolve

    with pytest.raises(CodecNotFound):
        resolve(b"definitely-not-registered")
