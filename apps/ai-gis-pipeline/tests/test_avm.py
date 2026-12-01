"""Unit tests for self-hosted AVM valuation logic."""

from __future__ import annotations

import pytest

from app.agents.avm import estimate_avm


def test_hug_max_deposit_exact_126_percent() -> None:
    res = estimate_avm(
        region="복대동",
        exclusive_area_sqm=99.45,
        floor=22,
        total_floors=45,
        built_year=2010,
        official_price_krw=440_000_000,
        recent_trade_krw=650_000_000,
    )
    assert res.hug_max_deposit_krw == int(440_000_000 * 1.26)
    assert res.confidence_low_krw < res.estimated_price_krw < res.confidence_high_krw


def test_monotonic_floor_behavior() -> None:
    low_floor = estimate_avm("오창읍", 84.97, floor=2, total_floors=30, built_year=2018, official_price_krw=310_000_000)
    mid_floor = estimate_avm("오창읍", 84.97, floor=15, total_floors=30, built_year=2018, official_price_krw=310_000_000)
    high_floor = estimate_avm("오창읍", 84.97, floor=25, total_floors=30, built_year=2018, official_price_krw=310_000_000)

    assert low_floor.estimated_price_krw < mid_floor.estimated_price_krw
    assert mid_floor.estimated_price_krw < high_floor.estimated_price_krw


def test_monotonic_area_behavior() -> None:
    small = estimate_avm("오창읍", 59.9, floor=10, total_floors=25, built_year=2018, official_price_krw=300_000_000)
    medium = estimate_avm("오창읍", 84.9, floor=10, total_floors=25, built_year=2018, official_price_krw=300_000_000)
    large = estimate_avm("오창읍", 114.9, floor=10, total_floors=25, built_year=2018, official_price_krw=300_000_000)

    assert small.estimated_price_krw < medium.estimated_price_krw < large.estimated_price_krw


def test_monotonic_recent_trade_behavior() -> None:
    lower_trade = estimate_avm(
        "용암동", 59.94, floor=6, total_floors=25, built_year=2016, official_price_krw=250_000_000, recent_trade_krw=300_000_000
    )
    higher_trade = estimate_avm(
        "용암동", 59.94, floor=6, total_floors=25, built_year=2016, official_price_krw=250_000_000, recent_trade_krw=380_000_000
    )
    assert lower_trade.estimated_price_krw < higher_trade.estimated_price_krw


def test_new_build_higher_than_old_build() -> None:
    new_build = estimate_avm("오창읍", 84.0, floor=10, total_floors=20, built_year=2024, official_price_krw=300_000_000, reference_year=2026)
    old_build = estimate_avm("오창읍", 84.0, floor=10, total_floors=20, built_year=2000, official_price_krw=300_000_000, reference_year=2026)
    assert new_build.estimated_price_krw > old_build.estimated_price_krw


def test_recent_trade_narrows_confidence_interval() -> None:
    without_trade = estimate_avm("오창읍", 84.0, floor=10, total_floors=20, built_year=2018, official_price_krw=300_000_000, recent_trade_krw=0)
    with_aligned_trade = estimate_avm(
        "오창읍",
        84.0,
        floor=10,
        total_floors=20,
        built_year=2018,
        official_price_krw=300_000_000,
        recent_trade_krw=without_trade.estimated_price_krw,
    )
    spread_without = (without_trade.confidence_high_krw - without_trade.confidence_low_krw) / without_trade.estimated_price_krw
    spread_with = (with_aligned_trade.confidence_high_krw - with_aligned_trade.confidence_low_krw) / with_aligned_trade.estimated_price_krw
    assert spread_with < spread_without


def test_invalid_floor_raises_value_error() -> None:
    with pytest.raises(ValueError):
        estimate_avm("오창읍", 84.0, floor=21, total_floors=20, built_year=2018, official_price_krw=300_000_000)
