from __future__ import annotations

import base64
import time

from gatecert.authorize import authorize_login
from gatecert.cert import parse_certificate
from gatecert.hosts import load_host_policy
from gatecert.revoke import Krl


def test_single_host_single_ca_exact_principal(ca, policy_file, signed_cert):
    policy = load_host_policy(
        policy_file(
            {
                "host": "web01",
                "allowed_cas": [base64.b64encode(ca.public_key_blob).decode("ascii")],
                "allow_principals": ["alice"],
                "principal_map": [{"pattern": r"^alice$", "account": "alice"}],
            }
        )
    )
    now = int(time.time())
    certificate = parse_certificate(
        signed_cert(
            principals=["alice"],
            key_id="alice@example",
            valid_after=now - 3600,
            valid_before=now + 3600,
        )
    )

    decision = authorize_login(certificate, policy, Krl())

    assert decision.allowed is True
    assert decision.local_account == "alice"
    assert '"decision": "allow"' in decision.audit
