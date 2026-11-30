"""Run a handful of login attempts against the demo credential store.

Usage (from the repository root)::

    python demo/login_demo.py
"""

from __future__ import annotations

import os
import shutil
import sys
import tempfile

sys.path.insert(0, os.path.dirname(os.path.dirname(os.path.abspath(__file__))))

from hashmigrate.config import Config  # noqa: E402
from hashmigrate.login import authenticate  # noqa: E402
from hashmigrate.store import CredentialStore  # noqa: E402


CONFIG = Config.from_dict(
    {
        "peppers": ["pepper-v0-legacy-ring", "pepper-v1-current"],
        "active": 1,
    }
)

ATTEMPTS = [
    ("ada", "ada-legacy-pass"),
    ("bob", "bob-2019-pass"),
    ("cleo", "cleo-early-pass"),
    ("dave", "dave-lowcost-pass"),
    ("erin", "erin-current-pass"),
    ("ada", "definitely-not-the-password"),
    ("nobody", "whatever"),
]


def main() -> None:
    repo_root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    source = os.path.join(repo_root, "fixtures", "records.txt")
    workdir = tempfile.mkdtemp(prefix="hashmigrate-demo-")
    target = os.path.join(workdir, "records.txt")
    shutil.copyfile(source, target)

    store = CredentialStore(target)
    print(f"store: {target}")
    for username, password in ATTEMPTS:
        result = authenticate(store, username, password, CONFIG, audit_path=os.path.join(workdir, "audit.jsonl"))
        record = result.record
        if record is None:
            print(f"{username:8s} -> ok={result.ok!s:5s} reason={result.reason}")
        else:
            print(
                f"{username:8s} -> ok={result.ok!s:5s} reason={result.reason} "
                f"scheme={record.scheme} n={record.n} r={record.r} p={record.p} pv={record.pv}"
            )
    print("--- store after demo ---")
    with open(target, "r", encoding="utf-8") as handle:
        for line in handle:
            print(line.rstrip("\n"))


if __name__ == "__main__":
    main()
