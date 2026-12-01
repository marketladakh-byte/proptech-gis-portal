"""Tier 1 API tests for Safety Traffic Light grading rules (Area A3)."""

from __future__ import annotations

import uuid

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import make_b2b_payload

pytestmark = [pytest.mark.tier1, pytest.mark.api]


def _create_with_safety(
    core_client: httpx.Client,
    **overrides: object,
) -> dict:
    payload = make_b2b_payload(
        dong_ho=f"S-{uuid.uuid4().hex[:6]}호",
        **overrides,
    )
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-safety-t1"),
    )
    assert resp.status_code == 201, resp.text
    listing_id = resp.json()["id"]
    detail = core_client.get(f"/api/v1/listings/{listing_id}")
    assert detail.status_code == 200, detail.text
    return detail.json()


def test_t1_safety_safe_grade_hug_eligible_zero_senior_debt(
    core_client: httpx.Client,
) -> None:
    """Low RiskRatio (<= 0.70), zero senior debt, within HUG limit => SAFE."""
    detail = _create_with_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=200_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=400_000_000,
        official_price_krw=250_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    report = detail["safety_report"]
    assert report["safety_grade"] == "SAFE"
    assert report["risk_ratio"] <= 0.70
    assert report["hug_eligible"] is True


def test_t1_safety_caution_grade_moderate_risk_ratio(
    core_client: httpx.Client,
) -> None:
    """0.70 < RiskRatio <= 0.80 => CAUTION."""
    # (0 + 300M) / 400M = 0.75
    detail = _create_with_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=300_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=400_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    report = detail["safety_report"]
    assert report["safety_grade"] == "CAUTION"
    assert 0.70 < report["risk_ratio"] <= 0.80


def test_t1_safety_caution_grade_with_senior_debt_gt_zero(
    core_client: httpx.Client,
) -> None:
    """Even when RiskRatio <= 0.70, senior_debt > 0 triggers CAUTION."""
    # (50M + 150M) / 400M = 0.50, but senior_debt > 0
    detail = _create_with_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=150_000_000,
        senior_debt_krw=50_000_000,
        avm_estimated_krw=400_000_000,
        official_price_krw=250_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    report = detail["safety_report"]
    assert report["safety_grade"] == "CAUTION"
    assert report["risk_ratio"] <= 0.70


def test_t1_safety_danger_grade_high_risk_ratio(
    core_client: httpx.Client,
) -> None:
    """RiskRatio > 0.80 => DANGER."""
    # (100M + 260M) / 400M = 0.90
    detail = _create_with_safety(
        core_client,
        deal_type="JEONSE",
        deposit_krw=260_000_000,
        senior_debt_krw=100_000_000,
        avm_estimated_krw=400_000_000,
        official_price_krw=300_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    report = detail["safety_report"]
    assert report["safety_grade"] == "DANGER"
    assert report["risk_ratio"] > 0.80


def test_t1_safety_sale_vs_jeonse_risk_ratio_formula(
    core_client: httpx.Client,
) -> None:
    """SALE uses senior_debt / AVM while JEONSE uses (senior_debt + deposit) / AVM."""
    common = dict(
        deposit_krw=360_000_000,
        senior_debt_krw=0,
        avm_estimated_krw=400_000_000,
        official_price_krw=350_000_000,
        is_illegal_building=False,
        has_seizure_or_trust=False,
        owner_matched=True,
    )
    sale_detail = _create_with_safety(core_client, deal_type="SALE", **common)
    jeonse_detail = _create_with_safety(core_client, deal_type="JEONSE", **common)

    assert sale_detail["safety_report"]["risk_ratio"] == pytest.approx(0.0, abs=1e-6)
    assert sale_detail["safety_report"]["safety_grade"] == "SAFE"

    assert jeonse_detail["safety_report"]["risk_ratio"] == pytest.approx(0.90, abs=1e-4)
    assert jeonse_detail["safety_report"]["safety_grade"] == "DANGER"
