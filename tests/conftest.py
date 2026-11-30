"""Shared fixtures for the intake tests."""

import sys
import types

import pytest

from pkg.intake.loader import load_settings


@pytest.fixture(scope="session")
def settings():
    return load_settings()


@pytest.fixture()
def models():
    """Install a temporary ``db.models`` package for round-trip tests."""
    db = types.ModuleType("db")
    db.__path__ = []
    models_pkg = types.ModuleType("db.models")
    db.models = models_pkg

    class User:
        pass

    class Order:
        pass

    for cls in (User, Order):
        cls.__module__ = "db.models"
    User.__qualname__ = "User"
    Order.__qualname__ = "Order"
    models_pkg.User = User
    models_pkg.Order = Order

    previous = {name: sys.modules.get(name) for name in ("db", "db.models")}
    sys.modules["db"] = db
    sys.modules["db.models"] = models_pkg
    try:
        yield models_pkg
    finally:
        for name, module in previous.items():
            if module is None:
                sys.modules.pop(name, None)
            else:
                sys.modules[name] = module
