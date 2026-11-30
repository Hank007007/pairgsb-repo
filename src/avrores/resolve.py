"""Writer/reader schema resolution.

A :class:`Resolver` compiles a writer schema and a reader schema into a plan
tree.  The plan tree is reused for every record produced under that schema
pair; :func:`decode_record` walks it while consuming the binary payload.
"""

from __future__ import annotations

import io

from .decode import DecodeError, _RawDecoder, read_long, read_string
from .decode import read_union_index as _read_union_index
from .schema import NAMED_KINDS

DEFAULT_MAX_DEPTH = 64

PRIMITIVE_KINDS = frozenset(
    {"null", "boolean", "int", "long", "float", "double", "bytes", "string"}
)

PROMOTIONS = frozenset(
    {
        ("int", "long"),
        ("int", "float"),
        ("int", "double"),
        ("long", "float"),
        ("long", "double"),
        ("float", "double"),
        ("string", "bytes"),
        ("bytes", "string"),
    }
)

_NAMED_KINDS = NAMED_KINDS


class ResolutionError(ValueError):
    """Raised when a writer schema cannot be resolved against a reader schema."""


def _alias_names(schema):
    return {alias.rsplit(".", 1)[-1] for alias in schema.aliases}


def _same_named(writer, reader):
    """Whether two named schemas denote the same type under resolution rules."""
    if writer.kind != reader.kind:
        return False
    if writer.name == reader.name:
        return True
    return writer.name in _alias_names(reader)


def _branches_compatible(writer, reader):
    """Whether ``writer`` may be read as ``reader`` inside a union."""
    if writer.kind == "union" or reader.kind == "union":
        return False
    if writer.kind in _NAMED_KINDS or reader.kind in _NAMED_KINDS:
        if not _same_named(writer, reader):
            return False
        if writer.kind == "fixed":
            return writer.size == reader.size
        return True
    if writer.kind == "array":
        return reader.kind == "array" and _branches_compatible(
            writer.items, reader.items
        )
    if writer.kind == "map":
        return reader.kind == "map" and _branches_compatible(
            writer.values, reader.values
        )
    if writer.kind == reader.kind:
        return True
    return (writer.kind, reader.kind) in PROMOTIONS


def match_branch(writer_branch, reader_branches):
    """Return the index of the reader union branch chosen for ``writer_branch``.

    ``None`` means no reader branch accepts the writer branch.
    """
    for index, candidate in enumerate(reader_branches):
        if writer_branch.kind == candidate.kind and writer_branch.name == candidate.name:
            return index
    return None


def _promote(value, writer_kind, reader_kind):
    if writer_kind == reader_kind:
        return value
    if writer_kind == "string" and reader_kind == "bytes":
        return value.encode("utf-8")
    if writer_kind == "bytes" and reader_kind == "string":
        return value.decode("utf-8")
    return value


class _Plan:
    """A node of the compiled resolution plan."""

    def decode(self, stream, decoder, depth):
        raise NotImplementedError


class _ValuePlan(_Plan):
    """A primitive or fixed value read with the writer schema."""

    def __init__(self, writer_schema, reader_schema):
        self.writer_schema = writer_schema
        self.reader_schema = reader_schema

    def decode(self, stream, decoder, depth):
        value = decoder.decode_value(self.writer_schema, stream, depth)
        return _promote(value, self.writer_schema.kind, self.reader_schema.kind)


class _RecordPlan(_Plan):
    def __init__(self, reader_schema):
        self.reader_schema = reader_schema
        self.steps = []

    def decode(self, stream, decoder, depth):
        decoder.check_depth(depth)
        record = {}
        for step in self.steps:
            step.apply(stream, decoder, depth + 1, record)
        return record


class _FieldStep:
    __slots__ = ("name", "plan")

    def __init__(self, name, plan):
        self.name = name
        self.plan = plan

    def apply(self, stream, decoder, depth, record):
        record[self.name] = self.plan.decode(stream, decoder, depth)


class _SkipStep:
    __slots__ = ("writer_schema",)

    def __init__(self, writer_schema):
        self.writer_schema = writer_schema

    def apply(self, stream, decoder, depth, record):
        decoder.decode_value(self.writer_schema, stream, depth)


class _DefaultStep:
    __slots__ = ("name", "value", "writer_schema")

    def __init__(self, name, value, writer_schema=None):
        self.name = name
        self.value = value
        self.writer_schema = writer_schema

    def apply(self, stream, decoder, depth, record):
        if self.writer_schema is not None:
            decoder.decode_value(self.writer_schema, stream, depth)
        record[self.name] = self.value


class _WriterUnionPlan(_Plan):
    def __init__(self, plans, writer_schema, reader_schema):
        self.plans = plans
        self.writer_schema = writer_schema
        self.reader_schema = reader_schema

    def decode(self, stream, decoder, depth):
        decoder.check_depth(depth)
        index = _read_union_index(stream, len(self.plans))
        plan = self.plans[index]
        if plan is None:
            raise ResolutionError(
                "no reader branch accepts writer union branch %d of %r"
                % (index, self.writer_schema)
            )
        return plan.decode(stream, decoder, depth + 1)


class _ArrayPlan(_Plan):
    def __init__(self, item_plan):
        self.item_plan = item_plan

    def decode(self, stream, decoder, depth):
        decoder.check_depth(depth)
        items = []
        while True:
            count = read_long(stream)
            if count == 0:
                return items
            if count < 0:
                count = -count
                read_long(stream)  # block byte size, unused
            for _ in range(count):
                items.append(self.item_plan.decode(stream, decoder, depth + 1))


class _MapPlan(_Plan):
    def __init__(self, value_plan):
        self.value_plan = value_plan

    def decode(self, stream, decoder, depth):
        decoder.check_depth(depth)
        values = {}
        while True:
            count = read_long(stream)
            if count == 0:
                return values
            if count < 0:
                count = -count
                read_long(stream)  # block byte size, unused
            for _ in range(count):
                key = read_string(stream)
                values[key] = self.value_plan.decode(stream, decoder, depth + 1)


class _EnumPlan(_Plan):
    def __init__(self, writer_schema, reader_schema, symbol_map):
        self.writer_schema = writer_schema
        self.reader_schema = reader_schema
        self.symbol_map = symbol_map

    def decode(self, stream, decoder, depth):
        decoder.check_depth(depth)
        index = read_long(stream)
        if index < 0 or index >= len(self.writer_schema.symbols):
            raise DecodeError(
                "enum index %r is out of range for %r"
                % (index, self.writer_schema.fullname)
            )
        writer_symbol = self.writer_schema.symbols[index]
        reader_symbol = self.symbol_map[writer_symbol]
        if reader_symbol is None:
            raise ResolutionError(
                "enum symbol %r of %r is not present in %r"
                % (writer_symbol, self.writer_schema.fullname, self.reader_schema.fullname)
            )
        return reader_symbol


def apply_default(field, writer_schema=None):
    """Build the step that supplies ``field`` from its declared default.

    ``None`` is returned when the reader field declares no default.  When
    ``writer_schema`` is given the step first consumes the writer value from
    the stream.
    """
    if not field.has_default:
        return None
    return _DefaultStep(field.name, field.default, writer_schema)


def _resolve(writer, reader, ctx):
    if writer.kind == "union":
        plans = []
        if reader.kind == "union":
            for branch in writer.branches:
                index = match_branch(branch, reader.branches)
                if index is None:
                    plans.append(None)
                else:
                    plans.append(_resolve(branch, reader.branches[index], ctx))
        else:
            for branch in writer.branches:
                if _branches_compatible(branch, reader):
                    try:
                        plans.append(_resolve(branch, reader, ctx))
                        continue
                    except ResolutionError:
                        pass
                plans.append(None)
        return _WriterUnionPlan(plans, writer, reader)

    if reader.kind == "union":
        index = match_branch(writer, reader.branches)
        if index is None:
            raise ResolutionError(
                "no reader union branch accepts writer schema %r" % (writer,)
            )
        return _resolve(writer, reader.branches[index], ctx)

    if writer.kind == "record" and reader.kind == "record":
        return _resolve_record(writer, reader, ctx)

    if writer.kind == "enum" and reader.kind == "enum":
        return _resolve_enum(writer, reader)

    if writer.kind == "fixed" and reader.kind == "fixed":
        if not _same_named(writer, reader):
            raise ResolutionError(
                "writer fixed %r does not match reader fixed %r"
                % (writer.fullname, reader.fullname)
            )
        if writer.size != reader.size:
            raise ResolutionError(
                "fixed %r has size %r on the writer side and %r on the reader side"
                % (writer.fullname, writer.size, reader.size)
            )
        return _ValuePlan(writer, reader)

    if writer.kind == "array" and reader.kind == "array":
        return _ArrayPlan(_resolve(writer.items, reader.items, ctx))

    if writer.kind == "map" and reader.kind == "map":
        return _MapPlan(_resolve(writer.values, reader.values, ctx))

    if writer.kind in PRIMITIVE_KINDS and reader.kind in PRIMITIVE_KINDS:
        if writer.kind == reader.kind or (writer.kind, reader.kind) in PROMOTIONS:
            return _ValuePlan(writer, reader)
        raise ResolutionError(
            "writer type %r cannot be read as reader type %r"
            % (writer.kind, reader.kind)
        )

    raise ResolutionError(
        "writer schema %r cannot be resolved to reader schema %r" % (writer, reader)
    )


def _resolve_record(writer, reader, ctx):
    if not _same_named(writer, reader):
        raise ResolutionError(
            "writer record %r cannot be resolved to reader record %r"
            % (writer.fullname, reader.fullname)
        )
    key = (id(writer), id(reader))
    plan = ctx.get(key)
    if plan is not None:
        return plan

    plan = _RecordPlan(reader)
    ctx[key] = plan

    by_name = {}
    for reader_field in reader.fields:
        by_name[reader_field.name] = reader_field
        for alias in reader_field.aliases:
            by_name.setdefault(alias, reader_field)

    matched = set()
    steps = []
    for writer_field in writer.fields:
        reader_field = by_name.get(writer_field.name)
        if reader_field is None:
            steps.append(_SkipStep(writer_field.schema))
            continue
        try:
            field_plan = _resolve(writer_field.schema, reader_field.schema, ctx)
        except ResolutionError:
            fallback = apply_default(reader_field, writer_field.schema)
            if fallback is None:
                raise
            steps.append(fallback)
            matched.add(reader_field.name)
            continue
        steps.append(_FieldStep(reader_field.name, field_plan))
        matched.add(reader_field.name)

    for reader_field in reader.fields:
        if reader_field.name in matched:
            continue
        step = apply_default(reader_field)
        if step is None:
            raise ResolutionError(
                "reader field %r has no writer value and no default"
                % (reader_field.name,)
            )
        steps.append(step)

    plan.steps = steps
    return plan


def _resolve_enum(writer, reader):
    if not _same_named(writer, reader):
        raise ResolutionError(
            "writer enum %r does not match reader enum %r"
            % (writer.fullname, reader.fullname)
        )
    symbol_map = {}
    for symbol in writer.symbols:
        if symbol in reader.symbols:
            symbol_map[symbol] = symbol
        else:
            symbol_map[symbol] = reader.enum_default
    if any(value is None for value in symbol_map.values()):
        missing = [s for s, v in symbol_map.items() if v is None]
        raise ResolutionError(
            "writer enum %r has symbols %r absent from reader enum %r with no default"
            % (writer.fullname, missing, reader.fullname)
        )
    return _EnumPlan(writer, reader, symbol_map)


class Resolver:
    """A compiled plan that decodes writer records into reader-shaped values."""

    def __init__(self, writer_schema, reader_schema, max_depth=DEFAULT_MAX_DEPTH):
        self.writer_schema = writer_schema
        self.reader_schema = reader_schema
        self.max_depth = max_depth
        self.plan = _resolve(writer_schema, reader_schema, {})

    def decode(self, data):
        return decode_record(self, data)


def decode_record(resolver, data):
    """Decode one record payload using ``resolver``'s compiled plan."""
    if isinstance(data, (bytes, bytearray)):
        stream = io.BytesIO(data)
    else:
        stream = data
    decoder = _RawDecoder()
    return resolver.plan.decode(stream, decoder, 0)
