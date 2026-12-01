"""Tier 1 API tests for RBAC, HMAC Webhooks & Loan/Fee Tools (Area A5)."""

from __future__ import annotations

import json
import uuid
from typing import Callable

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import CHEONGJU_BBOX, make_b2b_payload, make_c2c_payload

pytestmark = [pytest.mark.tier1, pytest.mark.api]


@pytest.mark.parametrize("role", ["BUYER", "OWNER", "AGENT", "ADMIN"])
def test_t1_rbac_all_roles_allowed_map_search(
    core_client: httpx.Client,
    role: str,
) -> None:
    """BUYER, OWNER, AGENT, and ADMIN can all query the viewport map search."""
    resp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 14},
        headers=role_headers(role),
    )
    assert resp.status_code == 200, resp.text


def test_t1_rbac_agent_allowed_b2b_create(core_client: httpx.Client) -> None:
    """AGENT role is permitted to create B2B_AGENT listings."""
    payload = make_b2b_payload(dong_ho=f"R1-{uuid.uuid4().hex[:6]}호")
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-rbac-1"),
    )
    assert resp.status_code == 201, resp.text


def test_t1_rbac_owner_allowed_c2c_create(core_client: httpx.Client) -> None:
    """OWNER role is permitted to create C2C_OWNER listings."""
    payload = make_c2c_payload(dong_ho=f"R2-{uuid.uuid4().hex[:6]}호")
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("OWNER", "owner-rbac-1"),
    )
    assert resp.status_code == 201, resp.text


def test_t1_valid_hmac_webhook_recalculates_safety(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Valid HMAC-SHA256 registry-change webhook returns 200 and recalculates safety."""
    dong_ho = f"W1-{uuid.uuid4().hex[:6]}호"
    payload = make_b2b_payload(
        dong_ho=dong_ho,
        deposit_krw=200_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=400_000_000,
    )
    created = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-wh-1"),
    )
    assert created.status_code == 201, created.text
    listing_id = created.json()["id"]

    webhook_body = json.dumps(
        {
            "pnu": payload["pnu"],
            "dong_ho": dong_ho,
            "change_type": "SEIZURE_REGISTERED",
            "new_senior_debt_krw": 150_000_000,
            "has_seizure_or_trust": True,
        }
    ).encode("utf-8")

    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=webhook_body,
        headers=hmac_headers(webhook_body, 0, False),
    )
    assert resp.status_code == 200, resp.text
    res_json = resp.json()
    assert res_json.get("updated_listings", 0) >= 1

    detail = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail.status_code == 200, detail.text
    assert detail.json()["safety_report"]["safety_grade"] == "DANGER"


def test_t1_tools_loan_fee_calc_returns_breakdown(core_client: httpx.Client) -> None:
    """POST /api/v1/tools/loan-fee-calc computes loan principal, monthly payment, and brokerage fee."""
    resp = core_client.post(
        "/api/v1/tools/loan-fee-calc",
        json={
            "deal_type": "JEONSE",
            "deposit_krw": 300_000_000,
            "ltv_ratio": 0.80,
            "annual_interest_rate": 0.038,
            "term_years": 2,
        },
        headers=role_headers("BUYER"),
    )
    assert resp.status_code == 200, resp.text
    data = resp.json()
    assert data["max_loan_krw"] == 240_000_000
    assert data["estimated_monthly_interest_krw"] > 0
    assert data["brokerage_fee_krw"] > 0
