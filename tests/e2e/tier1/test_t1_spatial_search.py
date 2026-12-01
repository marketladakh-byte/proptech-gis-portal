"""Tier 1 API tests for Spatial Search & GIS Layers (Area A1)."""

from __future__ import annotations

import httpx
import pytest

from helpers.seed_data import CHEONGJU_BBOX, OCHANG_CENTER

pytestmark = [pytest.mark.tier1, pytest.mark.api]


def test_t1_viewport_zoom_ge_12_returns_listings(core_client: httpx.Client) -> None:
    """Zoom >= 12 returns individual listing markers within the viewport bbox."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 14},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["mode"] == "listings"
    assert isinstance(data.get("listings"), list)
    assert isinstance(data.get("total"), int)
    assert data["total"] == len(data["listings"]) or data["total"] >= len(data["listings"])
    if data["listings"]:
        first = data["listings"][0]
        assert "id" in first
        assert "lat" in first and "lng" in first
        assert "safety_grade" in first


def test_t1_viewport_zoom_le_11_returns_clusters(core_client: httpx.Client) -> None:
    """Zoom <= 11 returns regional cluster aggregates."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 10},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["mode"] == "clusters"
    assert isinstance(data.get("clusters"), list)
    assert isinstance(data.get("total"), int)
    if data["clusters"]:
        cluster = data["clusters"][0]
        assert "listing_count" in cluster
        assert cluster["listing_count"] >= 1


def test_t1_radius_500m_sorted_by_distance_asc(core_client: httpx.Client) -> None:
    """500m geodesic radius search returns listings sorted by dist_m ASC."""
    resp = core_client.get(
        "/api/v1/listings/radius",
        params={
            "lat": OCHANG_CENTER["lat"],
            "lng": OCHANG_CENTER["lng"],
            "radius_m": 500,
        },
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert "listings" in data and isinstance(data["listings"], list)
    assert data.get("radius_m") == 500
    distances = [item["dist_m"] for item in data["listings"]]
    assert all(d <= 500.0 for d in distances)
    assert distances == sorted(distances)


def test_t1_viewport_safety_only_excludes_danger(core_client: httpx.Client) -> None:
    """safety_only=true excludes all DANGER-graded listings."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 14, "safety_only": "true"},
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["mode"] == "listings"
    for item in data["listings"]:
        assert item["safety_grade"] != "DANGER"


@pytest.mark.parametrize(
    "layer_name",
    ["cadastral", "price_h3", "school_districts", "poi"],
)
def test_t1_spatial_layers_return_geojson_features(
    core_client: httpx.Client,
    layer_name: str,
) -> None:
    """All 4 GIS layers return valid GeoJSON FeatureCollection responses."""
    resp = core_client.get(
        f"/api/v1/layers/{layer_name}",
        params=CHEONGJU_BBOX,
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data.get("type") == "FeatureCollection"
    assert isinstance(data.get("features"), list)
