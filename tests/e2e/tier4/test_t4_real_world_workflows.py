"""Tier 4 E2E Tests: Real-World End-to-End User Workflows (Area W1).

5 complete user journeys across Buyer, B2B Licensed Agent, and C2C Property Owner.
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

pytestmark = pytest.mark.tier4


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
    suffix = str(uuid.uuid4().int % 10**9).zfill(9)
    return f"4311425321{suffix}"


def test_workflow_1_cheongju_ochang_jeonse_buyer_journey(
    page: Page, web_url: str, core_client: httpx.Client
) -> None:
    """Workflow 1: Cheongju Ochang Jeonse Buyer — NL search, safety_only, 500m radius, detail & loan sim."""
    lat, lng = _center_coords()

    # Verify Core API NL search + 500m radius with safety_only=true
    nl_resp = core_client.post(
        "/api/v1/search/nl", json={"query": "오창읍 전세 3억 이하 안전한 집"}
    )
    assert nl_resp.status_code == 200
    nl_data = nl_resp.json()
    assert nl_data["parsed"]["deal_type"] == "JEONSE"
    assert nl_data["parsed"]["safety_only"] is True

    rad_resp = core_client.get(
        "/api/v1/listings/radius",
        params={
            "lat": lat,
            "lng": lng,
            "radius_m": 500,
            "deal_type": "JEONSE",
            "safety_only": "true",
        },
    )
    assert rad_resp.status_code == 200
    for item in rad_resp.json().get("listings", []):
        assert item["safety_grade"] != "DANGER"

    # Full UI journey
    page.goto(web_url, wait_until="domcontentloaded")
    search_input = page.locator(
        "header input[type='search'], header input[type='text'], header input[placeholder*='검색']"
    ).first
    expect(search_input).to_be_visible(timeout=15000)
    search_input.fill("오창읍 전세 3억 이하")
    search_input.press("Enter")
    page.wait_for_timeout(700)

    # Open Right Detail Drawer on a listing and verify safety + loan simulator
    card = page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
    ).first
    expect(card).to_be_visible(timeout=10000)
    card.click()

    right_drawer = page.locator(
        "[data-testid='right-detail-drawer'], aside[aria-label*='상세'], #right-detail-drawer"
    ).first
    expect(right_drawer).to_be_visible(timeout=10000)
    expect(
        right_drawer.locator(
            "[data-testid='safety-badge'], :text-matches('(SAFE|CAUTION|안전|주의)')"
        ).first
    ).to_be_visible()

    # Run loan/fee simulator via API matching drawer calculation
    calc_resp = core_client.post(
        "/api/v1/tools/loan-fee-calc",
        json={
            "deal_type": "JEONSE",
            "deposit_krw": 280_000_000,
            "monthly_rent_krw": 0,
            "equity_krw": 80_000_000,
            "annual_rate_pct": 3.4,
            "term_years": 20,
        },
    )
    assert calc_resp.status_code == 200
    assert calc_resp.json()["required_loan_krw"] == 200_000_000


def test_workflow_2_b2b_licensed_agent_co_brokerage_journey(
    core_client: httpx.Client, ai_client: httpx.Client
) -> None:
    """Workflow 2: B2B Agent — compliant AI copy, register listing, 2nd agent co-brokerage cache hit."""
    copy_resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": "오창 호수공원 뷰 아파트",
            "features": ["학군우수", "남향", "즉시입주"],
            "deal_type": "JEONSE",
            "area_sqm": 84.9,
            "deposit_krw": 270_000_000,
        },
    )
    assert copy_resp.status_code == 200
    clean_copy = copy_resp.json()["copy"]

    pnu = _unique_pnu()
    dong_ho = "105동 1502호"
    p1 = make_b2b_payload()
    p1.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "deal_type": "JEONSE",
            "deposit_krw": 270_000_000,
            "description": clean_copy,
            "agency_license_no": "43114-2026-10001",
        }
    )
    r1 = core_client.post("/api/v1/listings", json=p1, headers=role_headers("AGENT"))
    assert r1.status_code == 201
    d1 = r1.json()
    assert d1["cache_hit"] is False

    # Second agent registers co-brokerage on same PNU + dong_ho + deal_type
    p2 = make_b2b_payload()
    p2.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "deal_type": "JEONSE",
            "deposit_krw": 270_000_000,
            "description": clean_copy,
            "agency_license_no": "43114-2026-10002",
        }
    )
    r2 = core_client.post("/api/v1/listings", json=p2, headers=role_headers("AGENT"))
    assert r2.status_code == 201
    d2 = r2.json()
    assert d2["cache_hit"] is True
    assert d2["deduplication_group"] == d1["deduplication_group"]


def test_workflow_3_c2c_owner_lifecycle_and_auto_unsubscribe(
    core_client: httpx.Client,
) -> None:
    """Workflow 3: C2C Owner — register listing, ACTIVE -> RESERVED -> SOLD, registry_unsubscribed=true."""
    pnu = _unique_pnu()
    c2c = make_c2c_payload()
    c2c.update(
        {
            "pnu": pnu,
            "dong_ho": "203동 701호",
            "deal_type": "JEONSE",
            "deposit_krw": 240_000_000,
        }
    )
    create_resp = core_client.post(
        "/api/v1/listings", json=c2c, headers=role_headers("OWNER")
    )
    assert create_resp.status_code == 201, create_resp.text
    listing_id = create_resp.json()["id"]
    assert create_resp.json()["status"] == "ACTIVE"

    # Transition ACTIVE -> RESERVED
    res_resp = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "RESERVED"},
        headers=role_headers("OWNER"),
    )
    assert res_resp.status_code == 200
    assert res_resp.json()["status"] == "RESERVED"
    assert res_resp.json()["registry_unsubscribed"] is False

    # Transition RESERVED -> SOLD -> triggers auto-unsubscribe when 0 active remain
    sold_resp = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "SOLD"},
        headers=role_headers("OWNER"),
    )
    assert sold_resp.status_code == 200
    assert sold_resp.json()["status"] == "SOLD"
    assert sold_resp.json()["registry_unsubscribed"] is True


def test_workflow_4_registry_risk_alert_and_safety_filter_exclusion(
    core_client: httpx.Client, hmac_headers
) -> None:
    """Workflow 4: SAFE Jeonse listing -> HMAC webhook RiskRatio > 0.80 -> DANGER -> excluded from safety_only."""
    pnu = _unique_pnu()
    dong_ho = "302동 1104호"
    lat, lng = _center_coords()

    payload = make_b2b_payload()
    payload.update(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "lat": lat,
            "lng": lng,
            "deal_type": "JEONSE",
            "deposit_krw": 220_000_000,
        }
    )
    c_resp = core_client.post(
        "/api/v1/listings", json=payload, headers=role_headers("AGENT")
    )
    assert c_resp.status_code == 201
    listing_id = c_resp.json()["id"]
    assert c_resp.json()["safety_grade"] == "SAFE"

    # Signed HMAC webhook pushing senior debt high enough for RiskRatio > 0.80
    wh_body = json.dumps(
        {
            "pnu": pnu,
            "dong_ho": dong_ho,
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 450_000_000,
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

    vp_resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**_bbox_params(), "zoom": 14, "safety_only": "true"},
    )
    assert vp_resp.status_code == 200
    visible_ids = [item["id"] for item in vp_resp.json().get("listings", [])]
    assert listing_id not in visible_ids


def test_workflow_5_multimap_satellite_layers_and_empty_recovery(
    page: Page, web_url: str
) -> None:
    """Workflow 5: MapLibre -> Satellite 2px border -> Layers -> KakaoMap -> 평/㎡ -> Empty recovery."""
    page.goto(web_url, wait_until="domcontentloaded")
    page.wait_for_selector("header, [role='banner'], #top-nav", timeout=15000)

    # 1. Toggle 위성이미지 and verify 2px solid #FFFFFF marker border
    sat_btn = page.locator(
        "[data-testid='map-view-satellite'], button:has-text('위성이미지'), button:has-text('위성')"
    ).first
    sat_btn.click()
    page.wait_for_timeout(250)
    marker = page.locator("[data-testid='map-price-marker'], .gis-price-marker").first
    expect(marker).to_be_visible(timeout=10000)
    assert marker.evaluate("el => getComputedStyle(el).borderTopWidth") == "2px"

    # 2. Enable 학군 구역 & 연속지적도 spatial layers
    layer_panel = page.locator(
        "[data-testid='layer-panel-toggle'], button:has-text('레이어')"
    ).first
    if layer_panel.is_visible():
        layer_panel.click()
    for layer in ("학군 구역", "연속지적도"):
        page.locator(f"button:has-text('{layer}'), label:has-text('{layer}')").first.click()

    # 3. Switch to 카카오맵 preserving center/zoom
    map_canvas = page.locator("[data-testid='map-canvas'], #map-canvas").first
    lat_before = map_canvas.get_attribute("data-lat")
    lng_before = map_canvas.get_attribute("data-lng")
    zoom_before = map_canvas.get_attribute("data-zoom")

    page.locator(
        "[data-testid='map-provider-카카오맵'], button:has-text('카카오맵'), button:has-text('카카오')"
    ).first.click()
    page.wait_for_timeout(250)
    if lat_before and lng_before and zoom_before:
        assert map_canvas.get_attribute("data-lat") == lat_before
        assert map_canvas.get_attribute("data-lng") == lng_before
        assert map_canvas.get_attribute("data-zoom") == zoom_before

    # 4. Toggle 평 <-> ㎡
    page.locator(
        "[data-testid='unit-toggle-btn'], button:has-text('평 기준'), button:has-text('㎡ 기준'), button:has-text('평 ↔ ㎡')"
    ).first.click()

    # 5. Trigger zero-result filter and recover via [필터 초기화]
    search_input = page.locator(
        "header input[type='search'], header input[type='text'], header input[placeholder*='검색']"
    ).first
    search_input.fill("존재하지않는초저가매물 1만원 이하")
    search_input.press("Enter")
    page.wait_for_timeout(600)
    expect(page.locator("text=조건에 맞는 매물이 없습니다").first).to_be_visible(
        timeout=10000
    )

    page.locator("button:has-text('필터 초기화')").first.click()
    page.wait_for_timeout(600)
    expect(
        page.locator(
            "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
        ).first
    ).to_be_visible(timeout=10000)
