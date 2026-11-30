"""地址规范化与发件域白名单。"""

from .policy import allowed_sender_domain, canonical_address

__all__ = ["canonical_address", "allowed_sender_domain"]
