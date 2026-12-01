"""Schema model and parser used by the resolution layer.

The parser turns the JSON form of an Avro schema into a graph of
:class:`Schema` nodes.  Named types are interned in a per-parse namespace so
that recursive references resolve to the same node object.
"""

from __future__ import annotations

PRIMITIVE_KINDS = frozenset(
    {"null", "boolean", "int", "long", "float", "double", "bytes", "string"}
)

NAMED_KINDS = frozenset({"record", "enum", "fixed"})

DEFAULT_SCHEMA_DEPTH = 64

_MISSING = object()


class SchemaError(ValueError):
    """Raised when a schema document cannot be understood."""


class Field:
    """A field of a record schema."""

    __slots__ = ("name", "schema", "default", "aliases", "has_default", "order")

    def __init__(self, name, schema, default=_MISSING, aliases=(), order=0):
        self.name = name
        self.schema = schema
        self.default = default
        self.aliases = tuple(aliases)
        self.has_default = default is not _MISSING
        self.order = order

    def __repr__(self):
        return "Field(name=%r)" % (self.name,)


class Schema:
    """One node of a parsed schema graph."""

    __slots__ = (
        "kind",
        "name",
        "namespace",
        "fullname",
        "aliases",
        "fields",
        "symbols",
        "enum_default",
        "size",
        "items",
        "values",
        "branches",
        "logical_type",
        "precision",
        "scale",
    )

    def __init__(
        self,
        kind,
        *,
        name=None,
        namespace=None,
        fullname=None,
        aliases=(),
        fields=(),
        symbols=(),
        enum_default=None,
        size=None,
        items=None,
        values=None,
        branches=(),
        logical_type=None,
        precision=None,
        scale=None,
    ):
        self.kind = kind
        self.name = name
        self.namespace = namespace
        self.fullname = fullname
        self.aliases = tuple(aliases)
        self.fields = tuple(fields)
        self.symbols = tuple(symbols)
        self.enum_default = enum_default
        self.size = size
        self.items = items
        self.values = values
        self.branches = tuple(branches)
        self.logical_type = logical_type
        self.precision = precision
        self.scale = scale

    @property
    def is_named(self):
        return self.kind in NAMED_KINDS

    def __repr__(self):
        if self.fullname:
            return "Schema(%s %s)" % (self.kind, self.fullname)
        if self.kind == "union":
            return "Schema(union[%s])" % ", ".join(b.kind for b in self.branches)
        return "Schema(%s)" % (self.kind,)


def make_fullname(name, namespace):
    """Return ``(fullname, namespace)`` for a named type declaration.

    A name that already contains a dot is a fullname in its own right; the
    declared namespace is ignored.  Otherwise an enclosing namespace, when
    present, qualifies the name.
    """
    if "." in name:
        return name, name.rsplit(".", 1)[0]
    if namespace:
        return namespace + "." + name, namespace
    return name, None


def _qualify_alias(alias, namespace):
    if "." in alias:
        return alias
    if namespace:
        return namespace + "." + alias
    return alias


def _logical_attributes(raw, kind):
    logical = raw.get("logicalType")
    if logical is None:
        return {}
    if logical == "decimal":
        if kind not in ("bytes", "fixed"):
            raise SchemaError("decimal logical type requires bytes or fixed")
        precision = raw.get("precision")
        scale = raw.get("scale", 0)
        if not isinstance(precision, int) or isinstance(precision, bool) or precision <= 0:
            raise SchemaError("decimal precision must be a positive integer")
        if not isinstance(scale, int) or isinstance(scale, bool) or scale < 0:
            raise SchemaError("decimal scale must be a non-negative integer")
        if scale > precision:
            raise SchemaError("decimal scale must not exceed precision")
        return {"logical_type": "decimal", "precision": precision, "scale": scale}
    if logical == "date":
        if kind != "int":
            raise SchemaError("date logical type requires int")
        return {"logical_type": "date"}
    if logical == "time-millis":
        if kind != "int":
            raise SchemaError("time-millis logical type requires int")
        return {"logical_type": "time-millis"}
    if logical == "time-micros":
        if kind != "long":
            raise SchemaError("time-micros logical type requires long")
        return {"logical_type": "time-micros"}
    if logical == "timestamp-millis":
        if kind != "long":
            raise SchemaError("timestamp-millis logical type requires long")
        return {"logical_type": "timestamp-millis"}
    if logical == "timestamp-micros":
        if kind != "long":
            raise SchemaError("timestamp-micros logical type requires long")
        return {"logical_type": "timestamp-micros"}
    if logical == "uuid":
        if kind != "string":
            raise SchemaError("uuid logical type requires string")
        return {"logical_type": "uuid"}
    return {}


def _default_mismatch(field_name, reason):
    return SchemaError(
        "default of field %r is invalid: %s" % (field_name, reason)
    )


def _is_int(value):
    return isinstance(value, int) and not isinstance(value, bool)


def _validate_default(field_name, schema, value):
    """Check that a JSON default value conforms to ``schema``."""
    kind = schema.kind
    if kind == "null":
        if value is not None:
            raise _default_mismatch(field_name, "expected null")
        return
    if kind == "boolean":
        if not isinstance(value, bool):
            raise _default_mismatch(field_name, "expected a boolean")
        return
    if kind == "int":
        if not _is_int(value) or not (-(1 << 31) <= value <= (1 << 31) - 1):
            raise _default_mismatch(field_name, "expected a 32-bit integer")
        return
    if kind == "long":
        if not _is_int(value):
            raise _default_mismatch(field_name, "expected an integer")
        return
    if kind in ("float", "double"):
        if not (isinstance(value, (int, float)) and not isinstance(value, bool)):
            raise _default_mismatch(field_name, "expected a number")
        return
    if kind == "string":
        if not isinstance(value, str):
            raise _default_mismatch(field_name, "expected a string")
        return
    if kind == "bytes":
        if not isinstance(value, str) or any(ord(char) > 0xFF for char in value):
            raise _default_mismatch(field_name, "expected a Latin-1 byte string")
        return
    if kind == "fixed":
        if (
            not isinstance(value, str)
            or len(value) != schema.size
            or any(ord(char) > 0xFF for char in value)
        ):
            raise _default_mismatch(
                field_name,
                "expected a Latin-1 string of exactly %d characters" % schema.size,
            )
        return
    if kind == "enum":
        if not isinstance(value, str) or value not in schema.symbols:
            raise _default_mismatch(field_name, "expected one of the enum symbols")
        return
    if kind == "array":
        if not isinstance(value, list):
            raise _default_mismatch(field_name, "expected an array")
        for item in value:
            _validate_default(field_name, schema.items, item)
        return
    if kind == "map":
        if not isinstance(value, dict) or not all(
            isinstance(key, str) for key in value
        ):
            raise _default_mismatch(field_name, "expected an object with string keys")
        for item in value.values():
            _validate_default(field_name, schema.values, item)
        return
    if kind == "union":
        _validate_default(field_name, schema.branches[0], value)
        return
    if kind == "record":
        if not isinstance(value, dict):
            raise _default_mismatch(field_name, "expected an object")
        by_name = {field.name: field for field in schema.fields}
        for key in value:
            if key not in by_name:
                raise _default_mismatch(field_name, "unknown field %r" % (key,))
        for sub_field in schema.fields:
            if sub_field.name in value:
                _validate_default(
                    sub_field.name, sub_field.schema, value[sub_field.name]
                )
            elif sub_field.has_default:
                _validate_default(
                    sub_field.name, sub_field.schema, sub_field.default
                )
            else:
                raise _default_mismatch(
                    field_name,
                    "record default is missing field %r" % (sub_field.name,),
                )
        return
    raise _default_mismatch(field_name, "unsupported default kind %r" % (kind,))


class _Parser:
    def __init__(self, max_depth=DEFAULT_SCHEMA_DEPTH):
        self.names = {}
        self.max_depth = max_depth

    def parse(self, raw, namespace, depth):
        if depth > self.max_depth:
            raise SchemaError(
                "schema nesting exceeds the maximum depth of %d" % self.max_depth
            )
        if isinstance(raw, str):
            return self._type_reference(raw, namespace)
        if isinstance(raw, list):
            if not raw:
                raise SchemaError("union must contain at least one branch")
            branches = [self.parse(branch, namespace, depth + 1) for branch in raw]
            return Schema("union", branches=branches)
        if not isinstance(raw, dict):
            raise SchemaError("schema must be a string, list or object")
        kind = raw.get("type")
        if isinstance(kind, (dict, list)):
            return self.parse(kind, namespace, depth + 1)
        if not isinstance(kind, str):
            raise SchemaError("schema object is missing a type")
        if kind in PRIMITIVE_KINDS:
            attrs = _logical_attributes(raw, kind)
            return Schema(kind, **attrs)
        if kind == "array":
            if "items" not in raw:
                raise SchemaError("array schema is missing items")
            return Schema(
                "array", items=self.parse(raw["items"], namespace, depth + 1)
            )
        if kind == "map":
            if "values" not in raw:
                raise SchemaError("map schema is missing values")
            return Schema(
                "map", values=self.parse(raw["values"], namespace, depth + 1)
            )
        if kind == "record":
            return self._parse_record(raw, namespace, depth)
        if kind == "enum":
            return self._parse_enum(raw, namespace)
        if kind == "fixed":
            return self._parse_fixed(raw, namespace)
        return self._type_reference(kind, namespace)

    def _type_reference(self, token, namespace):
        if token in PRIMITIVE_KINDS:
            return Schema(token)
        if "." in token:
            node = self.names.get(token)
            if node is None:
                raise SchemaError("unknown schema name %r" % (token,))
            return node
        if namespace:
            node = self.names.get(namespace + "." + token)
            if node is not None:
                return node
        node = self.names.get(token)
        if node is None:
            raise SchemaError("unknown schema name %r" % (token,))
        return node

    def _declare(self, raw, namespace):
        name = raw.get("name")
        if not isinstance(name, str) or not name:
            raise SchemaError("named schema is missing a name")
        fullname, declared_ns = make_fullname(name, raw.get("namespace", namespace))
        if fullname in self.names:
            raise SchemaError("duplicate schema name %r" % (fullname,))
        aliases = raw.get("aliases", [])
        if isinstance(aliases, str):
            aliases = [aliases]
        if not isinstance(aliases, list) or not all(
            isinstance(alias, str) for alias in aliases
        ):
            raise SchemaError("aliases must be a list of strings")
        qualified_aliases = tuple(
            _qualify_alias(alias, declared_ns) for alias in aliases
        )
        return name, declared_ns, fullname, qualified_aliases

    def _parse_record(self, raw, namespace, depth):
        name, declared_ns, fullname, aliases = self._declare(raw, namespace)
        node = Schema(
            "record",
            name=name.rsplit(".", 1)[-1],
            namespace=declared_ns,
            fullname=fullname,
            aliases=aliases,
        )
        self.names[fullname] = node
        raw_fields = raw.get("fields")
        if not isinstance(raw_fields, list):
            raise SchemaError("record %r is missing fields" % (fullname,))
        fields = []
        seen = set()
        for index, raw_field in enumerate(raw_fields):
            if not isinstance(raw_field, dict):
                raise SchemaError("record field must be an object")
            field_name = raw_field.get("name")
            if not isinstance(field_name, str) or not field_name:
                raise SchemaError("record field is missing a name")
            if field_name in seen:
                raise SchemaError("duplicate field %r" % (field_name,))
            seen.add(field_name)
            if "type" not in raw_field:
                raise SchemaError("record field %r is missing a type" % (field_name,))
            field_schema = self.parse(raw_field["type"], declared_ns, depth + 1)
            if "default" in raw_field:
                _validate_default(field_name, field_schema, raw_field["default"])
            aliases_for_field = raw_field.get("aliases", [])
            if isinstance(aliases_for_field, str):
                aliases_for_field = [aliases_for_field]
            if not isinstance(aliases_for_field, list) or not all(
                isinstance(alias, str) for alias in aliases_for_field
            ):
                raise SchemaError("field aliases must be a list of strings")
            if "default" in raw_field:
                field = Field(
                    field_name,
                    field_schema,
                    default=raw_field["default"],
                    aliases=aliases_for_field,
                    order=index,
                )
            else:
                field = Field(
                    field_name,
                    field_schema,
                    aliases=aliases_for_field,
                    order=index,
                )
            fields.append(field)
        node.fields = tuple(fields)
        return node

    def _parse_enum(self, raw, namespace):
        name, declared_ns, fullname, aliases = self._declare(raw, namespace)
        symbols = raw.get("symbols")
        if not isinstance(symbols, list) or not symbols:
            raise SchemaError("enum %r is missing symbols" % (fullname,))
        if not all(isinstance(symbol, str) for symbol in symbols):
            raise SchemaError("enum symbols must be strings")
        if len(set(symbols)) != len(symbols):
            raise SchemaError("enum symbols must be unique")
        default = raw.get("default")
        if default is not None and default not in symbols:
            raise SchemaError("enum default %r is not a symbol" % (default,))
        node = Schema(
            "enum",
            name=name.rsplit(".", 1)[-1],
            namespace=declared_ns,
            fullname=fullname,
            aliases=aliases,
            symbols=symbols,
            enum_default=default,
        )
        self.names[fullname] = node
        return node

    def _parse_fixed(self, raw, namespace):
        name, declared_ns, fullname, aliases = self._declare(raw, namespace)
        size = raw.get("size")
        if not isinstance(size, int) or isinstance(size, bool) or size < 0:
            raise SchemaError("fixed %r needs a non-negative size" % (fullname,))
        attrs = _logical_attributes(raw, "fixed")
        node = Schema(
            "fixed",
            name=name.rsplit(".", 1)[-1],
            namespace=declared_ns,
            fullname=fullname,
            aliases=aliases,
            size=size,
            **attrs,
        )
        self.names[fullname] = node
        return node


def parse_schema(raw, max_depth=DEFAULT_SCHEMA_DEPTH):
    """Parse a JSON-form schema document into a :class:`Schema` graph."""
    return _Parser(max_depth=max_depth).parse(raw, None, 0)
