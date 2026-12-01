"""Tier 2 boundary & negative tests for AI/GIS Pipeline (Area A4)."""

from __future__ import annotations

import httpx
import pytest

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def test_t2_ai_empty_nl_query_returns_400_or_422(ai_client: httpx.Client) -> None:
    """Empty NL query string is rejected with 400 or 422."""
    resp = ai_client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "", "user_budget_krw": 300_000_000},
    )
    assert resp.status_code in (400, 422), resp.text


@pytest.mark.parametrize("bad_area", [0, -15.5])
def test_t2_ai_avm_zero_or_negative_area_returns_400_or_422(
    ai_client: httpx.Client,
    bad_area: float,
) -> None:
    """AVM estimate with zero or negative exclusive_area_sqm returns 400 or 422."""
    resp = ai_client.post(
        "/api/v1/ai/avm/estimate",
        json={
            "region": "청주시 청원구 오창읍",
            "exclusive_area_sqm": bad_area,
            "floor": 5,
            "total_floors": 15,
            "built_year": 2020,
            "official_price_krw": 250_000_000,
            "recent_trade_krw": 320_000_000,
        },
    )
    assert resp.status_code in (400, 422), resp.text


def test_t2_ai_b2b_copy_filters_multiple_prohibited_terms(
    ai_client: httpx.Client,
) -> None:
    """Multiple prohibited exaggerated terms are all removed and listed in filtered_terms."""
    prohibited = ["최고급", "확정수익", "무조건", "100%보장"]
    resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": "최고급 확정수익 무조건 100%보장 아파트",
            "features": prohibited + ["남향"],
            "deal_type": "SALE",
            "area_sqm": 84.92,
            "deposit_krw": 400_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    filtered = data.get("filtered_terms", [])
    assert len(filtered) >= 3
    for term in prohibited:
        assert term not in data["copy"]


def test_t2_ai_nl_parse_extreme_zero_budget(ai_client: httpx.Client) -> None:
    """user_budget_krw=0 is handled deterministically without server error."""
    resp = ai_client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "청주시 매매", "user_budget_krw": 0},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data.get("deal_type") == "SALE"
    assert data.get("max_deposit_krw", 0) >= 0


def test_t2_ai_nl_parse_unrecognized_region_fallback(ai_client: httpx.Client) -> None:
    """Unrecognized region falls back safely with valid coordinates and no 500 error."""
    resp = ai_client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "아틀란티스심해구 전세 2억 이하", "user_budget_krw": 200_000_000},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data.get("deal_type") == "JEONSE"
    assert isinstance(data.get("center_lat"), float)
    assert isinstance(data.get("center_lng"), float)
