"""Tests for configuration loading."""

import textwrap

from pkg.intake.loader import load_settings


def _write(tmp_path, text):
    path = tmp_path / "allowlist.yaml"
    path.write_text(textwrap.dedent(text), encoding="utf-8")
    return path


def test_config_parses_allow_and_persistent(tmp_path):
    path = _write(
        tmp_path,
        """\
        allow:
          - decimal.Decimal
          - db.models.*
          - legacy.cache.Handle
        persistent:
          tenant: default
          shard: shard-0
        """,
    )
    settings = load_settings(path)
    assert "decimal.Decimal" in settings.entries
    assert "legacy.cache.Handle" in settings.entries
    assert any(entry.startswith("db.models") for entry in settings.entries)
    assert settings.persistent == {"tenant": "default", "shard": "shard-0"}


def test_config_ignores_comments_and_blanks(tmp_path):
    path = _write(
        tmp_path,
        """\
        # leading comment

        allow:
          # an entry
          - datetime.date

        persistent: {}
        """,
    )
    settings = load_settings(path)
    assert settings.entries == ("datetime.date",)
    assert settings.persistent == {}


def test_config_preserves_exact_entries(tmp_path):
    path = _write(
        tmp_path,
        """\
        allow:
          - db.models.User
        persistent: {}
        """,
    )
    settings = load_settings(path)
    assert settings.entries == ("db.models.User",)


def test_empty_config_is_allowed(tmp_path):
    path = _write(tmp_path, "allow: []\npersistent: {}\n")
    settings = load_settings(path)
    assert settings.entries == ()
    assert settings.persistent == {}


def test_shipped_config_loads():
    settings = load_settings()
    assert "decimal.Decimal" in settings.entries
    assert "datetime.date" in settings.entries
    assert "db.models.User" in settings.entries
    assert "tenant" in settings.persistent
