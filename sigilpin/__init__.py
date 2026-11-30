"""sigilpin — passkey credential registration and assertion validation."""

from .audit import Record
from .counter import CounterOutcome, check_and_update, quick_check
from .policy import evaluate, flags_consistent
from .registry import CredentialError, CredentialRegistry
from .scoping import is_suffix_label, origin_ok, rp_id_matches
from .service import finish_authentication, finish_registration

__all__ = [
    "CounterOutcome",
    "CredentialError",
    "CredentialRegistry",
    "Record",
    "check_and_update",
    "evaluate",
    "finish_authentication",
    "finish_registration",
    "flags_consistent",
    "is_suffix_label",
    "origin_ok",
    "quick_check",
    "rp_id_matches",
]
