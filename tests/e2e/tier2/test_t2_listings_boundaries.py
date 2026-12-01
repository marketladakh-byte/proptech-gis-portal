"""Tier 2 boundary & negative tests for Listings Statutory Validation & Lifecycle (Area A2)."""

from __future__ import annotations

import uuid

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import make_b2b_payload

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def test_t2_b2b_missing_agency_license_no_returns_400(
    core_client: httpx.Client,
) -> None:
    """B2B_AGENT listing without agency_license_no violates statutory check -> 400."""
    payload = make_b2b_payload(dong_ho=f"L1-{uuid.uuid4().hex[:6]}호")
    del payload["agency_license_no"]
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-b2b-val"),
    )
    assert resp.status_code == 400, resp.text


def test_t2_b2b_missing_road_address_returns_400(core_client: httpx.Client) -> None:
    """B2B_AGENT listing without road_address violates statutory check -> 400."""
    payload = make_b2b_payload(dong_ho=f"L2-{uuid.uuid4().hex[:6]}호")
    del payload["road_address"]
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-b2b-val"),
    )
    assert resp.status_code == 400, resp.text


@pytest.mark.parametrize(
    "bad_pnu",
    [
        "431142532110001000",     # 18 chars
        "431142532110001000X",    # non-numeric
    ],
)
def test_t2_invalid_pnu_format_returns_400(
    core_client: httpx.Client,
    bad_pnu: str,
) -> None:
    """PNU shorter than 19 digits or containing non-digits returns 400."""
    payload = make_b2b_payload(
        pnu=bad_pnu,
        dong_ho=f"L3-{uuid.uuid4().hex[:6]}호",
    )
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-pnu-val"),
    )
    assert resp.status_code == 400, resp.text


def test_t2_get_nonexistent_listing_returns_404(core_client: httpx.Client) -> None:
    """GET /api/v1/listings/{id} for unknown UUID returns 404."""
    resp = core_client.get("/api/v1/listings/00000000-0000-0000-0000-000000000000")
    assert resp.status_code == 404, resp.text


def test_t2_patch_unknown_status_or_invalid_transition_returns_400(
    core_client: httpx.Client,
) -> None:
    """Unknown status or invalid transition (SOLD -> ACTIVE) returns 400."""
    payload = make_b2b_payload(dong_ho=f"L5-{uuid.uuid4().hex[:6]}호")
    created = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-trans-val"),
    )
    assert created.status_code == 201, created.text
    listing_id = created.json()["id"]

    r_unknown = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "BOGUS_STATE"},
        headers=role_headers("AGENT", "agent-trans-val"),
    )
    assert r_unknown.status_code == 400, r_unknown.text

    r_sold = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-trans-val"),
    )
    assert r_sold.status_code == 200, r_sold.text

    r_reopen = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "ACTIVE"},
        headers=role_headers("AGENT", "agent-trans-val"),
    )
    assert r_reopen.status_code == 400, r_reopen.text
