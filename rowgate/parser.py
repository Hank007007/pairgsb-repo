"""A small SQL parser used by rowgate.

It understands the subset of SQL the proxy needs to reason about:

    SELECT / INSERT / UPDATE / DELETE,
    JOIN, sub-queries, UNION, CTEs, and the usual expression forms.

The parser produces a light-weight AST made of the dataclasses below.
Node field names are part of the module's public surface.
"""

from __future__ import annotations

import re
from dataclasses import dataclass, field
from typing import Any, Optional


class ParseError(Exception):
    """Raised when the input cannot be parsed."""


# ---------------------------------------------------------------------------
# AST nodes
# ---------------------------------------------------------------------------


@dataclass
class Literal:
    value: Any
    kind: str  # "number", "string", "null", "bool"


@dataclass
class Column:
    name: str
    table: Optional[str] = None


@dataclass
class Star:
    table: Optional[str] = None


@dataclass
class Placeholder:
    """A bound parameter.  Rendered as ``?`` and collected into the params."""

    value: Any = None


@dataclass
class RawPredicate:
    """A fragment that is emitted verbatim."""

    text: str


@dataclass
class BinaryOp:
    op: str
    left: Any
    right: Any


@dataclass
class UnaryOp:
    op: str
    operand: Any


@dataclass
class FunctionCall:
    name: str
    args: list
    distinct: bool = False


@dataclass
class SubqueryExpr:
    query: Any


@dataclass
class ExistsExpr:
    query: Any
    negated: bool = False


@dataclass
class InExpr:
    expr: Any
    values: list = field(default_factory=list)
    query: Any = None
    negated: bool = False


@dataclass
class BetweenExpr:
    expr: Any
    low: Any
    high: Any
    negated: bool = False


@dataclass
class IsNullExpr:
    expr: Any
    negated: bool = False


@dataclass
class LikeExpr:
    expr: Any
    pattern: Any
    negated: bool = False


@dataclass
class TupleExpr:
    items: list = field(default_factory=list)


@dataclass
class CaseExpr:
    operand: Any = None
    whens: list = field(default_factory=list)
    else_: Any = None


@dataclass
class SelectItem:
    expr: Any
    alias: Optional[str] = None


@dataclass
class TableRef:
    name: str
    alias: Optional[str] = None


@dataclass
class SubqueryRef:
    query: Any
    alias: Optional[str] = None


@dataclass
class Join:
    kind: str
    source: Any
    on: Any = None
    using: Optional[list] = None


@dataclass
class Select:
    columns: list = field(default_factory=list)
    from_: Any = None
    joins: list = field(default_factory=list)
    where: Any = None
    group_by: list = field(default_factory=list)
    having: Any = None
    order_by: list = field(default_factory=list)
    limit: Any = None
    offset: Any = None
    distinct: bool = False


@dataclass
class SetOp:
    op: str
    left: Any
    right: Any


@dataclass
class CTE:
    name: str
    columns: Optional[list]
    query: Any


@dataclass
class With:
    ctes: list
    body: Any


@dataclass
class Insert:
    table: TableRef
    columns: Optional[list]
    values: list
    select: Any = None


@dataclass
class Update:
    table: TableRef
    sets: list
    where: Any = None


@dataclass
class Delete:
    table: TableRef
    where: Any = None


# ---------------------------------------------------------------------------
# Tokenizer
# ---------------------------------------------------------------------------

_TOKEN_RE = re.compile(
    r"""
      (?P<ws>\s+)
    | (?P<comment>--[^\n]*|/\*.*?\*/)
    | (?P<number>\d+(?:\.\d+)?)
    | (?P<string>'(?:[^']|'')*')
    | (?P<qident>"(?:[^"]|"")*"|`(?:[^`]|``)*`|\[[^\]]*\])
    | (?P<ident>[A-Za-z_][A-Za-z0-9_$]*)
    | (?P<op><=|>=|<>|!=|==|\|\||[-+*/%<>=])
    | (?P<punct>[(),.;])
    """,
    re.VERBOSE | re.DOTALL,
)


@dataclass
class Token:
    kind: str
    value: str
    pos: int
    quoted: bool = False


def tokenize(sql: str) -> list:
    tokens: list = []
    pos = 0
    length = len(sql)
    while pos < length:
        match = _TOKEN_RE.match(sql, pos)
        if match is None:
            raise ParseError("unexpected character %r at %d" % (sql[pos], pos))
        kind = match.lastgroup
        text = match.group()
        if kind in ("ws", "comment"):
            pos = match.end()
            continue
        if kind == "string":
            tokens.append(Token("string", text[1:-1].replace("''", "'"), pos))
        elif kind == "qident":
            inner = text[1:-1]
            if text[0] == "[":
                value = inner
            else:
                value = inner.replace(text[0] * 2, text[0])
            tokens.append(Token("ident", value, pos, quoted=True))
        else:
            tokens.append(Token(kind, text, pos))
        pos = match.end()
    tokens.append(Token("eof", "", length))
    return tokens


# ---------------------------------------------------------------------------
# Parser
# ---------------------------------------------------------------------------

_ALIAS_STOP = {
    "FROM", "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT", "OFFSET",
    "JOIN", "INNER", "LEFT", "RIGHT", "CROSS", "FULL", "OUTER", "ON",
    "USING", "UNION", "EXCEPT", "INTERSECT", "AS", "SET", "VALUES",
    "AND", "OR", "NOT", "IN", "IS", "LIKE", "BETWEEN", "THEN", "ELSE",
    "END", "WHEN", "ASC", "DESC", "SELECT", "WITH", "INSERT", "UPDATE",
    "DELETE", "INTO",
}


class _Parser:
    def __init__(self, tokens: list):
        self.tokens = tokens
        self.pos = 0

    # -- token helpers ----------------------------------------------------
    def _peek(self, offset: int = 0) -> Token:
        index = self.pos + offset
        if index >= len(self.tokens):
            return self.tokens[-1]
        return self.tokens[index]

    def _next(self) -> Token:
        token = self.tokens[self.pos]
        if token.kind != "eof":
            self.pos += 1
        return token

    def _at_kw(self, word: str) -> bool:
        token = self._peek()
        return (
            token.kind == "ident"
            and not token.quoted
            and token.value.upper() == word
        )

    def _eat_kw(self, word: str) -> bool:
        if self._at_kw(word):
            self._next()
            return True
        return False

    def _expect_kw(self, word: str) -> None:
        if not self._eat_kw(word):
            raise ParseError("expected %s near %r" % (word, self._peek().value))

    def _at_punct(self, value: str) -> bool:
        token = self._peek()
        return token.kind == "punct" and token.value == value

    def _eat_punct(self, value: str) -> bool:
        if self._at_punct(value):
            self._next()
            return True
        return False

    def _expect_punct(self, value: str) -> None:
        if not self._eat_punct(value):
            raise ParseError("expected %r near %r" % (value, self._peek().value))

    def _at_op(self, value: str) -> bool:
        token = self._peek()
        return token.kind == "op" and token.value == value

    def _expect_op(self, value: str) -> None:
        token = self._peek()
        if token.kind != "op" or token.value != value:
            raise ParseError("expected %r near %r" % (value, token.value))
        self._next()

    def _ident(self) -> str:
        token = self._peek()
        if token.kind != "ident":
            raise ParseError("expected identifier near %r" % (token.value,))
        self._next()
        return token.value

    def _can_alias(self) -> bool:
        token = self._peek()
        if token.kind != "ident":
            return False
        if token.quoted:
            return True
        return token.value.upper() not in _ALIAS_STOP

    def _object_name(self) -> str:
        parts = [self._ident()]
        while self._at_punct("."):
            self._next()
            parts.append(self._ident())
        return ".".join(parts)

    # -- statements -------------------------------------------------------
    def parse_statement(self):
        if self._at_kw("WITH"):
            return self._parse_with()
        if self._at_kw("SELECT"):
            return self._parse_query()
        if self._at_kw("INSERT"):
            return self._parse_insert()
        if self._at_kw("UPDATE"):
            return self._parse_update()
        if self._at_kw("DELETE"):
            return self._parse_delete()
        if self._at_punct("("):
            self._next()
            query = self._parse_query_or_with()
            self._expect_punct(")")
            return query
        raise ParseError("unrecognised statement near %r" % (self._peek().value,))

    def _parse_query_or_with(self):
        if self._at_kw("WITH"):
            return self._parse_with()
        return self._parse_query()

    def _parse_with(self):
        self._expect_kw("WITH")
        self._eat_kw("RECURSIVE")
        ctes = []
        while True:
            name = self._ident()
            columns = None
            if self._eat_punct("("):
                columns = [self._ident()]
                while self._eat_punct(","):
                    columns.append(self._ident())
                self._expect_punct(")")
            self._expect_kw("AS")
            self._expect_punct("(")
            query = self._parse_query()
            self._expect_punct(")")
            ctes.append(CTE(name, columns, query))
            if not self._eat_punct(","):
                break
        body = self.parse_statement()
        return With(ctes, body)

    def _parse_query(self):
        left = self._parse_query_term()
        while self._at_kw("UNION") or self._at_kw("EXCEPT") or self._at_kw("INTERSECT"):
            op = self._next().value.upper()
            if op == "UNION" and self._eat_kw("ALL"):
                op = "UNION ALL"
            elif op == "UNION":
                self._eat_kw("DISTINCT")
            right = self._parse_query_term()
            left = SetOp(op, left, right)
        return left

    def _parse_query_term(self):
        if self._at_punct("("):
            self._next()
            query = self._parse_query_or_with()
            self._expect_punct(")")
            return query
        return self._parse_select()

    def _parse_select(self):
        self._expect_kw("SELECT")
        distinct = False
        if self._eat_kw("DISTINCT"):
            distinct = True
        else:
            self._eat_kw("ALL")

        columns = self._parse_select_list()
        from_ = None
        joins = []
        if self._eat_kw("FROM"):
            from_ = self._parse_source()
            joins = self._parse_joins()
            while self._eat_punct(","):
                joins.append(Join("CROSS", self._parse_source()))

        where = None
        if self._eat_kw("WHERE"):
            where = self._parse_expr()

        group_by = []
        if self._eat_kw("GROUP"):
            self._expect_kw("BY")
            group_by = self._parse_expr_list()

        having = None
        if self._eat_kw("HAVING"):
            having = self._parse_expr()

        order_by = []
        if self._eat_kw("ORDER"):
            self._expect_kw("BY")
            order_by = self._parse_order_list()

        limit = None
        offset = None
        if self._eat_kw("LIMIT"):
            limit = self._parse_expr()
            if self._eat_kw("OFFSET"):
                offset = self._parse_expr()

        return Select(
            columns=columns,
            from_=from_,
            joins=joins,
            where=where,
            group_by=group_by,
            having=having,
            order_by=order_by,
            limit=limit,
            offset=offset,
            distinct=distinct,
        )

    def _parse_select_list(self):
        items = []
        while True:
            expr = self._parse_expr()
            alias = None
            if self._eat_kw("AS"):
                alias = self._ident()
            elif self._can_alias():
                alias = self._ident()
            items.append(SelectItem(expr, alias))
            if not self._eat_punct(","):
                break
        return items

    def _parse_order_list(self):
        items = []
        while True:
            expr = self._parse_expr()
            if self._eat_kw("ASC"):
                expr = (expr, "ASC")
            elif self._eat_kw("DESC"):
                expr = (expr, "DESC")
            else:
                expr = (expr, None)
            items.append(expr)
            if not self._eat_punct(","):
                break
        return items

    def _parse_expr_list(self):
        items = [self._parse_expr()]
        while self._eat_punct(","):
            items.append(self._parse_expr())
        return items

    def _parse_source(self):
        if self._at_punct("("):
            self._next()
            query = self._parse_query()
            self._expect_punct(")")
            alias = None
            if self._eat_kw("AS"):
                alias = self._ident()
            elif self._can_alias():
                alias = self._ident()
            return SubqueryRef(query, alias)
        name = self._object_name()
        alias = None
        if self._eat_kw("AS"):
            alias = self._ident()
        elif self._can_alias():
            alias = self._ident()
        return TableRef(name, alias)

    def _parse_joins(self):
        joins = []
        while True:
            kind = None
            if self._at_kw("JOIN"):
                kind = ""
            elif self._at_kw("INNER"):
                self._next()
                kind = "INNER"
            elif self._at_kw("LEFT"):
                self._next()
                self._eat_kw("OUTER")
                kind = "LEFT"
            elif self._at_kw("RIGHT"):
                self._next()
                self._eat_kw("OUTER")
                kind = "RIGHT"
            elif self._at_kw("FULL"):
                self._next()
                self._eat_kw("OUTER")
                kind = "FULL"
            elif self._at_kw("CROSS"):
                self._next()
                kind = "CROSS"
            else:
                break
            self._expect_kw("JOIN")
            source = self._parse_source()
            on = None
            using = None
            if self._eat_kw("ON"):
                on = self._parse_expr()
            elif self._eat_kw("USING"):
                self._expect_punct("(")
                using = [self._ident()]
                while self._eat_punct(","):
                    using.append(self._ident())
                self._expect_punct(")")
            joins.append(Join(kind, source, on, using))
        return joins

    def _parse_insert(self):
        self._expect_kw("INSERT")
        self._expect_kw("INTO")
        table = TableRef(self._object_name())
        columns = None
        if self._eat_punct("("):
            columns = [self._ident()]
            while self._eat_punct(","):
                columns.append(self._ident())
            self._expect_punct(")")
        if self._eat_kw("VALUES"):
            rows = []
            while True:
                self._expect_punct("(")
                row = [self._parse_expr()]
                while self._eat_punct(","):
                    row.append(self._parse_expr())
                self._expect_punct(")")
                rows.append(row)
                if not self._eat_punct(","):
                    break
            return Insert(table, columns, rows, None)
        if self._at_kw("SELECT") or self._at_kw("WITH"):
            return Insert(table, columns, [], self._parse_query())
        raise ParseError("expected VALUES or SELECT near %r" % (self._peek().value,))

    def _parse_update(self):
        self._expect_kw("UPDATE")
        table = self._parse_source()
        self._expect_kw("SET")
        sets = []
        while True:
            column = self._object_name()
            self._expect_op("=")
            sets.append((column, self._parse_expr()))
            if not self._eat_punct(","):
                break
        where = None
        if self._eat_kw("WHERE"):
            where = self._parse_expr()
        return Update(table, sets, where)

    def _parse_delete(self):
        self._expect_kw("DELETE")
        self._expect_kw("FROM")
        table = self._parse_source()
        where = None
        if self._eat_kw("WHERE"):
            where = self._parse_expr()
        return Delete(table, where)

    # -- expressions ------------------------------------------------------
    def _parse_expr(self):
        return self._parse_or()

    def _parse_or(self):
        left = self._parse_and()
        while self._eat_kw("OR"):
            left = BinaryOp("OR", left, self._parse_and())
        return left

    def _parse_and(self):
        left = self._parse_not()
        while self._eat_kw("AND"):
            left = BinaryOp("AND", left, self._parse_not())
        return left

    def _parse_not(self):
        if self._eat_kw("NOT"):
            return UnaryOp("NOT", self._parse_not())
        return self._parse_comparison()

    def _parse_comparison(self):
        left = self._parse_additive()
        while True:
            token = self._peek()
            if token.kind == "op" and token.value in (
                "=", "==", "!=", "<>", "<", "<=", ">", ">="
            ):
                op = self._next().value
                left = BinaryOp(op, left, self._parse_additive())
                continue
            if self._at_kw("IS"):
                self._next()
                negated = self._eat_kw("NOT")
                self._expect_kw("NULL")
                left = IsNullExpr(left, negated)
                continue
            if self._at_kw("NOT"):
                nxt = self._peek(1)
                word = nxt.value.upper() if nxt.kind == "ident" else ""
                if word in ("IN", "LIKE", "BETWEEN"):
                    self._next()
                    left = self._parse_predicate_tail(left, word, True)
                    continue
                break
            if self._at_kw("IN"):
                self._next()
                left = self._parse_predicate_tail(left, "IN", False)
                continue
            if self._at_kw("LIKE"):
                self._next()
                left = self._parse_predicate_tail(left, "LIKE", False)
                continue
            if self._at_kw("BETWEEN"):
                self._next()
                left = self._parse_predicate_tail(left, "BETWEEN", False)
                continue
            break
        return left

    def _parse_predicate_tail(self, left, word, negated):
        if word == "IN":
            self._expect_punct("(")
            if self._at_kw("SELECT") or self._at_kw("WITH"):
                query = self._parse_query()
                self._expect_punct(")")
                return InExpr(left, [], query, negated)
            values = [self._parse_expr()]
            while self._eat_punct(","):
                values.append(self._parse_expr())
            self._expect_punct(")")
            return InExpr(left, values, None, negated)
        if word == "LIKE":
            return LikeExpr(left, self._parse_additive(), negated)
        low = self._parse_additive()
        self._expect_kw("AND")
        high = self._parse_additive()
        return BetweenExpr(left, low, high, negated)

    def _parse_additive(self):
        left = self._parse_multiplicative()
        while True:
            token = self._peek()
            if token.kind == "op" and token.value in ("+", "-"):
                op = self._next().value
                left = BinaryOp(op, left, self._parse_multiplicative())
            else:
                break
        return left

    def _parse_multiplicative(self):
        left = self._parse_unary()
        while True:
            token = self._peek()
            if token.kind == "op" and token.value in ("*", "/", "%"):
                op = self._next().value
                left = BinaryOp(op, left, self._parse_unary())
            else:
                break
        return left

    def _parse_unary(self):
        token = self._peek()
        if token.kind == "op" and token.value in ("-", "+"):
            self._next()
            return UnaryOp(token.value, self._parse_unary())
        return self._parse_primary()

    def _parse_primary(self):
        token = self._peek()
        if token.kind == "number":
            self._next()
            if "." in token.value:
                return Literal(float(token.value), "number")
            return Literal(int(token.value), "number")
        if token.kind == "string":
            self._next()
            return Literal(token.value, "string")
        if token.kind == "punct" and token.value == "(":
            self._next()
            if self._at_kw("SELECT") or self._at_kw("WITH"):
                query = self._parse_query()
                self._expect_punct(")")
                return SubqueryExpr(query)
            expr = self._parse_expr()
            if self._at_punct(","):
                items = [expr]
                while self._eat_punct(","):
                    items.append(self._parse_expr())
                self._expect_punct(")")
                return TupleExpr(items)
            self._expect_punct(")")
            return expr
        if token.kind == "op" and token.value == "*":
            self._next()
            return Star()
        if token.kind == "ident":
            upper = token.value.upper() if not token.quoted else ""
            if upper in ("NULL", "TRUE", "FALSE") and not (
                self._peek(1).kind == "punct" and self._peek(1).value == "("
            ):
                self._next()
                if upper == "NULL":
                    return Literal(None, "null")
                return Literal(upper == "TRUE", "bool")
            if upper == "EXISTS":
                self._next()
                self._expect_punct("(")
                query = self._parse_query()
                self._expect_punct(")")
                return ExistsExpr(query)
            if upper == "CASE":
                return self._parse_case()
            name = self._ident()
            parts = [name]
            while self._eat_punct("."):
                if self._at_op("*"):
                    self._next()
                    return Star(".".join(parts))
                parts.append(self._ident())
            if self._at_punct("("):
                return self._parse_function(".".join(parts))
            if len(parts) == 1:
                return Column(parts[0])
            return Column(parts[-1], ".".join(parts[:-1]))
        raise ParseError("unexpected token %r" % (token.value,))

    def _parse_function(self, name):
        self._expect_punct("(")
        distinct = self._eat_kw("DISTINCT")
        args = []
        if self._at_punct(")"):
            pass
        elif self._at_op("*"):
            self._next()
            args = [Star()]
        else:
            args = [self._parse_expr()]
            while self._eat_punct(","):
                args.append(self._parse_expr())
        self._expect_punct(")")
        return FunctionCall(name, args, distinct)

    def _parse_case(self):
        self._expect_kw("CASE")
        operand = None
        if not self._at_kw("WHEN"):
            operand = self._parse_expr()
        whens = []
        while self._eat_kw("WHEN"):
            cond = self._parse_expr()
            self._expect_kw("THEN")
            whens.append((cond, self._parse_expr()))
        else_ = None
        if self._eat_kw("ELSE"):
            else_ = self._parse_expr()
        self._expect_kw("END")
        return CaseExpr(operand, whens, else_)


def parse(sql: str):
    """Parse a single SQL statement and return its AST root."""
    text = sql.strip()
    if text.endswith(";"):
        text = text[:-1]
    parser = _Parser(tokenize(text))
    statement = parser.parse_statement()
    if parser._peek().kind != "eof":
        raise ParseError("unexpected trailing input near %r" % (parser._peek().value,))
    return statement
