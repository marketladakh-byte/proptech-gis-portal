"""Personalized budget-aware, safety-first, and distance-weighted listing ranking."""

from __future__ import annotations

from typing import Any

from app.gis.spatial import haversine_distance_m

_SAFETY_SCORES: dict[str, float] = {
    "SAFE": 50.0,
    "CAUTION": 28.0,
    "DANGER": 0.0,
}


def score_listing(
    listing: dict[str, Any],
    user_budget_krw: int = 0,
    center_lat: float | None = None,
    center_lng: float | None = None,
) -> float:
    """Compute composite ranking score (0..100) for a property listing."""
    safety_grade = str(listing.get("safety_grade", "CAUTION")).upper()
    safety_score = _SAFETY_SCORES.get(safety_grade, 20.0)

    # Budget fit (up to 25 pts)
    deposit_krw = int(listing.get("deposit_krw", 0) or 0)
    if user_budget_krw > 0 and deposit_krw > 0:
        if deposit_krw <= user_budget_krw:
            budget_score = 25.0
        else:
            over_ratio = (deposit_krw - user_budget_krw) / user_budget_krw
            budget_score = max(0.0, 25.0 * (1.0 - min(1.0, over_ratio * 2.0)))
    else:
        budget_score = 15.0

    # HUG coverage bonus (up to 15 pts)
    hug_eligible = bool(listing.get("hug_eligible", False))
    hug_max = int(listing.get("hug_max_deposit_krw", 0) or 0)
    if hug_eligible and (hug_max == 0 or deposit_krw <= hug_max):
        hug_score = 15.0
    elif hug_eligible:
        hug_score = 8.0
    else:
        hug_score = 0.0

    # Distance score (up to 10 pts; 0m -> 10 pts, >= 5000m -> 0 pts)
    if (
        center_lat is not None
        and center_lng is not None
        and listing.get("lat") is not None
        and listing.get("lng") is not None
    ):
        dist_m = haversine_distance_m(
            center_lat,
            center_lng,
            float(listing["lat"]),
            float(listing["lng"]),
        )
        distance_score = max(0.0, 10.0 * (1.0 - min(1.0, dist_m / 5000.0)))
    else:
        distance_score = 5.0

    return round(safety_score + budget_score + hug_score + distance_score, 4)


def rank_listings(
    listings: list[dict[str, Any]],
    user_budget_krw: int = 0,
    center_lat: float | None = None,
    center_lng: float | None = None,
) -> list[dict[str, Any]]:
    """Return a new list of listings annotated with `rank_score` and sorted descending."""
    scored: list[dict[str, Any]] = []
    for item in listings:
        enriched = dict(item)
        enriched["rank_score"] = score_listing(
            item,
            user_budget_krw=user_budget_krw,
            center_lat=center_lat,
            center_lng=center_lng,
        )
        scored.append(enriched)

    scored.sort(key=lambda x: x["rank_score"], reverse=True)
    return scored
