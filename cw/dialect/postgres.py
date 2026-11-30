"""PostgreSQL 方言。"""

from .base import Dialect, register


class PostgresDialect(Dialect):
    name = "postgres"

    def quote(self, part):
        return '"' + part + '"'

    def placeholder(self, index):
        return "?"

    def like_escape_clause(self):
        return "ESCAPE '\\'"

    def render_limit(self, limit, offset):
        if offset is None:
            return "LIMIT " + str(limit)
        return "LIMIT " + str(limit) + " OFFSET " + str(offset)


register(PostgresDialect())
