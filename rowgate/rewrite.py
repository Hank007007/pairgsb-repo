"""Predicate injection and SQL rendering.

``inject`` turns a parsed statement into an executable statement plus the
parameters that go with it.  ``render`` writes an AST back out as SQL.
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, Optional

from . import parser as ast
from .policy import Policy
from .session import Session


class RewriteError(Exception):
    """Raised when a statement cannot be rewritten."""


@dataclass
class TenantPredicate:
    """A row-level tenant condition attached to a table reference."""

    qualifier: str
    column: str
    tenant: Any


@dataclass
class RewriteResult:
    sql: str
    params: list
    policy_version: int


# ---------------------------------------------------------------------------
# Injection
# ---------------------------------------------------------------------------


def qualify(name: str, alias: Optional[str]) -> str:
    return alias if alias else name


def _predicate(session: Session, rule, qualifier: str) -> TenantPredicate:
    return TenantPredicate(qualifier, rule.tenant_column, session.predicate_tenant())


def _apply(source, where, session: Session, policy: Policy):
    """Attach a tenant predicate to the table in ``source`` if it has one."""
    if not isinstance(source, ast.TableRef):
        return where
    rule = policy.table_policy(source.name)
    if rule.tenant_column is None:
        return where
    if session.can_bypass(rule.cross_tenant_roles):
        return where
    predicate = _predicate(session, rule, qualify(source.name, source.alias))
    if where is None:
        return predicate
    return ast.BinaryOp("AND", where, predicate)


def inject(statement, session: Session, policy: Policy) -> RewriteResult:
    """Add tenant predicates to ``statement``.

    Returns the rendered SQL and its parameters.
    """
    statement = _inject(statement, session, policy)
    context = _RenderContext()
    sql = render(statement, context)
    return RewriteResult(sql=sql, params=context.params, policy_version=policy.version)


def _inject(statement, session: Session, policy: Policy):
    if isinstance(statement, ast.Select):
        statement.where = _apply(statement.from_, statement.where, session, policy)
        return statement
    if isinstance(statement, ast.Update):
        statement.where = _apply(statement.table, statement.where, session, policy)
        return statement
    if isinstance(statement, ast.Delete):
        statement.where = _apply(statement.table, statement.where, session, policy)
        return statement
    return statement


# ---------------------------------------------------------------------------
# Rendering
# ---------------------------------------------------------------------------

_PRECEDENCE = {
    "OR": 1,
    "AND": 2,
}
_COMPARISONS = {"=", "==", "!=", "<>", "<", "<=", ">", ">="}


@dataclass
class _RenderContext:
    params: list = field(default_factory=list)

    def bind(self, value):
        self.params.append(value)
        return "?"


def render(node, context: Optional[_RenderContext] = None) -> str:
    """Render ``node`` as SQL, collecting bound parameters into ``context``."""
    if context is None:
        context = _RenderContext()
    return _render(node, context)


def _render(node, ctx: _RenderContext) -> str:
    if isinstance(node, ast.Select):
        return _render_select(node, ctx)
    if isinstance(node, ast.SetOp):
        return _render_setop(node, ctx)
    if isinstance(node, ast.With):
        return _render_with(node, ctx)
    if isinstance(node, ast.Insert):
        return _render_insert(node, ctx)
    if isinstance(node, ast.Update):
        return _render_update(node, ctx)
    if isinstance(node, ast.Delete):
        return _render_delete(node, ctx)
    return _render_expr(node, ctx)


def _render_select(node: ast.Select, ctx: _RenderContext) -> str:
    parts = ["SELECT"]
    if node.distinct:
        parts.append("DISTINCT")
    parts.append(", ".join(_render_select_item(item, ctx) for item in node.columns))
    if node.from_ is not None:
        parts.append("FROM")
        parts.append(_render_source(node.from_, ctx))
    for join in node.joins:
        parts.append(_render_join(join, ctx))
    if node.where is not None:
        parts.append("WHERE")
        parts.append(_render_expr(node.where, ctx))
    if node.group_by:
        parts.append("GROUP BY")
        parts.append(", ".join(_render_expr(expr, ctx) for expr in node.group_by))
    if node.having is not None:
        parts.append("HAVING")
        parts.append(_render_expr(node.having, ctx))
    if node.order_by:
        parts.append("ORDER BY")
        parts.append(", ".join(_render_order(item, ctx) for item in node.order_by))
    if node.limit is not None:
        parts.append("LIMIT")
        parts.append(_render_expr(node.limit, ctx))
    if node.offset is not None:
        parts.append("OFFSET")
        parts.append(_render_expr(node.offset, ctx))
    return " ".join(parts)


def _render_select_item(item: ast.SelectItem, ctx: _RenderContext) -> str:
    text = _render_expr(item.expr, ctx)
    if item.alias:
        text += " AS " + _quote_ident(item.alias)
    return text


def _render_order(item, ctx: _RenderContext) -> str:
    expr, direction = item
    text = _render_expr(expr, ctx)
    if direction:
        text += " " + direction
    return text


def _render_source(source, ctx: _RenderContext) -> str:
    if isinstance(source, ast.TableRef):
        text = _quote_ident(source.name)
        if source.alias:
            text += " AS " + _quote_ident(source.alias)
        return text
    if isinstance(source, ast.SubqueryRef):
        text = "(" + _render(source.query, ctx) + ")"
        if source.alias:
            text += " AS " + _quote_ident(source.alias)
        return text
    raise RewriteError("unsupported source %r" % (source,))


def _render_join(join: ast.Join, ctx: _RenderContext) -> str:
    kind = (join.kind + " ") if join.kind else ""
    text = kind + "JOIN " + _render_source(join.source, ctx)
    if join.on is not None:
        text += " ON " + _render_expr(join.on, ctx)
    if join.using:
        text += " USING (" + ", ".join(_quote_ident(c) for c in join.using) + ")"
    return text


def _render_setop(node: ast.SetOp, ctx: _RenderContext) -> str:
    return _render(node.left, ctx) + " " + node.op + " " + _render(node.right, ctx)


def _render_with(node: ast.With, ctx: _RenderContext) -> str:
    pieces = []
    for cte in node.ctes:
        text = _quote_ident(cte.name)
        if cte.columns:
            text += " (" + ", ".join(_quote_ident(c) for c in cte.columns) + ")"
        text += " AS (" + _render(cte.query, ctx) + ")"
        pieces.append(text)
    return "WITH " + ", ".join(pieces) + " " + _render(node.body, ctx)


def _render_insert(node: ast.Insert, ctx: _RenderContext) -> str:
    text = "INSERT INTO " + _quote_ident(node.table.name)
    if node.columns:
        text += " (" + ", ".join(_quote_ident(c) for c in node.columns) + ")"
    if node.select is not None:
        return text + " " + _render(node.select, ctx)
    rows = []
    for row in node.values:
        rows.append("(" + ", ".join(_render_expr(expr, ctx) for expr in row) + ")")
    return text + " VALUES " + ", ".join(rows)


def _render_update(node: ast.Update, ctx: _RenderContext) -> str:
    text = "UPDATE " + _render_source(node.table, ctx)
    text += " SET " + ", ".join(
        "%s = %s" % (_quote_ident(column), _render_expr(expr, ctx))
        for column, expr in node.sets
    )
    if node.where is not None:
        text += " WHERE " + _render_expr(node.where, ctx)
    return text


def _render_delete(node: ast.Delete, ctx: _RenderContext) -> str:
    text = "DELETE FROM " + _render_source(node.table, ctx)
    if node.where is not None:
        text += " WHERE " + _render_expr(node.where, ctx)
    return text


def _render_expr(node, ctx: _RenderContext) -> str:
    if isinstance(node, TenantPredicate):
        return "%s.%s = '%s'" % (node.qualifier, node.column, node.tenant)
    if isinstance(node, ast.Placeholder):
        return ctx.bind(node.value)
    if isinstance(node, ast.RawPredicate):
        return node.text
    if isinstance(node, ast.Literal):
        return _render_literal(node)
    if isinstance(node, ast.Column):
        if node.table:
            return _quote_ident(node.table) + "." + _quote_ident(node.name)
        return _quote_ident(node.name)
    if isinstance(node, ast.Star):
        if node.table:
            return _quote_ident(node.table) + ".*"
        return "*"
    if isinstance(node, ast.BinaryOp):
        return _render_binary(node, ctx)
    if isinstance(node, ast.UnaryOp):
        operand = _render_expr(node.operand, ctx)
        if isinstance(node.operand, ast.BinaryOp):
            operand = "(" + operand + ")"
        return node.op + " " + operand
    if isinstance(node, ast.FunctionCall):
        args = ", ".join(_render_expr(arg, ctx) for arg in node.args)
        prefix = "DISTINCT " if node.distinct else ""
        return _quote_ident(node.name) + "(" + prefix + args + ")"
    if isinstance(node, ast.SubqueryExpr):
        return "(" + _render(node.query, ctx) + ")"
    if isinstance(node, ast.ExistsExpr):
        prefix = "NOT EXISTS" if node.negated else "EXISTS"
        return prefix + " (" + _render(node.query, ctx) + ")"
    if isinstance(node, ast.InExpr):
        prefix = "NOT IN" if node.negated else "IN"
        if node.query is not None:
            body = _render(node.query, ctx)
        else:
            body = ", ".join(_render_expr(value, ctx) for value in node.values)
        return "%s %s (%s)" % (_render_expr(node.expr, ctx), prefix, body)
    if isinstance(node, ast.BetweenExpr):
        prefix = "NOT BETWEEN" if node.negated else "BETWEEN"
        return "%s %s %s AND %s" % (
            _render_expr(node.expr, ctx),
            prefix,
            _render_expr(node.low, ctx),
            _render_expr(node.high, ctx),
        )
    if isinstance(node, ast.IsNullExpr):
        return "%s IS%s NULL" % (
            _render_expr(node.expr, ctx),
            " NOT" if node.negated else "",
        )
    if isinstance(node, ast.LikeExpr):
        prefix = "NOT LIKE" if node.negated else "LIKE"
        return "%s %s %s" % (
            _render_expr(node.expr, ctx),
            prefix,
            _render_expr(node.pattern, ctx),
        )
    if isinstance(node, ast.TupleExpr):
        return "(" + ", ".join(_render_expr(item, ctx) for item in node.items) + ")"
    if isinstance(node, ast.CaseExpr):
        pieces = ["CASE"]
        if node.operand is not None:
            pieces.append(_render_expr(node.operand, ctx))
        for cond, value in node.whens:
            pieces.append(
                "WHEN %s THEN %s"
                % (_render_expr(cond, ctx), _render_expr(value, ctx))
            )
        if node.else_ is not None:
            pieces.append("ELSE " + _render_expr(node.else_, ctx))
        pieces.append("END")
        return " ".join(pieces)
    raise RewriteError("unsupported expression %r" % (node,))


def _render_binary(node: ast.BinaryOp, ctx: _RenderContext) -> str:
    left = _render_expr(node.left, ctx)
    right = _render_expr(node.right, ctx)
    if isinstance(node.left, ast.BinaryOp) and _needs_parens(node.left, node, "left"):
        left = "(" + left + ")"
    if isinstance(node.right, ast.BinaryOp) and _needs_parens(node.right, node, "right"):
        right = "(" + right + ")"
    return "%s %s %s" % (left, node.op, right)


def _needs_parens(child: ast.BinaryOp, parent: ast.BinaryOp, side: str) -> bool:
    child_prec = _PRECEDENCE.get(child.op, 3)
    parent_prec = _PRECEDENCE.get(parent.op, 3)
    if child_prec != parent_prec:
        return child_prec < parent_prec
    if parent.op in ("AND", "OR"):
        return False
    # Same precedence arithmetic: keep the original grouping explicit.
    return True


def _render_literal(node: ast.Literal) -> str:
    if node.kind == "null":
        return "NULL"
    if node.kind == "bool":
        return "1" if node.value else "0"
    if node.kind == "number":
        return repr(node.value)
    return _quote_string(node.value)


def _quote_string(value: Any) -> str:
    return "'" + str(value).replace("'", "''") + "'"


def _quote_ident(name: str) -> str:
    if not name:
        return name
    if all(all(ch.isalnum() or ch == "_" for ch in part) for part in name.split(".")):
        return name
    return '"' + name.replace('"', '""') + '"'
