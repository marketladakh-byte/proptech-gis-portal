"""Unit tests for GIS spatial, ETL normalization, and personalized ranking helpers."""

from __future__ import annotations

import pytest

from app.agents.ranking import rank_listings
from app.etl.normalizer import (
    filter_transaction_outliers,
    parse_korean_price_krw,
    parse_pnu,
    pyeong_to_sqm,
    sqm_to_pyeong,
)
from app.gis.spatial import (
    bounding_box,
    build_geojson_feature,
    build_geojson_feature_collection,
    encode_h3_cell,
    filter_by_bounding_box,
    haversine_distance_m,
)


def test_haversine_and_bounding_box() -> None:
    # Same point -> 0m
    assert haversine_distance_m(36.7128, 127.4342, 36.7128, 127.4342) == pytest.approx(0.0, abs=1e-6)
    # Ochang Lotte Castle to Hanshin The Hue (~690m)
    dist = haversine_distance_m(36.7128, 127.4342, 36.7155, 127.4395)
    assert 500.0 < dist < 900.0

    sw_lat, sw_lng, ne_lat, ne_lng = bounding_box(36.7128, 127.4342, 1000.0)
    assert sw_lat < 36.7128 < ne_lat
    assert sw_lng < 127.4342 < ne_lng

    items = [
        {"id": "inside", "lat": 36.7155, "lng": 127.4395},
        {"id": "outside", "lat": 36.6119, "lng": 127.4682},
    ]
    filtered = filter_by_bounding_box(items, sw_lat, sw_lng, ne_lat, ne_lng)
    assert [x["id"] for x in filtered] == ["inside"]


def test_h3_cell_and_geojson_builders() -> None:
    cell1 = encode_h3_cell(36.7128, 127.4342, resolution=8)
    cell2 = encode_h3_cell(36.7128, 127.4342, resolution=8)
    cell_far = encode_h3_cell(36.6119, 127.4682, resolution=8)

    assert len(cell1) == 15
    assert cell1 == cell2
    assert cell1 != cell_far

    feat = build_geojson_feature(36.7128, 127.4342, {"name": "오창 롯데캐슬"}, feature_id="b1")
    assert feat["type"] == "Feature"
    assert feat["geometry"]["coordinates"] == [127.4342, 36.7128]
    assert feat["id"] == "b1"

    fc = build_geojson_feature_collection([feat])
    assert fc["type"] == "FeatureCollection"
    assert len(fc["features"]) == 1


def test_etl_normalizers() -> None:
    assert parse_korean_price_krw("3억 2천500만") == 325_000_000
    assert parse_korean_price_krw("1억5000만원") == 150_000_000
    assert parse_korean_price_krw("3억 5000") == 350_000_000
    assert parse_korean_price_krw("3억5000") == 350_000_000
    assert parse_korean_price_krw("3억 5000 전세") == 350_000_000
    assert parse_korean_price_krw("3억 24평") == 300_000_000
    assert sqm_to_pyeong(84.97) == pytest.approx(25.7, abs=0.05)
    assert pyeong_to_sqm(25.7) == pytest.approx(84.96, abs=0.05)

    cleaned = filter_transaction_outliers([440_000_000, 450_000_000, 455_000_000, 445_000_000, 1_900_000_000])
    assert 1_900_000_000 not in cleaned
    assert len(cleaned) == 4

    pnu_info = parse_pnu("4311425321105210001")
    assert pnu_info["sigungu_code"] == "43114"
    assert pnu_info["bjdong_code"] == "25321"
    assert pnu_info["land_type_code"] == "1"
    assert pnu_info["bonbun"] == "521"
    assert pnu_info["bubun"] == "1"

    with pytest.raises(ValueError):
        parse_pnu("12345")


def test_personalized_ranking_prefers_safe_hug_and_budget_fit() -> None:
    listings = [
        {
            "id": "danger_cheap",
            "safety_grade": "DANGER",
            "deposit_krw": 150_000_000,
            "hug_eligible": False,
            "hug_max_deposit_krw": 151_200_000,
            "lat": 36.7128,
            "lng": 127.4342,
        },
        {
            "id": "safe_fit",
            "safety_grade": "SAFE",
            "deposit_krw": 280_000_000,
            "hug_eligible": True,
            "hug_max_deposit_krw": 390_600_000,
            "lat": 36.7128,
            "lng": 127.4342,
        },
        {
            "id": "caution_overbudget",
            "safety_grade": "CAUTION",
            "deposit_krw": 420_000_000,
            "hug_eligible": False,
            "hug_max_deposit_krw": 365_400_000,
            "lat": 36.7155,
            "lng": 127.4395,
        },
    ]

    ranked = rank_listings(listings, user_budget_krw=300_000_000, center_lat=36.7128, center_lng=127.4342)
    assert [item["id"] for item in ranked] == ["safe_fit", "caution_overbudget", "danger_cheap"]
    assert ranked[0]["rank_score"] > ranked[1]["rank_score"] > ranked[2]["rank_score"]
