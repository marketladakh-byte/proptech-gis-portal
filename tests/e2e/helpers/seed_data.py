"""Seed coordinates, PNUs, and listing payload builders for Cheongju/Ochang."""

from __future__ import annotations

from typing import Any

from .api_client import role_headers

__all_reexports__ = ["role_headers"]

OCHANG_CENTER = {"lat": 36.7125, "lng": 127.4342}

CHEONGJU_BBOX = {
    "sw_lat": 36.58,
    "sw_lng": 127.35,
    "ne_lat": 36.76,
    "ne_lng": 127.55,
}

# Open-ocean coordinates with zero domestic buildings/listings
EMPTY_OCEAN_BBOX = {
    "sw_lat": 10.0,
    "sw_lng": 10.0,
    "ne_lat": 10.05,
    "ne_lng": 10.05,
}

# 19-char PNU for Chungbuk Cheongju-si Cheongwon-gu Ochang-eup
VALID_PNU_OCHANG = "4311425321100010001"


def make_b2b_payload(
    *,
    pnu: str = VALID_PNU_OCHANG,
    dong_ho: str = "101동 1201호",
    agency_license_no: str = "43114-2025-00012",
    road_address: str = "충청북도 청주시 청원구 오창읍 중심상업1로 8",
    exclusive_area_sqm: float = 84.92,
    deal_type: str = "JEONSE",
    deposit_krw: int = 250_000_000,
    monthly_rent_krw: int = 0,
    title: str = "오창 호수공원 뷰 84㎡ 전세",
    lat: float = OCHANG_CENTER["lat"],
    lng: float = OCHANG_CENTER["lng"],
    **extra: Any,
) -> dict[str, Any]:
    """Build a valid B2B_AGENT listing creation payload."""
    payload: dict[str, Any] = {
        "source_type": "B2B_AGENT",
        "pnu": pnu,
        "dong_ho": dong_ho,
        "agency_license_no": agency_license_no,
        "road_address": road_address,
        "exclusive_area_sqm": exclusive_area_sqm,
        "deal_type": deal_type,
        "deposit_krw": deposit_krw,
        "monthly_rent_krw": monthly_rent_krw,
        "title": title,
        "lat": lat,
        "lng": lng,
    }
    payload.update(extra)
    return payload


def make_c2c_payload(
    *,
    pnu: str = VALID_PNU_OCHANG,
    dong_ho: str = "102동 504호",
    owner_name: str = "김오창",
    road_address: str = "충청북도 청주시 청원구 오창읍 양청송대길 15",
    exclusive_area_sqm: float = 59.84,
    deal_type: str = "JEONSE",
    deposit_krw: int = 180_000_000,
    monthly_rent_krw: int = 0,
    title: str = "오창 직거래 59㎡ 깔끔 전세",
    lat: float = OCHANG_CENTER["lat"],
    lng: float = OCHANG_CENTER["lng"],
    **extra: Any,
) -> dict[str, Any]:
    """Build a valid C2C_OWNER listing creation payload."""
    payload: dict[str, Any] = {
        "source_type": "C2C_OWNER",
        "pnu": pnu,
        "dong_ho": dong_ho,
        "owner_name": owner_name,
        "road_address": road_address,
        "exclusive_area_sqm": exclusive_area_sqm,
        "deal_type": deal_type,
        "deposit_krw": deposit_krw,
        "monthly_rent_krw": monthly_rent_krw,
        "title": title,
        "lat": lat,
        "lng": lng,
    }
    payload.update(extra)
    return payload
