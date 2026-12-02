import pytest

from typethaw import CodecNotFound
from typethaw.codecs import register, registered_tags, resolve

_registered_plugins = set()


class _Echo:
    def __init__(self, tag):
        self.tag = tag

    def decode(self, payload, budget):
        return payload


def _register_once(tag):
    if tag not in _registered_plugins:
        register(tag, _Echo(tag))
        _registered_plugins.add(tag)
    return tag


def test_builtin_codecs_resolve():
    assert resolve(b"trusted").tag == b"trusted"
    assert resolve(b"raw").tag == b"raw"
    assert resolve(b"json").tag == b"json"


def test_plugin_tag_round_trips():
    tag = _register_once(b"metrics.v1")
    assert resolve(tag).tag == b"metrics.v1"


def test_plugin_tag_is_distinct_from_builtin():
    tag = _register_once(b"plugin-only")
    assert isinstance(resolve(tag), _Echo)


def test_registered_tags_include_plugin_tag():
    tag = _register_once(b"plugin-listed")
    assert tag in registered_tags()


def test_unknown_tag_raises():
    with pytest.raises(CodecNotFound):
        resolve(b"never-registered-tag")
