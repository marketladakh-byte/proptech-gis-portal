"""Self-hosted Automated Valuation Model (AVM) with hedonic, spatial, floor, age, and recent-trade blending."""

from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone

from app.etl.normalizer import PYEONG_TO_SQM

MODEL_VERSION = "avm-hedonic-v1.0"

# Regional market-to-official realization multiplier and fallback base KRW per sqm
_REGIONAL_PARAMS: list[tuple[tuple[str, ...], float, int]] = [
    (("오창읍", "오창", "청원구"), 1.42, 4_200_000),
    (("복대동", "복대", "흥덕구"), 1.44, 5_100_000),
    (("용암동", "용암", "상당구"), 1.35, 3_900_000),
    (("산남동", "산남", "서원구"), 1.33, 3_800_000),
    (("청주시", "청주"), 1.38, 4_100_000),
    (("강남구", "강남", "서초구", "서초", "송파구", "송파"), 1.52, 24_000_000),
    (("분당구", "분당", "판교"), 1.48, 15_000_000),
    (("마포구", "마포", "서울"), 1.45, 14_000_000),
    (("세종", "대전", "수원"), 1.38, 6_000_000),
]

_DEFAULT_MULTIPLIER = 1.35
_DEFAULT_BASE_PER_SQM = 4_000_000


@dataclass(frozen=True, slots=True)
class AVMResult:
    estimated_price_krw: int
    confidence_low_krw: int
    confidence_high_krw: int
    hug_max_deposit_krw: int
    price_per_pyeong_krw: int
    model_version: str


def _get_regional_params(region: str) -> tuple[float, int]:
    normalized = region.strip()
    for keywords, mult, base_per_sqm in _REGIONAL_PARAMS:
        if any(kw in normalized for kw in keywords):
            return mult, base_per_sqm
    return _DEFAULT_MULTIPLIER, _DEFAULT_BASE_PER_SQM


def _compute_floor_factor(floor: int, total_floors: int) -> float:
    """Monotonically non-decreasing floor adjustment based on vertical ratio."""
    ratio = max(0.0, min(1.0, floor / max(1, total_floors)))
    # 1st floor / low floor (~0.94) up to royal/high floor (~1.03)
    return 0.93 + 0.10 * min(ratio, 0.85) + (0.015 if ratio > 0.85 else 0.0)


def _compute_age_factor(built_year: int, reference_year: int | None = None) -> float:
    """Building age depreciation curve with new-build premium and reconstruction floor."""
    current_year = reference_year or datetime.now(timezone.utc).year
    age = max(0, current_year - built_year)
    if age <= 3:
        return 1.08 - 0.015 * age
    if age <= 25:
        return max(0.88, 1.035 - 0.006 * (age - 3))
    return max(0.86, 0.903 - 0.002 * (age - 25))


def _compute_area_factor(exclusive_area_sqm: float) -> float:
    """Area scale factor centered at 84 sqm, strictly increasing with area."""
    return 0.90 + 0.10 * (exclusive_area_sqm / 84.0)


def estimate_avm(
    region: str,
    exclusive_area_sqm: float,
    floor: int,
    total_floors: int,
    built_year: int,
    official_price_krw: int,
    recent_trade_krw: int = 0,
    reference_year: int | None = None,
) -> AVMResult:
    """Compute hedonic + spatial/floor/age + recent-trade blended AVM valuation."""
    if exclusive_area_sqm <= 0:
        raise ValueError("exclusive_area_sqm must be > 0")
    if total_floors < 1:
        raise ValueError("total_floors must be >= 1")
    if floor < 1 or floor > total_floors:
        raise ValueError("floor must be between 1 and total_floors")
    if official_price_krw < 0 or recent_trade_krw < 0:
        raise ValueError("price inputs must be >= 0")

    region_mult, base_per_sqm = _get_regional_params(region)
    floor_factor = _compute_floor_factor(floor, total_floors)
    age_factor = _compute_age_factor(built_year, reference_year=reference_year)
    area_factor = _compute_area_factor(exclusive_area_sqm)

    hedonic_price: float | None = None
    if official_price_krw > 0:
        hedonic_price = (
            official_price_krw * region_mult * floor_factor * age_factor * area_factor
        )

    if hedonic_price is not None and recent_trade_krw > 0:
        estimated_float = 0.40 * hedonic_price + 0.60 * recent_trade_krw
        divergence = abs(hedonic_price - recent_trade_krw) / max(estimated_float, 1.0)
        spread = min(0.15, 0.045 + 0.25 * divergence)
    elif hedonic_price is not None:
        estimated_float = hedonic_price
        spread = 0.10
    elif recent_trade_krw > 0:
        estimated_float = recent_trade_krw * (0.96 + 0.04 * floor_factor)
        spread = 0.06
    else:
        estimated_float = base_per_sqm * exclusive_area_sqm * floor_factor * age_factor
        spread = 0.14

    estimated_price_krw = max(100, int(round(estimated_float)))
    confidence_low_krw = min(
        estimated_price_krw - 1,
        max(1, int(round(estimated_price_krw * (1.0 - spread)))),
    )
    confidence_high_krw = max(
        estimated_price_krw + 1,
        int(round(estimated_price_krw * (1.0 + spread))),
    )

    hug_max_deposit_krw = int(official_price_krw * 1.26)
    pyeong = exclusive_area_sqm / PYEONG_TO_SQM
    price_per_pyeong_krw = int(estimated_price_krw / pyeong)

    return AVMResult(
        estimated_price_krw=estimated_price_krw,
        confidence_low_krw=confidence_low_krw,
        confidence_high_krw=confidence_high_krw,
        hug_max_deposit_krw=hug_max_deposit_krw,
        price_per_pyeong_krw=price_per_pyeong_krw,
        model_version=MODEL_VERSION,
    )
