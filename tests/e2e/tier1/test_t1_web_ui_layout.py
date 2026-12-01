"""Tier 1 E2E Tests: Web UI 3-Zone Layout & Core Interactions (Area A6).

Covers DRS v1.2.0 requirements:
- 3-Zone Top Navigation Bar (56px height, #app-launcher-btn, search bar, role switcher)
- Left Slide Listing Drawer (360-390px width, collapse/expand translateX)
- Right Slide-Over Detail Drawer (420-460px width, z-index 1200, safety badge, chart, simulator, ESC)
- Unit Toggle (평 <-> ㎡ real-time conversion)
- Multi-Map Adapter Switch (MapLibre -> Naver/Kakao/Google preserving center/zoom)
- Spatial Layer Toggles (연속지적도, 시세 히트맵, 학군 구역, 주요 POI + active count badge)
"""

import re
import pytest
from playwright.sync_api import Page, expect

pytestmark = [pytest.mark.tier1, pytest.mark.ui]


def _goto_app(page: Page, web_url: str) -> None:
    page.goto(web_url, wait_until="domcontentloaded")
    page.wait_for_selector("header, [role='banner'], #top-nav", timeout=15000)


def test_top_navigation_3zone_layout_and_app_launcher(page: Page, web_url: str) -> None:
    """Verify 56px 3-zone top bar, #app-launcher-btn popover, search bar, and role switcher."""
    _goto_app(page, web_url)

    header = page.locator("header, [role='banner'], #top-nav").first
    expect(header).to_be_visible()
    box = header.bounding_box()
    assert box is not None, "Top navigation bar must have a bounding box"
    assert 52 <= box["height"] <= 60, f"Expected ~56px header height, got {box['height']}"

    # Left zone: #app-launcher-btn opens App Hub popover
    launcher_btn = page.locator("#app-launcher-btn")
    expect(launcher_btn).to_be_visible()
    launcher_btn.click()

    app_hub = page.locator(
        "[data-testid='app-hub-popover'], [role='dialog'], [aria-label*='앱 허브'], [aria-label*='홈']"
    ).first
    expect(app_hub).to_be_visible()

    # Close popover (ESC or click launcher again)
    page.keyboard.press("Escape")

    # Center zone: Integrated & AI NL search bar
    search_input = header.locator(
        "input[type='search'], input[type='text'], input[placeholder*='검색'], input[placeholder*='오창']"
    ).first
    expect(search_input).to_be_visible()

    # Right zone: Role Switcher / Account controls
    role_control = header.locator(
        "[data-testid='role-switcher'], select[aria-label*='역할'], button:has-text('실수요'), button:has-text('BUYER'), button:has-text('중개사'), button:has-text('AGENT')"
    ).first
    expect(role_control).to_be_visible()


def test_left_slide_listing_drawer_width_and_toggle(page: Page, web_url: str) -> None:
    """Verify Left Slide Listing Drawer (360-390px) and collapse/expand translateX."""
    _goto_app(page, web_url)

    left_drawer = page.locator(
        "[data-testid='left-listing-drawer'], aside[aria-label*='매물'], #left-listing-drawer"
    ).first
    expect(left_drawer).to_be_visible()
    box = left_drawer.bounding_box()
    assert box is not None, "Left listing drawer must have a bounding box"
    assert 360 <= box["width"] <= 390, f"Expected 360-390px width, got {box['width']}"

    # Collapse via ◀ handle
    collapse_btn = page.locator(
        "[data-testid='left-drawer-collapse'], button:has-text('◀'), button[aria-label*='접기']"
    ).first
    expect(collapse_btn).to_be_visible()
    collapse_btn.click()
    page.wait_for_timeout(350)

    collapsed_style = left_drawer.evaluate(
        "el => ({ transform: getComputedStyle(el).transform, rect: el.getBoundingClientRect().toJSON() })"
    )
    # Either translated off-screen left (x < 0 or translateX matrix) or collapsed
    assert (
        collapsed_style["rect"]["right"] <= 20
        or "matrix" in collapsed_style["transform"]
    ), f"Expected translateX slide out, got {collapsed_style}"

    # Expand via 매물목록 handle
    expand_btn = page.locator(
        "[data-testid='left-drawer-expand'], button:has-text('매물목록'), button[aria-label*='매물목록']"
    ).first
    expect(expand_btn).to_be_visible()
    expand_btn.click()
    page.wait_for_timeout(350)

    restored_box = left_drawer.bounding_box()
    assert restored_box is not None and restored_box["x"] >= -5


def test_right_slide_over_detail_drawer_and_esc_close(page: Page, web_url: str) -> None:
    """Verify Right Detail Drawer (420-460px, z-index 1200, safety badge, chart, simulator, ESC)."""
    _goto_app(page, web_url)

    # Click first listing card in left drawer to open right detail drawer
    listing_card = page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article, [data-testid='left-listing-drawer'] [role='button']"
    ).first
    expect(listing_card).to_be_visible(timeout=10000)
    listing_card.click()

    right_drawer = page.locator(
        "[data-testid='right-detail-drawer'], aside[aria-label*='상세'], #right-detail-drawer"
    ).first
    expect(right_drawer).to_be_visible(timeout=10000)

    box = right_drawer.bounding_box()
    assert box is not None
    assert 420 <= box["width"] <= 460, f"Expected 420-460px width, got {box['width']}"

    z_index = right_drawer.evaluate("el => Number(getComputedStyle(el).zIndex)")
    assert z_index == 1200, f"Expected Right Detail Drawer z-index 1200, got {z_index}"

    # Safety Traffic Light badge
    safety_badge = right_drawer.locator(
        "[data-testid='safety-badge'], :text-matches('(SAFE|CAUTION|DANGER|안전|주의|위험)')"
    ).first
    expect(safety_badge).to_be_visible()

    # Real-transaction chart & Loan/fee simulator sections
    drawer_text = right_drawer.inner_text()
    assert any(k in drawer_text for k in ("실거래가", "시세", "거래")), "Expected real-transaction chart section"
    assert any(k in drawer_text for k in ("대출", "중개보수", "시뮬레이터")), "Expected loan/fee simulator section"

    # ESC closes the drawer
    page.keyboard.press("Escape")
    page.wait_for_timeout(300)
    expect(right_drawer).not_to_be_visible()


def test_unit_toggle_pyeong_to_sqm_realtime(page: Page, web_url: str) -> None:
    """Verify 평 <-> ㎡ unit toggle updates area and price-per-unit across UI in real time."""
    _goto_app(page, web_url)

    left_drawer = page.locator(
        "[data-testid='left-listing-drawer'], aside[aria-label*='매물'], #left-listing-drawer"
    ).first
    expect(left_drawer).to_be_visible(timeout=10000)

    toggle_btn = page.locator(
        "[data-testid='unit-toggle-btn'], button:has-text('평 기준'), button:has-text('㎡ 기준'), button:has-text('평 ↔ ㎡')"
    ).first
    expect(toggle_btn).to_be_visible()

    before_text = left_drawer.inner_text()
    toggle_btn.click()
    page.wait_for_timeout(200)
    after_text = left_drawer.inner_text()

    assert before_text != after_text, "Unit toggle must update displayed area/price-per-unit text"
    assert ("㎡" in after_text and "평" in before_text) or (
        "평" in after_text and "㎡" in before_text
    ), "Toggling unit must switch between 평 and ㎡"

    # Toggle back restores original unit
    toggle_btn.click()
    page.wait_for_timeout(200)
    restored_text = left_drawer.inner_text()
    assert restored_text == before_text


def test_multi_map_adapter_switch_preserves_viewport(page: Page, web_url: str) -> None:
    """Verify MapLibre default and switching to 네이버지도 / 카카오맵 / 구글지도 preserves lat, lng, zoom."""
    _goto_app(page, web_url)

    badge = page.locator(
        "[data-testid='active-map-badge'], header :text-matches('(MapLibre|네이버|카카오|구글)')"
    ).first
    expect(badge).to_be_visible()
    assert "MapLibre" in badge.inner_text() or "기본" in badge.inner_text()

    map_canvas = page.locator("[data-testid='map-canvas'], #map-canvas").first
    initial_state = {
        "lat": map_canvas.get_attribute("data-lat"),
        "lng": map_canvas.get_attribute("data-lng"),
        "zoom": map_canvas.get_attribute("data-zoom"),
    }

    for provider in ("네이버지도", "카카오맵", "구글지도"):
        provider_btn = page.locator(
            f"[data-testid='map-provider-{provider}'], button:has-text('{provider}'), button:has-text('{provider[:2]}')"
        ).first
        expect(provider_btn).to_be_visible()
        provider_btn.click()
        page.wait_for_timeout(250)

        assert provider[:2] in badge.inner_text(), f"Active map badge should reflect {provider}"
        if initial_state["lat"] and initial_state["lng"] and initial_state["zoom"]:
            assert map_canvas.get_attribute("data-lat") == initial_state["lat"]
            assert map_canvas.get_attribute("data-lng") == initial_state["lng"]
            assert map_canvas.get_attribute("data-zoom") == initial_state["zoom"]


def test_spatial_layer_toggles_and_active_count_badge(page: Page, web_url: str) -> None:
    """Verify toggling 연속지적도, 시세 히트맵, 학군 구역, 주요 POI updates active count badge."""
    _goto_app(page, web_url)

    layers = ["연속지적도", "시세 히트맵", "학군 구역", "주요 POI"]
    count_badge = page.locator("[data-testid='active-layers-count']").first

    # Ensure layer panel is visible or open it if collapsed
    layer_toggle_panel_btn = page.locator(
        "[data-testid='layer-panel-toggle'], button:has-text('레이어')"
    ).first
    if layer_toggle_panel_btn.is_visible():
        layer_toggle_panel_btn.click()

    active_expected = 0
    for layer_label in layers:
        btn = page.locator(f"button:has-text('{layer_label}'), label:has-text('{layer_label}')").first
        expect(btn).to_be_visible()
        btn.click()
        active_expected += 1
        page.wait_for_timeout(150)

        if count_badge.is_visible():
            badge_num = re.search(r"\d+", count_badge.inner_text())
            assert badge_num is not None and int(badge_num.group()) == active_expected
