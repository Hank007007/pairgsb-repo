"""hashmigrate — unified account credential library."""

from .audit import Record
from .config import Config
from .errors import PepperMissing
from .hashing import check_password, hash_password
from .login import LoginResult, authenticate
from .policy import needs_rehash, record_failure, should_lock
from .records import PasswordRecord, decode, encode
from .store import CredentialStore

__all__ = [
    "Config",
    "CredentialStore",
    "LoginResult",
    "PasswordRecord",
    "PepperMissing",
    "Record",
    "authenticate",
    "check_password",
    "decode",
    "encode",
    "hash_password",
    "needs_rehash",
    "record_failure",
    "should_lock",
]
