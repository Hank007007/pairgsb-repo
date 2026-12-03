"""Public facade used by the internal services."""

from .errors import CacheError
from .wire import reader
from . import store as store_module


class Client:
    """Namespaced access to the shared cache for a single tenant."""

    def __init__(self, tenant, pool, store=None, scripts=None):
        from .scripts import ScriptRunner

        self.tenant = tenant
        self.pool = pool
        self.store = store if store is not None else store_module.Store(pool)
        self.scripts = scripts if scripts is not None else ScriptRunner(pool)

    # -- single key -------------------------------------------------------

    def get(self, key):
        try:
            return self.store.get(self.tenant, key)
        except store_module.StoreError as exc:
            raise CacheError(f"{self.tenant}:{key}: {exc}") from None

    def set(self, key, value):
        try:
            return self.store.set(self.tenant, key, value)
        except store_module.StoreError as exc:
            raise CacheError(f"{self.tenant}:{key}: {exc}") from None

    def delete(self, key):
        try:
            return self.store.delete(self.tenant, key)
        except store_module.StoreError as exc:
            raise CacheError(f"{self.tenant}:{key}: {exc}") from None

    # -- batches -----------------------------------------------------------

    def mget(self, keys):
        keys = list(keys)
        try:
            return self.store.mget(self.tenant, keys)
        except store_module.StoreError as exc:
            raise CacheError(
                f"{self.tenant}: mget {','.join(str(k) for k in keys)}: {exc}"
            ) from None

    def delete_many(self, keys):
        keys = list(keys)
        try:
            return self.store.delete_many(self.tenant, keys)
        except store_module.StoreError as exc:
            raise CacheError(f"{self.tenant}: {exc}") from None

    # -- scanning ----------------------------------------------------------

    def scan(self, pattern="*", cursor=0, count=store_module.DEFAULT_SCAN_COUNT):
        try:
            return self.store.scan(self.tenant, pattern, cursor, count)
        except store_module.StoreError as exc:
            raise CacheError(f"{self.tenant}: scan {pattern}: {exc}") from None

    # -- scripts -----------------------------------------------------------

    def counter(self, key, ttl=60):
        prefix = f"{self.tenant}:{key}"
        reply = self.scripts.run_counter(
            self.tenant, "counter_bump", prefix, str(ttl)
        )
        return int(reply)

    def close(self):
        self.pool.close()
