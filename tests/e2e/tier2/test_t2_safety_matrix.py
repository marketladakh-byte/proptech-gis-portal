"""Tier 2 boundary tests for the 6-Tier Safety Traffic Light Precedence Matrix (Area A3)."""

from __future__ import annotations

import uuid

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import make_b2b_payload

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def _create_and_fetch_safety(
    core_client: httpx.Client,
    **overrides: object,
) -> dict:
    payload = make_b2b_payload(
        dong_ho=f"M-{uuid.uuid4().hex[:6]}호",
        **overrides,
    )
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-matrix"),
    )
    assert resp.status_code == 201, resp.text
    listing_id = resp.json()["id"]
    detail = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail.status_code == 200, detail.text
    return detail.json()["safety_report"]


def test_t2_matrix_tier1_illegal_building_overrides_low_risk_ratio(
    core_client: httpx.Client,
) -> None:
    """Tier 1: is_illegal_building=true overrides low RiskRatio -> DANGER."""
    report = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=100_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=500_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=True,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    assert report["risk_ratio"] <= 0.30
    assert report["safety_grade"] == "DANGER"


def test_t2_matrix_tier2_seizure_or_trust_overrides_low_risk_ratio(
    core_client: httpx.Client,
) -> None:
    """Tier 2: has_seizure_or_trust=true overrides low RiskRatio -> DANGER."""
    report = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=100_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=500_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=True,
        owner_matched=True,
    )
    assert report["risk_ratio"] <= 0.30
    assert report["safety_grade"] == "DANGER"


def test_t2_matrix_tier3_owner_mismatch_forces_danger(
    core_client: httpx.Client,
) -> None:
    """Tier 3: owner_matched=false -> DANGER."""
    report = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=100_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=500_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=False,
    )
    assert report["safety_grade"] == "DANGER"


def test_t2_matrix_tier4_risk_ratio_gt_080_forces_danger(
    core_client: httpx.Client,
) -> None:
    """Tier 4: RiskRatio > 0.80 (e.g., 0.81) -> DANGER."""
    report = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=324_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=400_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    assert report["risk_ratio"] > 0.80
    assert report["safety_grade"] == "DANGER"


def test_t2_matrix_tier5_moderate_risk_and_senior_debt_caution(
    core_client: httpx.Client,
) -> None:
    """Tier 5: 0.70 < RiskRatio <= 0.80 with senior_debt > 0 -> CAUTION."""
    # (40M + 260M) / 400M = 0.75
    report = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=260_000_000,
        senior_debt_krw=40_000_000,
        avm_estimated_krw=400_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    assert 0.70 < report["risk_ratio"] <= 0.80
    assert report["safety_grade"] == "CAUTION"


def test_t2_matrix_tier6_hug_limit_126_percent_boundary(
    core_client: httpx.Client,
) -> None:
    """Tier 6: deposit > official_price * 1.26 marks HUG ineligible while <= 1.26 is eligible."""
    official = 200_000_000
    hug_limit = int(official * 1.26)  # 252,000,000

    within_hug = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=hug_limit,
        senior_debt_krw=0,
        avm_estimated_krw=500_000_000,
        official_price_krw=official,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    over_hug = _create_and_fetch_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=hug_limit + 1_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=500_000_000,
        official_price_krw=official,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    assert within_hug["hug_eligible"] is True
    assert within_hug["safety_grade"] == "SAFE"
    assert over_hug["hug_eligible"] is False
    assert over_hug["safety_grade"] != "SAFE"
