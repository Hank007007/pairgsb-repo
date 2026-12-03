"""Command-line entry point: ``python -m slotmantle``."""

from __future__ import annotations

import argparse
import tempfile
from pathlib import Path

from .kms import FakeKMS
from .restore.runner import Runner
from .slotfmt import manifest as manifest_mod
from .slotfmt import schema
from .slotfmt.keywrap import generate_master_key
from .storage import FakeArchiveStore


def _demo() -> int:
    kms = FakeKMS()
    kms.add_key("daily-kms")
    master_key = generate_master_key()

    store = FakeArchiveStore()
    payload = b"slotmantle demo archive payload\n"
    store.put("demo-archive", payload, master_key)

    slots = [
        schema.kms_slot("daily-kms", kms, master_key),
        schema.passphrase_slot("ops-phrase", "correct horse battery staple", master_key),
    ]
    manifest = schema.new_manifest("demo-archive", slots=slots, meta={"purpose": "demo"})

    with tempfile.TemporaryDirectory() as tmp:
        tmp_path = Path(tmp)
        manifest_path = tmp_path / "manifest.json"
        manifest_mod.write(manifest, manifest_path)

        runner = Runner(store, kms=kms)
        destination = tmp_path / "restored.bin"
        runner.restore(manifest_path, destination, passphrase="correct horse battery staple")

        restored = destination.read_bytes()
        status = "ok" if restored == payload else "mismatch"
        print(f"archive_id: demo-archive")
        print(f"slots: {', '.join(str(slot['id']) for slot in slots)}")
        print(f"restored: {len(restored)} bytes ({status})")
    return 0


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(prog="slotmantle")
    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("demo", help="run an end-to-end in-memory demonstration")
    args = parser.parse_args(argv)

    if args.command == "demo":
        return _demo()
    parser.error(f"unknown command: {args.command}")
    return 2


if __name__ == "__main__":
    raise SystemExit(main())
