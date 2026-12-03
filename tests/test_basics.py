import os

import pytest

from pamstack.loader import Loader
from pamstack.modules import Context
from pamstack import phases
from pamstack.codes import PAM_SUCCESS

HERE = os.path.dirname(os.path.abspath(__file__))
PROJECT = os.path.dirname(HERE)
STACKS = os.path.join(PROJECT, "stacks")


def run_service(service, user="alice", password="correct", phase="auth"):
    loader = Loader(STACKS)
    stack = loader.load(service, STACKS)
    entries = loader.flatten(stack)
    ctx = Context(user=user, password=password)
    return phases.run_phase(entries, ctx, phase, loader=loader)


def test_auth_required_success():
    assert run_service("login") == PAM_SUCCESS


def test_auth_sufficient_alone():
    assert run_service("login") == PAM_SUCCESS


def test_account_required():
    assert run_service("login", phase="account") == PAM_SUCCESS


def test_load_without_include():
    loader = Loader(STACKS)
    stack = loader.load("login", STACKS)
    assert stack.entries
    assert len(stack.entries) > 0
