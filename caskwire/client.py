"""Public facade used by the internal services."""

import re

from .errors import CacheError
from .keyspace import validate_tenant
from .scripts import ScriptError
from .wire import reader
from . import store as store_module

_CODE_RE = re.compile(r"[A-Za-z][A-Za-z0-9_-]*")


class Client:
    """Namespaced access to the shared cache for a single tenant."""

    def __init__(self, tenant, pool, store=None, scripts=None):
        from .scripts import ScriptRunner

        self.tenant = tenant
        self.pool = pool
        self.store = store if store is not None else store_module.Store(pool)
        self.scripts = scripts if scripts is not None else ScriptRunner(pool)

    def _require_tenant(self):
        if not validate_tenant(self.tenant):
            raise CacheError("INVALID_TENANT")

    @staticmethod
    def _fail(exc):
        candidate = str(getattr(exc, "code", None) or "ERROR").split(" ", 1)[0]
        code = candidate if _CODE_RE.fullmatch(candidate) else "ERROR"
        raise CacheError(code) from None

    # -- single key -------------------------------------------------------

    def get(self, key):
        self._require_tenant()
        try:
            return self.store.get(self.tenant, key)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    def set(self, key, value):
        self._require_tenant()
        try:
            return self.store.set(self.tenant, key, value)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    def delete(self, key):
        self._require_tenant()
        try:
            return self.store.delete(self.tenant, key)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    # -- batches -----------------------------------------------------------

    def mget(self, keys):
        keys = list(keys)
        self._require_tenant()
        try:
            return self.store.mget(self.tenant, keys)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    def delete_many(self, keys):
        keys = list(keys)
        self._require_tenant()
        try:
            return self.store.delete_many(self.tenant, keys)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    # -- scanning ----------------------------------------------------------

    def scan(self, pattern="*", cursor=0, count=store_module.DEFAULT_SCAN_COUNT):
        self._require_tenant()
        try:
            return self.store.scan(self.tenant, pattern, cursor, count)
        except store_module.StoreError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None

    # -- scripts -----------------------------------------------------------

    def counter(self, key, ttl=60):
        self._require_tenant()
        try:
            reply = self.scripts.run_counter(
                self.tenant, "counter_bump", key, str(ttl)
            )
        except ScriptError as exc:
            self._fail(exc)
        except reader.ProtocolError as exc:
            self._fail(exc)
        except OSError:
            raise CacheError("IO") from None
        try:
            return int(reply)
        except (TypeError, ValueError):
            raise CacheError("PROTOCOL") from None

    def close(self):
        self.pool.close()
