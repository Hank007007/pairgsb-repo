"""Development helper: regenerate fixtures/records.txt.

Run with ``python scripts/gen_fixtures.py`` from the repository root.  This is
not part of the test suite; it seeds the demo database with records written
across the three eras the library has lived through.
"""

from __future__ import annotations

import base64
import hashlib
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from hashmigrate.hashing import compute_digest  # noqa: E402
from hashmigrate.records import PasswordRecord, encode  # noqa: E402


PEPPERS = [b"pepper-v0-legacy-ring", b"pepper-v1-current"]


def b64(raw: bytes) -> str:
    return base64.urlsafe_b64encode(raw).rstrip(b"=").decode("ascii")


def sha256_record(password: str, salt: bytes, pepper: bytes) -> PasswordRecord:
    digest = compute_digest("sha256", password, salt, pepper)
    return PasswordRecord(scheme="sha256", salt=salt, digest=digest)


def pbkdf2_record(password: str, salt: bytes, pepper: bytes, iterations: int) -> PasswordRecord:
    digest = compute_digest("pbkdf2", password, salt, pepper, iterations=iterations)
    return PasswordRecord(
        scheme="pbkdf2",
        salt=salt,
        digest=digest,
        iterations=iterations,
    )


def scrypt_record(password, salt, pepper, n, r, p, pv):
    digest = compute_digest("scrypt", password, salt, pepper, n=n, r=r, p=p)
    return PasswordRecord(
        scheme="scrypt", salt=salt, digest=digest, n=n, r=r, p=p, pv=pv
    )


CLEO_SALT = os.urandom(16)


USERS = [
    # username, password, encoded-record
    ("ada", "ada-legacy-pass", encode(sha256_record("ada-legacy-pass", os.urandom(16), PEPPERS[0]))),
    ("bob", "bob-2019-pass", encode(pbkdf2_record("bob-2019-pass", os.urandom(16), PEPPERS[0], 120000))),
    # Early scrypt record: six fields, no pv segment, low cost.
    (
        "cleo",
        "cleo-early-pass",
        "$".join(
            [
                "scrypt",
                b64(CLEO_SALT),
                "4096",
                "8",
                "1",
                b64(
                    compute_digest(
                        "scrypt",
                        "cleo-early-pass",
                        CLEO_SALT,
                        PEPPERS[0],
                        n=4096,
                        r=8,
                        p=1,
                    )
                ),
            ]
        ),
    ),
    # Low-cost scrypt written with v0 pepper and a pv segment.
    ("dave", "dave-lowcost-pass", encode(scrypt_record("dave-lowcost-pass", os.urandom(16), PEPPERS[0], 4096, 8, 1, 0))),
    # Current scrypt record at the floor, v1 pepper.
    ("erin", "erin-current-pass", encode(scrypt_record("erin-current-pass", os.urandom(16), PEPPERS[1], 16384, 8, 1, 1))),
]


def main() -> None:
    out = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "fixtures", "records.txt")
    with open(out, "w", encoding="utf-8", newline="\n") as handle:
        handle.write("# demo credential store: username:encoded-record\n")
        for username, _, encoded in USERS:
            handle.write(f"{username}:{encoded}\n")
    print(f"wrote {out}")


if __name__ == "__main__":
    main()
