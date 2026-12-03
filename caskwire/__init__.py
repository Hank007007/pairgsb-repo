"""caskwire — multi-tenant cache access layer for a shared Redis instance."""

from .client import CacheError, Client
from .wire import ProtocolError

__all__ = ["Client", "CacheError", "ProtocolError"]
__version__ = "0.1.0"
