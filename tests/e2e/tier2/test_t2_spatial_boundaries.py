"""Tier 2 boundary & negative tests for Spatial Search & GIS Layers (Area A1)."""

from __future__ import annotations

import httpx
import pytest

from helpers.seed_data import CHEONGJU_BBOX, EMPTY_OCEAN_BBOX, OCHANG_CENTER

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def test_t2_zoom_11_vs_12_cluster_listing_boundary(core_client: httpx.Client) -> None:
    """Zoom 11 returns clusters mode while zoom 12 switches to listings mode."""
    r11 = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 11},
    )
    r12 = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 12},
    )
    assert r11.status_code == 200, r11.text
    assert r12.status_code == 200, r12.text
    assert r11.json()["mode"] == "clusters"
    assert r12.json()["mode"] == "listings"


def test_t2_radius_500_vs_501_boundary(core_client: httpx.Client) -> None:
    """Radius filter enforces exact geodesic distance cutoff."""
    r_500 = core_client.get(
        "/api/v1/listings/radius",
        params={**OCHANG_CENTER, "radius_m": 500},
    )
    r_501 = core_client.get(
        "/api/v1/listings/radius",
        params={**OCHANG_CENTER, "radius_m": 501},
    )
    assert r_500.status_code == 200, r_500.text
    assert r_501.status_code == 200, r_501.text

    d500 = r_500.json()
    d501 = r_501.json()
    assert all(item["dist_m"] <= 500.0 for item in d500["listings"])
    assert all(item["dist_m"] <= 501.0 for item in d501["listings"])
    assert d501["total"] >= d500["total"]


def test_t2_empty_viewport_bbox_returns_zero_total(core_client: httpx.Client) -> None:
    """Viewport bbox with no buildings/listings returns total == 0 and empty list."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**EMPTY_OCEAN_BBOX, "zoom": 14},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["mode"] == "listings"
    assert data["total"] == 0
    assert data["listings"] == []


def test_t2_invalid_spatial_layer_returns_400_or_404(
    core_client: httpx.Client,
) -> None:
    """Requesting an unknown GIS layer returns 400 or 404."""
    resp = core_client.get(
        "/api/v1/layers/nonexistent_layer",
        params=CHEONGJU_BBOX,
    )
    assert resp.status_code in (400, 404), resp.text


def test_t2_invalid_bbox_sw_gt_ne_returns_400(core_client: httpx.Client) -> None:
    """Inverted bounding box (sw_lat > ne_lat) is rejected with 400 Bad Request."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={
            "sw_lat": 37.0,
            "sw_lng": 127.0,
            "ne_lat": 36.0,
            "ne_lng": 128.0,
            "zoom": 14,
        },
    )
    assert resp.status_code == 400, resp.text


def test_t2_viewport_listings_capped_at_limit_500(core_client: httpx.Client) -> None:
    """Nationwide zoom >= 12 viewport query enforces LIMIT 500 cap."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={
            "sw_lat": 33.0,
            "sw_lng": 124.0,
            "ne_lat": 39.0,
            "ne_lng": 132.0,
            "zoom": 12,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["mode"] == "listings"
    assert len(data["listings"]) <= 500
