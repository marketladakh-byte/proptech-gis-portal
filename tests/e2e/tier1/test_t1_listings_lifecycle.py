"""Tier 1 API tests for Unified B2B/C2C Listings Lifecycle & 24h Cache (Area A2)."""

from __future__ import annotations

import uuid

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import make_b2b_payload, make_c2c_payload

pytestmark = [pytest.mark.tier1, pytest.mark.api]


def _unique_dong_ho(prefix: str) -> str:
    return f"{prefix}-{uuid.uuid4().hex[:6]}호"


def test_t1_create_b2b_agent_listing_returns_201(core_client: httpx.Client) -> None:
    """Licensed AGENT can create a B2B_AGENT listing with statutory fields."""
    payload = make_b2b_payload(dong_ho=_unique_dong_ho("101동"))
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-t1-1"),
    )
    assert resp.status_code == 201, resp.text
    data = resp.json()
    assert data["id"]
    assert data["source_type"] == "B2B_AGENT"
    assert data["status"] in ("ACTIVE", "VERIFYING")


def test_t1_create_c2c_owner_listing_returns_201(core_client: httpx.Client) -> None:
    """Verified OWNER can create a C2C_OWNER listing."""
    payload = make_c2c_payload(dong_ho=_unique_dong_ho("102동"))
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("OWNER", "owner-t1-1"),
    )
    assert resp.status_code == 201, resp.text
    data = resp.json()
    assert data["id"]
    assert data["source_type"] == "C2C_OWNER"
    assert data["status"] in ("ACTIVE", "VERIFYING")


def test_t1_deduplication_groups_by_pnu_dong_ho_deal_type(
    core_client: httpx.Client,
) -> None:
    """Two listings for the same PNU + dong_ho + deal_type share unit/dedup grouping."""
    dong_ho = _unique_dong_ho("201동")
    p1 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00101")
    p2 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00102")

    r1 = core_client.post(
        "/api/v1/listings",
        json=p1,
        headers=role_headers("AGENT", "agent-dedup-1"),
    )
    r2 = core_client.post(
        "/api/v1/listings",
        json=p2,
        headers=role_headers("AGENT", "agent-dedup-2"),
    )
    assert r1.status_code == 201, r1.text
    assert r2.status_code == 201, r2.text

    d1, d2 = r1.json(), r2.json()
    assert d1["id"] != d2["id"]
    assert d1["unit_id"] == d2["unit_id"]
    assert d1.get("dedup_key") == d2.get("dedup_key")


def test_t1_24h_pnu_cache_hit_on_second_listing(core_client: httpx.Client) -> None:
    """Second listing on the same PNU + dong_ho hits the 24h Redis registry cache."""
    dong_ho = _unique_dong_ho("301동")
    p1 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00201")
    p2 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00202")

    r1 = core_client.post(
        "/api/v1/listings",
        json=p1,
        headers=role_headers("AGENT", "agent-cache-1"),
    )
    assert r1.status_code == 201, r1.text
    assert r1.json().get("cache_hit") is False

    r2 = core_client.post(
        "/api/v1/listings",
        json=p2,
        headers=role_headers("AGENT", "agent-cache-2"),
    )
    assert r2.status_code == 201, r2.text
    assert r2.json().get("cache_hit") is True


def test_t1_get_listing_detail_includes_safety_and_transactions(
    core_client: httpx.Client,
) -> None:
    """GET /api/v1/listings/{id} returns full detail, safety_report, and real_transactions."""
    payload = make_b2b_payload(dong_ho=_unique_dong_ho("401동"))
    created = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-detail-1"),
    )
    assert created.status_code == 201, created.text
    listing_id = created.json()["id"]

    detail = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail.status_code == 200, detail.text
    body = detail.json()
    assert body["id"] == listing_id
    assert "safety_report" in body and isinstance(body["safety_report"], dict)
    assert "safety_grade" in body["safety_report"]
    assert "real_transactions" in body and isinstance(body["real_transactions"], list)


def test_t1_patch_listing_status_reserved_to_sold(core_client: httpx.Client) -> None:
    """Listing status transitions ACTIVE -> RESERVED -> SOLD via PATCH /status."""
    payload = make_b2b_payload(dong_ho=_unique_dong_ho("501동"))
    created = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-status-1"),
    )
    assert created.status_code == 201, created.text
    listing_id = created.json()["id"]

    r_reserved = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "RESERVED"},
        headers=role_headers("AGENT", "agent-status-1"),
    )
    assert r_reserved.status_code == 200, r_reserved.text
    assert r_reserved.json()["status"] == "RESERVED"

    r_sold = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-status-1"),
    )
    assert r_sold.status_code == 200, r_sold.text
    sold_body = r_sold.json()
    assert sold_body["status"] == "SOLD"
    assert "registry_unsubscribed" in sold_body
