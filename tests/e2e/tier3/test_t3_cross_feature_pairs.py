"""Tier 3 E2E Tests: Cross-Feature Pairwise Combinations (Area X1).

Tests state & data flow across 2-4 features (Web UI <-> Go Core API <-> Python AI/GIS).
"""

import json
import uuid
import httpx
import pytest
from playwright.sync_api import Page, expect

from helpers.seed_data import (
    CHEONGJU_BBOX,
    OCHANG_CENTER,
    make_b2b_payload,
    make_c2c_payload,
    role_headers,
)

pytestmark = pytest.mark.tier3


def _center_coords() -> tuple[float, float]:
    if isinstance(OCHANG_CENTER, dict):
        return float(OCHANG_CENTER["lat"]), float(OCHANG_CENTER["lng"])
    return float(OCHANG_CENTER[0]), float(OCHANG_CENTER[1])


def _bbox_params() -> dict[str, float]:
    if isinstance(CHEONGJU_BBOX, dict):
        return {
            "sw_lat": float(CHEONGJU_BBOX["sw_lat"]),
            "sw_lng": float(CHEONGJU_BBOX["sw_lng"]),
            "ne_lat": float(CHEONGJU_BBOX["ne_lat"]),
            "ne_lng": float(CHEONGJU_BBOX["ne_lng"]),
        }
    return {
        "sw_lat": float(CHEONGJU_BBOX[0]),
        "sw_lng": float(CHEONGJU_BBOX[1]),
        "ne_lat": float(CHEONGJU_BBOX[2]),
        "ne_lng": float(CHEONGJU_BBOX[3]),
    }


def _unique_pnu() -> str:
    # 19-char PNU (Cheongju Cheongwon-gu Ochang-eup prefix 4311425321 + 9 digits)
    suffix = str(uuid.uuid4().int % 10**9).zfill(9)
    return f"4311425321{suffix}"


def test_nl_search_to_core_spatial_and_ui_drawer_update(
    page: Page, web_url: str, core_client: httpx.Client
) -> None:
    """NL Search ('오창읍 전세 3억 이하') -> Core API spatial results -> UI map & Left Drawer update."""
    query = "오창읍 전세 3억 이하"
    api_resp = core_client.post("/api/v1/search/nl", json={"query": query})
    assert api_resp.status_code == 200
    data = api_resp.json()
    assert data["parsed"]["deal_type"] == "JEONSE"
    assert data["parsed"]["max_deposit_krw"] <= 300_000_000

    page.goto(web_url, wait_until="domcontentloaded")
    search_input = page.locator(
        "header input[type='search'], header input[type='text'], header input[placeholder*='검색']"
    ).first
    expect(search_input).to_be_visible(timeout=15000)
    search_input.fill(query)
    search_input.press("Enter")
    page.wait_for_timeout(800)

    left_drawer = page.locator(
        "[data-testid='left-listing-drawer'], aside[aria-label*='매물'], #left-listing-drawer"
    ).first
    expect(left_drawer).to_be_visible()
    drawer_text = left_drawer.inner_text()
    if data["results"]:
        assert "전세" in drawer_text


def test_viewport_to_radius_filter_to_detail_drawer_and_unit_toggle(
    page: Page, web_url: str
) -> None:
    """Map viewport -> 500m radius filter -> Right Detail Drawer -> 평 <-> ㎡ unit toggle."""
    page.goto(web_url, wait_until="domcontentloaded")
    page.wait_for_selector("header, [role='banner'], #top-nav", timeout=15000)

    # Activate 500m radius filter
    radius_btn = page.locator(
        "[data-testid='radius-filter-btn'], button:has-text('반경 500m'), button:has-text('500m')"
    ).first
    expect(radius_btn).to_be_visible()
    radius_btn.click()

    map_canvas = page.locator("[data-testid='map-canvas'], #map-canvas").first
    box = map_canvas.bounding_box()
    assert box is not None
    page.mouse.click(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)
    expect(page.locator("text=반경 내 매물").first).to_be_visible(timeout=10000)

    # Open Right Detail Drawer from filtered list
    card = page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
    ).first
    expect(card).to_be_visible(timeout=10000)
    card.click()

    right_drawer = page.locator(
        "[data-testid='right-detail-drawer'], aside[aria-label*='상세'], #right-detail-drawer"
    ).first
    expect(right_drawer).to_be_visible(timeout=10000)
    before_detail = right_drawer.inner_text()

    toggle_btn = page.locator(
        "[data-testid='unit-toggle-btn'], button:has-text('평 기준'), button:has-text('㎡ 기준'), button:has-text('평 ↔ ㎡')"
    ).first
    toggle_btn.click()
    page.wait_for_timeout(200)
    after_detail = right_drawer.inner_text()
    assert before_detail != after_detail


def test_b2b_listing_create_24h_pnu_cache_hit_and_deduplication(
    core_client: httpx.Client,
) -> None:
    """B2B listing create -> 24h PNU Redis cache hit on second agency -> grouped/deduplicated view."""
    pnu = _unique_pnu()
    dong_ho = "101동 1201호"

    p1 = make_b2b_payload()
    p1.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "deal_type": "JEONSE",
            "deposit_krw": 250_000_000,
            "agency_license_no": "43114-2026-00001",
        }
    )
    r1 = core_client.post("/api/v1/listings", json=p1, headers=role_headers("AGENT"))
    assert r1.status_code == 201, r1.text
    d1 = r1.json()
    assert d1["cache_hit"] is False

    p2 = make_b2b_payload()
    p2.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "deal_type": "JEONSE",
            "deposit_krw": 250_000_000,
            "agency_license_no": "43114-2026-00002",
        }
    )
    r2 = core_client.post("/api/v1/listings", json=p2, headers=role_headers("AGENT"))
    assert r2.status_code == 201, r2.text
    d2 = r2.json()
    assert d2["cache_hit"] is True
    assert d2["unit_id"] == d1["unit_id"]
    assert d2["deduplication_group"] == d1["deduplication_group"]


def test_b2b_listing_hmac_webhook_downgrades_to_danger_and_excluded_by_safety_only(
    core_client: httpx.Client, hmac_headers
) -> None:
    """B2B listing -> HMAC registry-change (seizure) -> DANGER -> safety_only=true excludes it."""
    pnu = _unique_pnu()
    dong_ho = "102동 502호"
    lat, lng = _center_coords()

    payload = make_b2b_payload()
    payload.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "lat": lat,
            "lng": lng,
            "deal_type": "JEONSE",
            "deposit_krw": 200_000_000,
        }
    )
    create_resp = core_client.post(
        "/api/v1/listings", json=payload, headers=role_headers("AGENT")
    )
    assert create_resp.status_code == 201, create_resp.text
    listing_id = create_resp.json()["id"]

    # Send signed HMAC webhook introducing seizure/trust
    wh_body = json.dumps(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "change_type": "SEIZURE_ADDED",
            "new_senior_debt_krw": 150_000_000,
            "has_seizure_or_trust": True,
        }
    ).encode("utf-8")
    wh_resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=wh_body,
        headers={"Content-Type": "application/json", **hmac_headers(wh_body)},
    )
    assert wh_resp.status_code == 200, wh_resp.text
    wh_data = wh_resp.json()
    assert wh_data["new_safety_grade"] == "DANGER"
    assert wh_data["alert_emitted"] is True

    # Confirm listing detail shows DANGER
    detail_resp = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail_resp.status_code == 200
    assert detail_resp.json()["listing"]["safety_grade"] == "DANGER"

    # Confirm safety_only=true viewport excludes it
    vp_params = {**_bbox_params(), "zoom": 14, "safety_only": "true"}
    vp_resp = core_client.get("/api/v1/listings/viewport", params=vp_params)
    assert vp_resp.status_code == 200
    ids = [item["id"] for item in vp_resp.json().get("listings", [])]
    assert listing_id not in ids


def test_avm_estimate_and_safety_risk_ratio_consistency(
    core_client: httpx.Client, ai_client: httpx.Client, hmac_headers
) -> None:
    """AVM estimate -> Safety Traffic Light RiskRatio consistency (SAFE vs DANGER)."""
    avm_req = {
        "region": "청주시 청원구 오창읍",
        "exclusive_area_sqm": 84.5,
        "floor": 10,
        "total_floors": 20,
        "built_year": 2018,
        "official_price_krw": 300_000_000,
        "recent_trade_krw": 400_000_000,
    }
    avm_resp = ai_client.post("/api/v1/ai/avm/estimate", json=avm_req)
    assert avm_resp.status_code == 200, avm_resp.text
    avm = avm_resp.json()
    est_price = avm["estimated_price_krw"]
    assert est_price > 0
    assert avm["hug_max_deposit_krw"] > 0

    # Create safe listing well below 0.70 * est_price
    pnu = _unique_pnu()
    dong_ho = "201동 803호"
    safe_deposit = int(est_price * 0.50)
    payload = make_b2b_payload()
    payload.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "deal_type": "JEONSE",
            "deposit_krw": safe_deposit,
            "exclusive_area_sqm": 84.5,
        }
    )
    c_resp = core_client.post(
        "/api/v1/listings", json=payload, headers=role_headers("AGENT")
    )
    assert c_resp.status_code == 201, c_resp.text
    listing_id = c_resp.json()["id"]

    # Push senior debt via webhook so RiskRatio > 0.80 -> DANGER
    high_debt = int(est_price * 0.40)  # (0.50 + 0.40) = 0.90 > 0.80
    wh_body = json.dumps(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": high_debt,
            "has_seizure_or_trust": False,
        }
    ).encode("utf-8")
    wh_resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=wh_body,
        headers={"Content-Type": "application/json", **hmac_headers(wh_body)},
    )
    assert wh_resp.status_code == 200
    assert wh_resp.json()["new_safety_grade"] == "DANGER"

    detail = core_client.get(f"/api/v1/listings/{listing_id}").json()
    assert detail["safety_report"]["safety_grade"] == "DANGER"


def test_b2b_copywriter_prohibited_term_filtering_to_listing_detail(
    core_client: httpx.Client, ai_client: httpx.Client
) -> None:
    """B2B GenerateB2BCopy strips prohibited terms -> POST /listings -> GET /listings/{id}."""
    copy_req = {
        "title": "오창 센트럴파크 84㎡",
        "features": ["남향", "학세권", "신축급"],
        "deal_type": "JEONSE",
        "area_sqm": 84.5,
        "deposit_krw": 260_000_000,
    }
    copy_resp = ai_client.post("/api/v1/ai/b2b/copy", json=copy_req)
    assert copy_resp.status_code == 200, copy_resp.text
    copy_data = copy_resp.json()
    clean_copy = copy_data["copy"]
    assert len(clean_copy) > 0
    for forbidden in ("무조건", "100% 안전", "확정수익", "최고급 럭셔리"):
        assert forbidden not in clean_copy

    payload = make_b2b_payload()
    payload.update(
        {
            "pnu": _unique_pnu(),
            "dong_ho": "301동 401호",
            "description": clean_copy,
        }
    )
    create_resp = core_client.post(
        "/api/v1/listings", json=payload, headers=role_headers("AGENT")
    )
    assert create_resp.status_code == 201
    listing_id = create_resp.json()["id"]

    detail_resp = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail_resp.status_code == 200
    assert detail_resp.json()["listing"]["id"] == listing_id


def test_loan_fee_simulator_api_and_right_drawer_ui_consistency(
    page: Page, web_url: str, core_client: httpx.Client
) -> None:
    """Loan/Fee Simulator API (/api/v1/tools/loan-fee-calc) <-> Right Detail Drawer UI."""
    calc_req = {
        "deal_type": "JEONSE",
        "deposit_krw": 300_000_000,
        "monthly_rent_krw": 0,
        "equity_krw": 100_000_000,
        "annual_rate_pct": 3.5,
        "term_years": 20,
    }
    api_resp = core_client.post("/api/v1/tools/loan-fee-calc", json=calc_req)
    assert api_resp.status_code == 200, api_resp.text
    calc_data = api_resp.json()
    assert calc_data["required_loan_krw"] == 200_000_000
    assert calc_data["brokerage_fee_krw"] > 0

    page.goto(web_url, wait_until="domcontentloaded")
    card = page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
    ).first
    expect(card).to_be_visible(timeout=15000)
    card.click()

    right_drawer = page.locator(
        "[data-testid='right-detail-drawer'], aside[aria-label*='상세'], #right-detail-drawer"
    ).first
    expect(right_drawer).to_be_visible(timeout=10000)
    drawer_text = right_drawer.inner_text()
    assert any(k in drawer_text for k in ("대출", "중개보수", "월 이자", "원리금"))


def test_role_switcher_rbac_api_and_ui_access(
    page: Page, web_url: str, core_client: httpx.Client
) -> None:
    """Role Switcher (BUYER -> AGENT -> OWNER) <-> RBAC API enforcement & UI CRM access."""
    # API RBAC check: BUYER cannot create listings
    b2b = make_b2b_payload()
    b2b["pnu"] = _unique_pnu()
    buyer_resp = core_client.post(
        "/api/v1/listings", json=b2b, headers=role_headers("BUYER")
    )
    assert buyer_resp.status_code == 403

    # OWNER cannot create B2B_AGENT listing
    owner_b2b_resp = core_client.post(
        "/api/v1/listings", json=b2b, headers=role_headers("OWNER")
    )
    assert owner_b2b_resp.status_code == 403

    # AGENT can create B2B_AGENT listing
    agent_resp = core_client.post(
        "/api/v1/listings", json=b2b, headers=role_headers("AGENT")
    )
    assert agent_resp.status_code == 201

    # OWNER can create C2C_OWNER listing
    c2c = make_c2c_payload()
    c2c["pnu"] = _unique_pnu()
    owner_c2c_resp = core_client.post(
        "/api/v1/listings", json=c2c, headers=role_headers("OWNER")
    )
    assert owner_c2c_resp.status_code == 201

    # UI Role Switcher check
    page.goto(web_url, wait_until="domcontentloaded")
    role_switcher = page.locator(
        "[data-testid='role-switcher'], select[aria-label*='역할']"
    ).first
    expect(role_switcher).to_be_visible(timeout=15000)
