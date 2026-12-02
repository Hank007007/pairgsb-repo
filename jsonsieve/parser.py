"""Token-stream JSON parser.

The standard library decoder collapses duplicate object keys into a dict, which
loses the occurrence information the intake contract depends on. This parser
keeps object members as an ordered list of pairs and leaves numeric literal
interpretation to :mod:`jsonsieve.normalize`.

The public entry point is :func:`parse_json`. Its return value is the root
object's member list: ``list[tuple[str, value]]``. Nested objects are returned
as :class:`ParsedObject`, arrays as plain ``list``, numbers as
:class:`JsonNumber`, and the remaining scalars as ``str`` / ``bool`` / ``None``.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, List, Tuple

from .errors import LimitExceeded, ParseError

# Structural limits from docs/normalize.md section 6.
MAX_DEPTH = 32
MAX_ARRAY_ELEMENTS = 100_000
MAX_PAYLOAD_BYTES = 8 * 1024 * 1024
MAX_STRING_BYTES = 1 * 1024 * 1024
MAX_OBJECT_KEYS = 10_000

_WS = " \t\n\r"
_HEX = "0123456789abcdefABCDEF"
_ESCAPES = {
    '"': '"',
    "\\": "\\",
    "/": "/",
    "b": "\b",
    "f": "\f",
    "n": "\n",
    "r": "\r",
    "t": "\t",
}


@dataclass(frozen=True)
class JsonNumber:
    """A numeric literal, kept as written so canonicalisation can decide."""

    text: str
    is_float: bool

    def __repr__(self) -> str:  # pragma: no cover - debugging aid
        return f"JsonNumber({self.text!r})"


@dataclass
class ParsedObject:
    """An object as its ordered member list."""

    pairs: List[Tuple[str, Any]]

    def keys(self) -> List[str]:
        return [key for key, _ in self.pairs]

    def get(self, key: str, default: Any = None) -> Any:
        for name, value in self.pairs:
            if name == key:
                return value
        return default


class _Parser:
    def __init__(self, text: str) -> None:
        self._text = text
        self._pos = 0
        self._length = len(text)
        self._depth = 0

    # -- cursor helpers -------------------------------------------------

    def at_end(self) -> bool:
        return self._pos >= self._length

    def peek(self) -> str:
        if self._pos >= self._length:
            return ""
        return self._text[self._pos]

    def skip_ws(self) -> None:
        while self._pos < self._length and self._text[self._pos] in _WS:
            self._pos += 1

    def _expect(self, char: str) -> None:
        if self.peek() != char:
            raise ParseError(
                f"expected {char!r} at offset {self._pos}",
                path=self._pointer_hint(),
            )
        self._pos += 1

    def _pointer_hint(self) -> str:
        return ""

    # -- entry points ---------------------------------------------------

    def parse_document(self) -> List[Tuple[str, Any]]:
        self.skip_ws()
        if self.peek() != "{":
            raise ParseError("document root must be a JSON object")
        root = self._parse_object()
        self.skip_ws()
        if not self.at_end():
            raise ParseError(f"trailing data at offset {self._pos}")
        return root.pairs

    def _parse_value(self) -> Any:
        self.skip_ws()
        char = self.peek()
        if char == "{":
            return self._parse_object()
        if char == "[":
            return self._parse_array()
        if char == '"':
            return self._parse_string()
        if char == "t":
            return self._parse_literal("true", True)
        if char == "f":
            return self._parse_literal("false", False)
        if char == "n":
            return self._parse_literal("null", None)
        if char == "-" or char.isdigit():
            return self._parse_number()
        raise ParseError(f"unexpected character at offset {self._pos}")

    # -- objects --------------------------------------------------------

    def _parse_object(self) -> ParsedObject:
        self._expect("{")
        self._depth += 1
        if self._depth > MAX_DEPTH:
            raise LimitExceeded("maximum nesting depth exceeded")
        pairs: List[Tuple[str, Any]] = []
        distinct = set()
        self.skip_ws()
        if self.peek() == "}":
            self._pos += 1
            self._depth -= 1
            return ParsedObject(pairs)

        while True:
            self.skip_ws()
            key = self._parse_string()
            self.skip_ws()
            self._expect(":")
            value = self._parse_value()
            pairs.append((key, value))
            distinct.add(key)
            if len(distinct) > MAX_OBJECT_KEYS:
                raise LimitExceeded("maximum keys per object exceeded")
            self.skip_ws()
            char = self.peek()
            if char == ",":
                self._pos += 1
                continue
            if char == "}":
                self._pos += 1
                break
            raise ParseError(f"expected ',' or '}}' at offset {self._pos}")

        self._depth -= 1
        return ParsedObject(pairs)

    # -- arrays ---------------------------------------------------------

    def _parse_array(self) -> List[Any]:
        self._expect("[")
        self._depth += 1
        if self._depth > MAX_DEPTH:
            raise LimitExceeded("maximum nesting depth exceeded")
        items: List[Any] = []
        self.skip_ws()
        if self.peek() == "]":
            self._pos += 1
            self._depth -= 1
            return items

        while True:
            items.append(self._parse_value())
            if len(items) > MAX_ARRAY_ELEMENTS:
                raise LimitExceeded("maximum array elements exceeded")
            self.skip_ws()
            char = self.peek()
            if char == ",":
                self._pos += 1
                continue
            if char == "]":
                self._pos += 1
                break
            raise ParseError(f"expected ',' or ']' at offset {self._pos}")

        self._depth -= 1
        return items

    # -- scalars --------------------------------------------------------

    def _parse_literal(self, word: str, value: Any) -> Any:
        end = self._pos + len(word)
        if self._text[self._pos:end] != word:
            raise ParseError(f"invalid literal at offset {self._pos}")
        self._pos = end
        self._require_delimiter()
        return value

    def _require_delimiter(self) -> None:
        if self._pos >= self._length:
            return
        if self._text[self._pos] in _WS or self._text[self._pos] in ",]}":
            return
        raise ParseError(f"unexpected character at offset {self._pos}")

    def _parse_number(self) -> JsonNumber:
        start = self._pos
        text = self._text
        if self.peek() == "-":
            self._pos += 1
        if self._pos >= self._length:
            raise ParseError("truncated number")
        digit = text[self._pos]
        if digit == "0":
            self._pos += 1
        elif digit.isdigit() and digit != "0":
            while self._pos < self._length and text[self._pos].isdigit():
                self._pos += 1
        else:
            raise ParseError(f"invalid number at offset {start}")

        is_float = False
        if self._pos < self._length and text[self._pos] == ".":
            is_float = True
            self._pos += 1
            if self._pos >= self._length or not text[self._pos].isdigit():
                raise ParseError(f"invalid fraction at offset {self._pos}")
            while self._pos < self._length and text[self._pos].isdigit():
                self._pos += 1
        if self._pos < self._length and text[self._pos] in "eE":
            is_float = True
            self._pos += 1
            if self._pos < self._length and text[self._pos] in "+-":
                self._pos += 1
            if self._pos >= self._length or not text[self._pos].isdigit():
                raise ParseError(f"invalid exponent at offset {self._pos}")
            while self._pos < self._length and text[self._pos].isdigit():
                self._pos += 1

        self._require_delimiter()
        return JsonNumber(text[start:self._pos], is_float)

    def _parse_string(self) -> str:
        self._expect('"')
        out: List[str] = []
        text = self._text
        while True:
            if self._pos >= self._length:
                raise ParseError("unterminated string")
            char = text[self._pos]
            if char == '"':
                self._pos += 1
                break
            if char == "\\":
                self._pos += 1
                out.append(self._parse_escape())
                continue
            if ord(char) < 0x20:
                raise ParseError("unescaped control character in string")
            out.append(char)
            self._pos += 1

        value = "".join(out)
        if len(value.encode("utf-8")) > MAX_STRING_BYTES:
            raise LimitExceeded("maximum string length exceeded")
        return value

    def _parse_escape(self) -> str:
        if self._pos >= self._length:
            raise ParseError("unterminated escape sequence")
        char = self._text[self._pos]
        self._pos += 1
        if char in _ESCAPES:
            return _ESCAPES[char]
        if char == "u":
            return self._parse_unicode_escape()
        raise ParseError(f"invalid escape at offset {self._pos - 1}")

    def _parse_unicode_escape(self) -> str:
        code = self._read_hex4()
        if 0xD800 <= code <= 0xDBFF:
            if self._text[self._pos:self._pos + 2] != "\\u":
                raise ParseError("lone high surrogate in string")
            self._pos += 2
            low = self._read_hex4()
            if not 0xDC00 <= low <= 0xDFFF:
                raise ParseError("invalid surrogate pair in string")
            code = 0x10000 + ((code - 0xD800) << 10) + (low - 0xDC00)
        elif 0xDC00 <= code <= 0xDFFF:
            raise ParseError("lone low surrogate in string")
        return chr(code)

    def _read_hex4(self) -> int:
        chunk = self._text[self._pos:self._pos + 4]
        if len(chunk) != 4 or any(c not in _HEX for c in chunk):
            raise ParseError(f"invalid \\u escape at offset {self._pos}")
        self._pos += 4
        return int(chunk, 16)


def parse_json(data: bytes) -> List[Tuple[str, Any]]:
    """Parse ``data`` and return the root object's members in document order."""

    if isinstance(data, (bytearray, memoryview)):
        data = bytes(data)
    if not isinstance(data, bytes):
        raise TypeError("parse_json expects bytes")
    if len(data) > MAX_PAYLOAD_BYTES:
        raise LimitExceeded("payload exceeds the maximum size")
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError as exc:
        raise ParseError("payload is not valid UTF-8") from exc
    return _Parser(text).parse_document()
