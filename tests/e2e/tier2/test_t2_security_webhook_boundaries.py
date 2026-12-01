"""Tier 2 boundary tests for HMAC Webhooks, RBAC & Watch Auto-Cancel (Area A5)."""

from __future__ import annotations

import json
import uuid
from typing import Callable

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import VALID_PNU_OCHANG, make_b2b_payload

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def _sample_webhook_body() -> bytes:
    return json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": "101동 1201호",
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 50_000_000,
            "has_seizure_or_trust": False,
        }
    ).encode("utf-8")


def test_t2_webhook_invalid_hmac_signature_returns_401_or_403(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Tampered/invalid X-Registry-Signature is rejected with 401 or 403."""
    body = _sample_webhook_body()
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=body,
        headers=hmac_headers(body, 0, True),
    )
    assert resp.status_code in (401, 403), resp.text


def test_t2_webhook_missing_signature_header_returns_401_or_403(
    core_client: httpx.Client,
) -> None:
    """Missing X-Registry-Signature header is rejected with 401 or 403."""
    body = _sample_webhook_body()
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=body,
        headers={"Content-Type": "application/json"},
    )
    assert resp.status_code in (401, 403), resp.text


def test_t2_webhook_expired_timestamp_replay_window_returns_401_or_403(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Timestamp older than 5-minute replay window (-360s) is rejected with 401 or 403."""
    body = _sample_webhook_body()
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=body,
        headers=hmac_headers(body, -360, False),
    )
    assert resp.status_code in (401, 403), resp.text


def test_t2_rbac_buyer_cannot_post_b2b_listing_returns_403(
    core_client: httpx.Client,
) -> None:
    """BUYER role is forbidden from creating B2B_AGENT listings (403)."""
    payload = make_b2b_payload(dong_ho=f"RB1-{uuid.uuid4().hex[:6]}호")
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("BUYER", "buyer-forbidden-1"),
    )
    assert resp.status_code == 403, resp.text


def test_t2_rbac_owner_cannot_post_b2b_listing_returns_403(
    core_client: httpx.Client,
) -> None:
    """OWNER role is forbidden from creating B2B_AGENT listings (403)."""
    payload = make_b2b_payload(dong_ho=f"RB2-{uuid.uuid4().hex[:6]}호")
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("OWNER", "owner-forbidden-1"),
    )
    assert resp.status_code == 403, resp.text


def test_t2_watch_auto_cancel_when_active_listings_drop_to_zero(
    core_client: httpx.Client,
) -> None:
    """Registry watch stays active while >=1 listing is ACTIVE and auto-cancels at 0."""
    dong_ho = f"WC-{uuid.uuid4().hex[:6]}호"
    p1 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00301")
    p2 = make_b2b_payload(dong_ho=dong_ho, agency_license_no="43114-2025-00302")

    r1 = core_client.post(
        "/api/v1/listings",
        json=p1,
        headers=role_headers("AGENT", "agent-wc-1"),
    )
    r2 = core_client.post(
        "/api/v1/listings",
        json=p2,
        headers=role_headers("AGENT", "agent-wc-2"),
    )
    assert r1.status_code == 201, r1.text
    assert r2.status_code == 201, r2.text
    id1, id2 = r1.json()["id"], r2.json()["id"]

    # First listing SOLD -> second listing still ACTIVE, watch remains active
    s1 = core_client.patch(
        f"/api/v1/listings/{id1}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-wc-1"),
    )
    assert s1.status_code == 200, s1.text
    assert s1.json()["registry_unsubscribed"] is False

    # Second listing SOLD -> 0 active listings left, watch auto-canceled
    s2 = core_client.patch(
        f"/api/v1/listings/{id2}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-wc-2"),
    )
    assert s2.status_code == 200, s2.text
    assert s2.json()["registry_unsubscribed"] is True
