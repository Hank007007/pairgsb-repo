import pytest

from typethaw.budget import Budget
from typethaw.errors import LimitExceeded


def test_enter_and_leave_track_depth():
    budget = Budget(max_depth=4)
    budget.enter()
    assert budget.depth == 1
    budget.enter()
    assert budget.depth == 2
    budget.leave()
    assert budget.depth == 1
    budget.leave()
    assert budget.depth == 0


def test_depth_limit_exceeded_on_enter():
    budget = Budget(max_depth=2)
    budget.enter()
    budget.enter()
    with pytest.raises(LimitExceeded):
        budget.enter()


def test_element_counting():
    budget = Budget(max_elements=3)
    for _ in range(3):
        budget.count_element()
    assert budget.elements == 3
    with pytest.raises(LimitExceeded):
        budget.count_element()


def test_decompress_ratio_within_limit():
    Budget(max_decompress_ratio=10).check_decompress_ratio(10, 100)


def test_decompress_ratio_over_limit():
    with pytest.raises(LimitExceeded):
        Budget(max_decompress_ratio=10).check_decompress_ratio(10, 101)


def test_empty_compressed_block_with_output_is_rejected():
    with pytest.raises(LimitExceeded):
        Budget().check_decompress_ratio(0, 1)


def test_negative_sizes_are_rejected():
    with pytest.raises(ValueError):
        Budget().check_decompress_ratio(-1, 0)


def test_invalid_limits_are_rejected():
    with pytest.raises(ValueError):
        Budget(max_decompress_ratio=0)
    with pytest.raises(ValueError):
        Budget(max_depth=-1)
