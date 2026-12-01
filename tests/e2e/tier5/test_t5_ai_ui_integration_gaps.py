"""Tier 5 Adversarial White-Box & Integration Gap Tests (AI/GIS, Web UI, Core Proxy).

Opaque-box HTTP + Playwright tests targeting edge cases, security/XSS,
B2B copywriter evasions, AVM boundaries, and Web UI state/error-handling gaps.
"""

from __future__ import annotations

import uuid

import httpx
import pytest
from playwright.sync_api import Page

from helpers.api_client import role_headers
from helpers.seed_data import VALID_PNU_OCHANG, make_b2b_payload


# ---------------------------------------------------------------------------
# 1. AI/GIS Pipeline: B2B Copywriter Evasion & Edge Cases
# ---------------------------------------------------------------------------


@pytest.mark.api
@pytest.mark.parametrize(
    "evasive_title,expected_forbidden",
    [
        ("청주 오창 100%  안전 아파트", "100% 안전"),
        ("원금\t보장 오창 오피스텔", "원금 보장"),
        ("최고  수익  보장 상가", "최고 수익 보장"),
        ("시세차익   보장 급매", "시세차익 보장"),
    ],
)
def test_t5_b2b_copywriter_whitespace_evasion_blocked(
    ai_client: httpx.Client,
    evasive_title: str,
    expected_forbidden: str,
) -> None:
    """Adversarial: multi-space/tab evasion must not bypass prohibited-term filtering."""
    resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": evasive_title,
            "features": ["남향", "역세권"],
            "deal_type": "JEONSE",
            "area_sqm": 84.9,
            "deposit_krw": 250_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    body = resp.json()
    assert expected_forbidden not in body["copy"], (
        f"Prohibited phrase '{expected_forbidden}' leaked into copy via whitespace evasion: {body['copy']}"
    )
    assert len(body["filtered_terms"]) >= 1, (
        f"Expected filtered_terms to record evasion of '{expected_forbidden}', got {body['filtered_terms']}"
    )


@pytest.mark.api
def test_t5_b2b_copywriter_all_prohibited_title_falls_back_cleanly(
    ai_client: httpx.Client,
) -> None:
    """When title consists solely of prohibited terms, headline falls back cleanly."""
    resp = ai_client.post(
        "/api/v1/ai/b2b/copy",
        json={
            "title": "무조건 초특급 독점",
            "features": ["무조건", "절대"],
            "deal_type": "SALE",
            "area_sqm": 59.9,
            "deposit_krw": 350_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    body = resp.json()
    assert "[매매] 매매 추천 매물" in body["copy"]
    assert "주요 특징" not in body["copy"]
    for term in ("무조건", "초특급", "독점", "절대"):
        assert term not in body["copy"]
        assert term in body["filtered_terms"]


# ---------------------------------------------------------------------------
# 2. AI/GIS Pipeline: NL Parser Edge Cases & Core API Proxy Error Propagation
# ---------------------------------------------------------------------------


@pytest.mark.api
def test_t5_nl_parser_xss_and_conflicting_deal_types(ai_client: httpx.Client) -> None:
    """NL parser handles XSS payloads safely and resolves conflicting deal types deterministically."""
    resp = ai_client.post(
        "/api/v1/ai/nl-parse",
        json={
            "query": "<script>alert(1)</script> 오창읍 반전세 전세 매매 3억 5천",
            "user_budget_krw": 100_000_000,
        },
    )
    assert resp.status_code == 200, resp.text
    body = resp.json()
    assert body["region"] == "오창읍"
    assert body["deal_type"] == "MONTHLY"
    assert body["max_deposit_krw"] == 350_000_000


@pytest.mark.api
def test_t5_core_nl_search_whitespace_only_returns_400(
    core_client: httpx.Client,
) -> None:
    """Core API NL search proxy must reject blank/whitespace-only query with 400."""
    resp = core_client.post(
        "/api/v1/search/nl",
        json={"query": "   \t\n  ", "user_budget_krw": 0},
    )
    assert resp.status_code == 400, f"Expected 400 for blank query, got {resp.status_code}: {resp.text}"


# ---------------------------------------------------------------------------
# 3. AI/GIS Pipeline: AVM Extreme & Boundary Inputs
# ---------------------------------------------------------------------------


@pytest.mark.api
def test_t5_avm_extreme_and_zero_price_boundaries(ai_client: httpx.Client) -> None:
    """AVM handles zero official/trade prices, tiny area, and rejects out-of-range inputs with 400."""
    # 1) Zero official_price_krw & zero recent_trade_krw -> regional fallback
    resp_zero = ai_client.post(
        "/api/v1/ai/avm/estimate",
        json={
            "region": "오창읍",
            "exclusive_area_sqm": 84.0,
            "floor": 10,
            "total_floors": 20,
            "built_year": 2020,
            "official_price_krw": 0,
            "recent_trade_krw": 0,
        },
    )
    assert resp_zero.status_code == 200, resp_zero.text
    d0 = resp_zero.json()
    assert d0["estimated_price_krw"] > 0
    assert d0["hug_max_deposit_krw"] == 0
    assert d0["confidence_low_krw"] < d0["estimated_price_krw"] < d0["confidence_high_krw"]

    # 2) Tiny area + tiny official price -> floor clamp at 100 KRW with valid bounds
    resp_tiny = ai_client.post(
        "/api/v1/ai/avm/estimate",
        json={
            "region": "청주시",
            "exclusive_area_sqm": 0.01,
            "floor": 1,
            "total_floors": 1,
            "built_year": 1900,
            "official_price_krw": 1,
            "recent_trade_krw": 0,
        },
    )
    assert resp_tiny.status_code == 200, resp_tiny.text
    dt = resp_tiny.json()
    assert dt["estimated_price_krw"] >= 100
    assert dt["confidence_low_krw"] < dt["estimated_price_krw"] < dt["confidence_high_krw"]

    # 3) Invalid built_year (1899) and floor > total_floors -> 400
    for bad_payload in (
        {
            "region": "오창읍",
            "exclusive_area_sqm": 84.0,
            "floor": 1,
            "total_floors": 10,
            "built_year": 1899,
            "official_price_krw": 200_000_000,
            "recent_trade_krw": 0,
        },
        {
            "region": "오창읍",
            "exclusive_area_sqm": 84.0,
            "floor": 15,
            "total_floors": 10,
            "built_year": 2020,
            "official_price_krw": 200_000_000,
            "recent_trade_krw": 0,
        },
    ):
        bad_resp = ai_client.post("/api/v1/ai/avm/estimate", json=bad_payload)
        assert bad_resp.status_code == 400, f"Expected 400, got {bad_resp.status_code}: {bad_resp.text}"


# ---------------------------------------------------------------------------
# 4. Web UI: XSS Safety in NL Search & Rendered Listing Title
# ---------------------------------------------------------------------------


@pytest.mark.ui
def test_t5_web_ui_xss_payload_in_nl_search_and_listing_title(
    page: Page,
    web_url: str,
    core_client: httpx.Client,
) -> None:
    """XSS payloads in NL search and listing title must be escaped and never execute JS."""
    dialogs: list[str] = []
    page_errors: list[str] = []
    page.on("dialog", lambda d: (dialogs.append(d.message), d.dismiss()))
    page.on("pageerror", lambda err: page_errors.append(str(err)))

    # Create a listing with an XSS payload in its title via Core API
    xss_title = '<img src=x onerror="window.__xss_title=1;alert(1)"> 오창 안전 매물'
    unique_dong_ho = f"999동 {uuid.uuid4().hex[:4]}호"
    create_resp = core_client.post(
        "/api/v1/listings",
        headers=role_headers("AGENT", "t5-xss-agent"),
        json=make_b2b_payload(
            pnu=VALID_PNU_OCHANG,
            dong_ho=unique_dong_ho,
            title=xss_title,
            deposit_krw=220_000_000,
        ),
    )
    assert create_resp.status_code in (200, 201), create_resp.text

    page.goto(web_url, wait_until="domcontentloaded")
    page.locator('[data-testid="left-listing-drawer"]').wait_for(state="visible")

    # Submit XSS payload in NL search bar
    search_input = page.get_by_label("통합 및 AI 자연어 검색")
    search_input.fill('<script>window.__xss_nl=1;alert("xss")</script> 오창 전세')
    page.get_by_role("button", name="AI 검색").click()
    page.wait_for_timeout(1200)

    assert not dialogs, f"XSS dialog fired: {dialogs}"
    assert not page_errors, f"Page errors occurred: {page_errors}"
    xss_flags = page.evaluate("() => Boolean(window.__xss_title || window.__xss_nl)")
    assert xss_flags is False, "XSS global flag was set!"


# ---------------------------------------------------------------------------
# 5. Web UI: Rapid Spatial Layer Toggles + Map Adapter Switches
# ---------------------------------------------------------------------------


@pytest.mark.ui
def test_t5_web_ui_rapid_layer_toggles_and_adapter_switches(
    page: Page,
    web_url: str,
) -> None:
    """Rapidly toggling all 4 spatial layers and switching all 4 map engines preserves state."""
    page_errors: list[str] = []
    page.on("pageerror", lambda err: page_errors.append(str(err)))

    page.goto(web_url, wait_until="domcontentloaded")
    page.locator('[data-testid="map-canvas-container"]').wait_for(state="visible")

    # Open spatial layer panel and toggle all 4 layers ON
    page.get_by_role("button", name="공간 레이어").click()
    for label in ("연속지적도", "시세 히트맵", "학군 구역", "주요 POI"):
        page.get_by_role("button", name=label).click()

    badge = page.locator('[data-testid="active-layer-count"]')
    assert badge.inner_text().strip() == "4"

    # Rapidly switch map engines and normal/satellite modes
    for engine_btn in ("네이버", "카카오", "구글", "MapLibre"):
        page.get_by_role("button", name=engine_btn, exact=True).click()
        page.wait_for_timeout(150)

    page.get_by_role("button", name="위성").click()
    page.wait_for_timeout(200)
    page.get_by_role("button", name="일반").click()
    page.wait_for_timeout(200)

    assert badge.inner_text().strip() == "4"
    assert not page_errors, f"Page errors during rapid adapter/layer switching: {page_errors}"


# ---------------------------------------------------------------------------
# 6. Web UI: Mobile 390x844 Drawer & Compare Cart Filter-Hiding Gap
# ---------------------------------------------------------------------------


@pytest.mark.ui
def test_t5_web_ui_mobile_drawer_and_compare_cart_state(
    mobile_page: Page,
    web_url: str,
) -> None:
    """Mobile 390x844 drawer toggle has no overflow; compare cart enforces 3-item cap & filter persistence."""
    mobile_page.goto(web_url, wait_until="domcontentloaded")
    drawer = mobile_page.locator('[data-testid="left-listing-drawer"]')
    drawer.wait_for(state="visible")

    # Wait for at least 1 listing card
    cards = mobile_page.locator('[data-testid^="listing-card-"]')
    cards.first.wait_for(state="visible")

    # No horizontal overflow on mobile
    has_overflow = mobile_page.evaluate(
        "() => document.documentElement.scrollWidth > window.innerWidth"
    )
    assert not has_overflow, "Horizontal overflow detected at 390x844 viewport"

    # Collapse and re-expand left drawer on mobile
    mobile_page.locator('[data-testid="collapse-left-drawer-btn"]').click()
    mobile_page.wait_for_timeout(250)
    expand_btn = mobile_page.locator('[data-testid="expand-left-drawer-btn"]')
    expand_btn.wait_for(state="visible")
    expand_btn.click()
    mobile_page.wait_for_timeout(250)

    # Add up to 3 listings to compare cart (if >= 4 cards exist, verify cap toast)
    card_count = cards.count()
    to_click = min(card_count, 4)
    for idx in range(to_click):
        cards.nth(idx).get_by_role("button", name="비교함 담기").click()

    if card_count >= 4:
        toast = mobile_page.locator('[data-testid="global-toast"]')
        toast.wait_for(state="visible")
        assert "최대 3개" in toast.inner_text()

    # Open AppHub -> Compare Modal and verify compared items are shown
    mobile_page.locator("#app-launcher-btn").click()
    mobile_page.get_by_role("button", name="매물 비교함 열기").click()
    modal_heading = mobile_page.get_by_role("heading", name="매물 비교함")
    modal_heading.wait_for(state="visible")
    expected_count = min(card_count, 3)
    assert f"({expected_count}/3)" in modal_heading.inner_text()
    mobile_page.get_by_role("button", name="비교함 닫기").click()

    # Now toggle '안전매물만' or '월세' filter so some compared items may be filtered out
    # and check if Compare Modal still preserves compared items (detects Modals.tsx line 79 gap)
    mobile_page.get_by_role("button", name="월세", exact=True).click()
    mobile_page.wait_for_timeout(500)
    mobile_page.locator("#app-launcher-btn").click()
    app_hub_compare = mobile_page.get_by_role("button", name="매물 비교함 열기")
    badge_text = app_hub_compare.inner_text()
    app_hub_compare.click()
    modal_text = mobile_page.get_by_role("dialog", name="매물 비교함").inner_text()
    # If AppHub says N/3 (N > 0), the modal must NOT say empty!
    if f"{expected_count}/3" in badge_text and expected_count > 0:
        assert "최대 3건까지 비교하세요" not in modal_text, (
            "Compare Cart bug: AppHub shows items in compareIds, but Compare Modal shows empty "
            "because Modals.tsx filters against visibleListings instead of all listings!"
        )


# ---------------------------------------------------------------------------
# 7. Web UI: B2B CRM Invalid PNU Error-Masking Gap
# ---------------------------------------------------------------------------


@pytest.mark.ui
def test_t5_web_ui_crm_invalid_pnu_should_not_fake_success(
    page: Page,
    web_url: str,
) -> None:
    """Submitting invalid PNU in B2B CRM must surface backend 400 error, not fake SAFE success."""
    page.goto(web_url, wait_until="domcontentloaded")
    page.locator('[data-testid="left-listing-drawer"]').wait_for(state="visible")

    # Switch role to AGENT and open CRM modal
    page.get_by_label("역할 전환").select_option("AGENT")
    page.get_by_role("button", name="매물등록·CRM").click()
    page.get_by_role("dialog", name="중개사 매물등록 및 CRM").wait_for(state="visible")

    # Enter invalid 19-char non-numeric PNU
    pnu_input = page.get_by_label("PNU (19자리)")
    pnu_input.fill("INVALID_PNU_1234567")

    page.get_by_role("button", name="등기 검증 및 매물 등록").click()
    page.wait_for_timeout(1000)

    toast = page.locator('[data-testid="global-toast"]')
    if toast.is_visible():
        toast_text = toast.inner_text()
        assert "매물 등록 완료" not in toast_text, (
            f"Error-masking bug: api-client.ts swallowed HTTP 400 for invalid PNU and showed fake success toast: '{toast_text}'"
        )
