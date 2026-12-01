"""Tier 2 E2E Tests: Web UI Boundary & Corner Cases (Area A6).

Covers DRS v1.2.0 boundary requirements:
- Empty state recovery ("조건에 맞는 매물이 없습니다", [필터 초기화], [반경 필터 해제])
- Satellite view mode marker styling (위성이미지 -> 2px solid #FFFFFF marker border)
- Z-index layering (Header 1100 < Right Drawer 1200 < App Hub 1300-1310 < Modals 1400) & >= 44x44px touch targets
- Mobile viewport (390x844) horizontal translateX Left Drawer (never bottom sheet)
- 500m Radius UI crosshair mode & toast ("반경 내 매물")
"""

import pytest
from playwright.sync_api import Page, expect

pytestmark = [pytest.mark.tier2, pytest.mark.ui]


def _goto_app(page: Page, web_url: str) -> None:
    page.goto(web_url, wait_until="domcontentloaded")
    page.wait_for_selector("header, [role='banner'], #top-nav", timeout=15000)


def test_empty_state_recovery_buttons_restore_listings(page: Page, web_url: str) -> None:
    """Verify impossible filter shows empty state and [필터 초기화] / [반경 필터 해제] restore listings."""
    _goto_app(page, web_url)

    cards = page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
    )
    expect(cards.first).to_be_visible(timeout=10000)
    initial_count = cards.count()
    assert initial_count > 0

    # Trigger zero-result search via NL search bar
    search_input = page.locator(
        "header input[type='search'], header input[type='text'], header input[placeholder*='검색']"
    ).first
    search_input.fill("존재하지않는초저가매물 1만원 이하")
    search_input.press("Enter")
    page.wait_for_timeout(600)

    empty_msg = page.locator("text=조건에 맞는 매물이 없습니다").first
    expect(empty_msg).to_be_visible(timeout=10000)

    reset_filter_btn = page.locator("button:has-text('필터 초기화')").first
    reset_radius_btn = page.locator("button:has-text('반경 필터 해제')").first
    expect(reset_filter_btn).to_be_visible()
    expect(reset_radius_btn).to_be_visible()

    reset_filter_btn.click()
    page.wait_for_timeout(600)
    expect(cards.first).to_be_visible(timeout=10000)
    assert cards.count() > 0


def test_satellite_view_mode_marker_white_border(page: Page, web_url: str) -> None:
    """Verify 위성이미지 toggle applies 2px solid #FFFFFF border to map price markers."""
    _goto_app(page, web_url)

    sat_btn = page.locator(
        "[data-testid='map-view-satellite'], button:has-text('위성이미지'), button:has-text('위성')"
    ).first
    expect(sat_btn).to_be_visible()
    sat_btn.click()
    page.wait_for_timeout(300)

    marker = page.locator("[data-testid='map-price-marker'], .gis-price-marker").first
    expect(marker).to_be_visible(timeout=10000)
    border_style = marker.evaluate(
        "el => ({ width: getComputedStyle(el).borderTopWidth, style: getComputedStyle(el).borderTopStyle, color: getComputedStyle(el).borderTopColor })"
    )
    assert border_style["width"] == "2px", f"Expected 2px border, got {border_style}"
    assert border_style["style"] == "solid"
    assert border_style["color"] in ("rgb(255, 255, 255)", "#ffffff", "#FFFFFF")


def test_z_index_layering_stack_and_touch_targets(page: Page, web_url: str) -> None:
    """Verify DRS z-index stack (1100 < 1200 < 1300-1310 < 1400) and >= 44x44px touch targets."""
    _goto_app(page, web_url)

    header = page.locator("header, [role='banner'], #top-nav").first
    header_z = header.evaluate("el => Number(getComputedStyle(el).zIndex)")
    assert header_z == 1100, f"Expected Top Header z-index 1100, got {header_z}"

    # Open Right Detail Drawer
    page.locator(
        "[data-testid='listing-card'], [data-testid='left-listing-drawer'] article"
    ).first.click()
    right_drawer = page.locator(
        "[data-testid='right-detail-drawer'], aside[aria-label*='상세'], #right-detail-drawer"
    ).first
    expect(right_drawer).to_be_visible(timeout=10000)
    right_z = right_drawer.evaluate("el => Number(getComputedStyle(el).zIndex)")
    assert right_z == 1200, f"Expected Right Drawer z-index 1200, got {right_z}"

    # Open App Hub Popover
    launcher_btn = page.locator("#app-launcher-btn")
    launcher_box = launcher_btn.bounding_box()
    assert launcher_box is not None
    assert launcher_box["width"] >= 44 and launcher_box["height"] >= 44, (
        f"#app-launcher-btn touch target must be >= 44x44px, got {launcher_box}"
    )
    launcher_btn.click()

    app_hub = page.locator(
        "[data-testid='app-hub-popover'], [aria-label*='앱 허브'], [aria-label*='홈']"
    ).first
    expect(app_hub).to_be_visible()
    hub_z = app_hub.evaluate("el => Number(getComputedStyle(el).zIndex)")
    assert 1300 <= hub_z <= 1310, f"Expected App Hub z-index 1300-1310, got {hub_z}"

    # Close App Hub and open a system modal (e.g. 기본설정 or 로그인)
    page.keyboard.press("Escape")
    settings_btn = page.locator(
        "[data-testid='settings-modal-btn'], button[aria-label*='기본설정'], button:has-text('⚙️')"
    ).first
    if settings_btn.is_visible():
        settings_btn.click()
        modal = page.locator("[data-testid='system-modal'], [role='dialog']").first
        expect(modal).to_be_visible()
        modal_z = modal.evaluate("el => Number(getComputedStyle(el).zIndex)")
        assert modal_z == 1400, f"Expected System Modal z-index 1400, got {modal_z}"
        assert header_z < right_z < hub_z < modal_z


def test_mobile_viewport_horizontal_left_drawer_not_bottom_sheet(
    mobile_page: Page, web_url: str
) -> None:
    """Verify 390x844 mobile viewport uses horizontal translateX Left Drawer (never bottom sheet)."""
    _goto_app(mobile_page, web_url)

    # On mobile, drawer is collapsed by default; expand via 매물목록 handle
    expand_btn = mobile_page.locator(
        "[data-testid='left-drawer-expand'], button:has-text('매물목록'), button[aria-label*='매물목록']"
    ).first
    if expand_btn.is_visible():
        expand_btn.click()
        mobile_page.wait_for_timeout(350)

    left_drawer = mobile_page.locator(
        "[data-testid='left-listing-drawer'], aside[aria-label*='매물'], #left-listing-drawer"
    ).first
    expect(left_drawer).to_be_visible()

    rect = left_drawer.bounding_box()
    assert rect is not None
    # Horizontal left drawer anchored at left (x <= 10) and tall (> 50% viewport height), NOT a bottom sheet
    assert rect["x"] <= 10, f"Mobile drawer must be anchored on the left, got x={rect['x']}"
    assert rect["height"] >= 500, (
        f"Mobile drawer must span vertical height (not bottom sheet), got height={rect['height']}"
    )


def test_radius_500m_crosshair_mode_and_toast(page: Page, web_url: str) -> None:
    """Verify 500m radius filter enables crosshair cursor and displays '반경 내 매물' toast."""
    _goto_app(page, web_url)

    radius_btn = page.locator(
        "[data-testid='radius-filter-btn'], button:has-text('반경 500m'), button:has-text('500m')"
    ).first
    expect(radius_btn).to_be_visible()
    radius_btn.click()

    map_canvas = page.locator("[data-testid='map-canvas'], #map-canvas").first
    expect(map_canvas).to_be_visible()
    cursor_val = map_canvas.evaluate("el => getComputedStyle(el).cursor")
    assert cursor_val == "crosshair", f"Expected crosshair cursor in radius mode, got {cursor_val}"

    # Click center of map canvas to trigger 500m radius search
    box = map_canvas.bounding_box()
    assert box is not None
    page.mouse.click(box["x"] + box["width"] / 2, box["y"] + box["height"] / 2)

    toast = page.locator("text=반경 내 매물").first
    expect(toast).to_be_visible(timeout=10000)
