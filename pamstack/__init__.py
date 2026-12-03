"""pamchain — a PAM-style authentication stack evaluator."""

from .codes import ConfigError
from .service import Service, authenticate, check_config

__all__ = ["Service", "authenticate", "check_config", "ConfigError"]
