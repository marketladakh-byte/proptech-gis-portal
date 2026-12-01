"""Spatial helpers: Haversine distance, bounding box, deterministic H3-style hex cell encoder, GeoJSON."""

from __future__ import annotations

import math
from typing import Any

EARTH_RADIUS_M = 6_371_000.0


def haversine_distance_m(lat1: float, lng1: float, lat2: float, lng2: float) -> float:
    """Calculate great-circle distance in meters between two WGS84 coordinates."""
    phi1 = math.radians(lat1)
    phi2 = math.radians(lat2)
    d_phi = math.radians(lat2 - lat1)
    d_lambda = math.radians(lng2 - lng1)

    a = (
        math.sin(d_phi / 2.0) ** 2
        + math.cos(phi1) * math.cos(phi2) * math.sin(d_lambda / 2.0) ** 2
    )
    c = 2.0 * math.atan2(math.sqrt(a), math.sqrt(max(0.0, 1.0 - a)))
    return EARTH_RADIUS_M * c


def bounding_box(lat: float, lng: float, radius_m: float) -> tuple[float, float, float, float]:
    """Compute (sw_lat, sw_lng, ne_lat, ne_lng) bounding box around (lat, lng) for radius_m."""
    if radius_m < 0:
        raise ValueError("radius_m must be non-negative")
    lat_delta = math.degrees(radius_m / EARTH_RADIUS_M)
    cos_lat = max(1e-6, abs(math.cos(math.radians(lat))))
    lng_delta = math.degrees(radius_m / (EARTH_RADIUS_M * cos_lat))
    return (
        max(-90.0, lat - lat_delta),
        max(-180.0, lng - lng_delta),
        min(90.0, lat + lat_delta),
        min(180.0, lng + lng_delta),
    )


def filter_by_bounding_box(
    items: list[dict[str, Any]],
    sw_lat: float,
    sw_lng: float,
    ne_lat: float,
    ne_lng: float,
    lat_key: str = "lat",
    lng_key: str = "lng",
) -> list[dict[str, Any]]:
    """Filter coordinate dicts falling within the inclusive [sw, ne] bounding box."""
    result: list[dict[str, Any]] = []
    for item in items:
        lat = float(item[lat_key])
        lng = float(item[lng_key])
        if sw_lat <= lat <= ne_lat and sw_lng <= lng <= ne_lng:
            result.append(item)
    return result


def encode_h3_cell(lat: float, lng: float, resolution: int = 8) -> str:
    """Deterministic H3-style 15-hex-char spatial cell identifier for (lat, lng) at resolution.

    Uses axial hex-grid quantization scaled by resolution (0..15) so nearby points
    map to the same cell ID deterministically without requiring C-extension bindings.
    """
    if not (0 <= resolution <= 15):
        raise ValueError("resolution must be between 0 and 15")
    if not (-90.0 <= lat <= 90.0) or not (-180.0 <= lng <= 180.0):
        raise ValueError("coordinates out of WGS84 bounds")

    # Approximate cell edge in degrees (~111km per deg; res 8 ~ 460m -> ~0.004 deg)
    step_deg = 10.0 / (2.5 ** resolution)
    x = lng / step_deg
    y = lat / (step_deg * 0.8660254037844386)

    q = round(x - y / 3.0)
    r = round(y * 2.0 / 3.0)

    # Pack resolution, quantized q, r into a deterministic 60-bit H3-like hex string (15 hex chars)
    q_u = (q + (1 << 24)) & 0xFFFFFF
    r_u = (r + (1 << 24)) & 0xFFFFFF
    packed = ((0x8 & 0xF) << 56) | ((resolution & 0xF) << 52) | (q_u << 26) | (r_u << 2)
    return f"{packed:015x}"


def build_geojson_feature(
    lat: float,
    lng: float,
    properties: dict[str, Any] | None = None,
    feature_id: str | int | None = None,
) -> dict[str, Any]:
    """Build a GeoJSON Point Feature (RFC 7946: [lng, lat] coordinate order)."""
    feature: dict[str, Any] = {
        "type": "Feature",
        "geometry": {
            "type": "Point",
            "coordinates": [float(lng), float(lat)],
        },
        "properties": dict(properties or {}),
    }
    if feature_id is not None:
        feature["id"] = feature_id
    return feature


def build_geojson_feature_collection(features: list[dict[str, Any]]) -> dict[str, Any]:
    """Build a GeoJSON FeatureCollection."""
    return {
        "type": "FeatureCollection",
        "features": list(features),
    }
