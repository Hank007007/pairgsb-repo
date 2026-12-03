"""Issuance policy constants.

Every bound here is a ceiling that registration entries may tighten but never
raise.  See docs/svid-issuance.md §2.
"""

from __future__ import annotations

from datetime import timedelta

#: Hard ceiling on any SVID lifetime (docs/svid-issuance.md §2.1).
MAX_SVID_TTL = timedelta(hours=24)

#: Lifetime applied when neither the entry nor the request asks for one (§2.2).
DEFAULT_SVID_TTL = timedelta(hours=1)

#: Operator-configured minimum; anything shorter is out of range (§2.2).
MIN_SVID_TTL = timedelta(minutes=1)
