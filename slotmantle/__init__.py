"""slotmantle — key-slot management for encrypted backup archives."""

from .slotfmt.keywrap import MASTER_KEY_LEN, MASTER_KEY_MAGIC, generate_master_key

__all__ = ["MASTER_KEY_LEN", "MASTER_KEY_MAGIC", "generate_master_key"]
__version__ = "0.1.0"
