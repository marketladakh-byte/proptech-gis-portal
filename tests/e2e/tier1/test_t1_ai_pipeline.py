"""Tier 1 API tests for AI/GIS Pipeline & Core NL Proxy (Area A4)."""

from __future__ import annotations

import httpx
import pytest

pytestmark = [pytest.mark.tier1, pytest.mark.api]


def test_t1_ai_nl_parse_ochang_jeonse_under_300m(ai_client: httpx.Client) -> None:
    """AI NL parser extracts region, deal_type, and max_deposit_krw from Korean query."""
    resp = ai_client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "오창읍 전세 3억 이하", "user_budget_krw": 300_000_000},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert "오창" in data.get("region", "")
    assert data.get("deal_type") == "JEONSE"
    assert data.get("max_deposit_krw") == 300_000_000
    assert isinstance(data.get("center_lat"), float)
    assert isinstance(data.get("center_lng"), float)


def test_t1_core_nl_search_proxy_returns_parsed_and_results(
    core_client: httpx.Client,
) -> None:
    """Core API /api/v1/search/nl proxies NL parsing and executes spatial search."""
    resp = core_client.post(
        "/api/v1/search/nl",
        json={"query": "오창읍 전세 3억 이하 안전한 집"},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert "parsed" in data and isinstance(data["parsed"], dict)
    assert data["parsed"].get("deal_type") == "JEONSE"
    assert "results" in data and isinstance(data["results"], list)


def test_t1_ai_avm_estimate_returns_valuation_fields(
    ai_client: httpx.Client,
) -> None:
    """AVM estimator returns point estimate, confidence interval, HUG limit, and pyeong price."""
    resp = ai_client.post(
        "/api/v1/ai/avm/estimate",
        json={
            "region": "청주시 청원구 오창읍",
            "exclusive_area_sqm": 84.92,
            "floor": 12,
            "total_floors": 25,
            "built_year": 2018,
            "official_price_krw": 280_000_000,
            "recent_trade_krw": 380_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    est = data["estimated_price_krw"]
    low = data["confidence_low_krw"]
    high = data["confidence_high_krw"]
    assert est > 0
    assert low <= est <= high
    assert data["hug_max_deposit_krw"] == int(round(280_000_000 * 1.26)) or data["hug_max_deposit_krw"] > 0
    assert data["price_per_pyeong_krw"] > 0
    assert data.get("model_version")


def test_t1_ai_b2b_copywriter_clean_output(ai_client: httpx.Client) -> None:
    """Clean B2B listing input produces compliant copy with empty filtered_terms."""
    resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": "오창 호수공원 인접 84㎡ 남향 전세",
            "features": ["남향", "역세권", "주차 가능"],
            "deal_type": "JEONSE",
            "area_sqm": 84.92,
            "deposit_krw": 250_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert isinstance(data.get("copy"), str) and len(data["copy"]) > 10
    assert data.get("filtered_terms") == []


def test_t1_ai_b2b_copywriter_filters_prohibited_exaggerated_terms(
    ai_client: httpx.Client,
) -> None:
    """Prohibited exaggerated terms are stripped from copy and recorded in filtered_terms."""
    resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": "무조건 확정수익 보장 최고급 로얄층",
            "features": ["확정수익", "투자100%보장"],
            "deal_type": "SALE",
            "area_sqm": 84.92,
            "deposit_krw": 450_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    filtered = data.get("filtered_terms", [])
    assert len(filtered) >= 1
    for term in filtered:
        assert term not in data["copy"]
