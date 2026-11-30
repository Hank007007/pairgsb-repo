"""Walk the fixtures through registration and authentication."""

from __future__ import annotations

import json
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))

from sigilpin.registry import CredentialRegistry  # noqa: E402
from sigilpin.service import finish_authentication, finish_registration  # noqa: E402


def load(name):
    return json.loads((ROOT / "fixtures" / name).read_text(encoding="utf-8"))


def accepting_verifier(credential, request):
    return True


def main():
    tenants = load("tenants.json")
    registrations = load("registrations.json")
    assertions = load("assertions.json")

    registry = CredentialRegistry()

    for item in registrations:
        result = finish_registration(
            registry, tenants[item["tenant"]], item["request"]
        )
        print(f"register {item['name']:<24} ok={result['ok']} reason={result['reason']}")

    for item in assertions:
        result = finish_authentication(
            registry,
            tenants,
            item["tenant"],
            item["request"],
            accepting_verifier,
        )
        print(
            f"authenticate {item['name']:<20} ok={result['ok']} "
            f"reason={result['reason']}"
        )

    for item in registrations:
        request = item["request"]
        stored = registry.get(request["rp_id"], request["credential_id"])
        if stored is None:
            print(f"lookup {item['name']:<28} absent")
        else:
            print(
                f"lookup {item['name']:<28} sign_count={stored['sign_count']} "
                f"suspended={stored['suspended']}"
            )


if __name__ == "__main__":
    main()
