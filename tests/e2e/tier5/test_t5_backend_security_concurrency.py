"""Tier 5 Adversarial White-Box Backend, Security & Concurrency Tests.

Targets live Core API (http://localhost:8080) and AI API (http://localhost:8000)
using opaque-box HTTP calls informed by white-box inspection of apps/core-api/internal/.
"""

from __future__ import annotations

import base64
import concurrent.futures
import hashlib
import hmac
import json
import time
import uuid
from typing import Callable

import httpx
import pytest

from helpers.api_client import role_headers
from helpers.seed_data import CHEONGJU_BBOX, OCHANG_CENTER, VALID_PNU_OCHANG, make_b2b_payload

pytestmark = [pytest.mark.tier2, pytest.mark.api]


def _make_jwt(secret: str, user_id: str, role: str, exp_offset_sec: int = 3600) -> str:
    header = base64.urlsafe_b64encode(b'{"alg":"HS256","typ":"JWT"}').rstrip(b"=").decode("ascii")
    payload_obj = {
        "sub": user_id,
        "user_id": user_id,
        "role": role,
        "exp": int(time.time()) + exp_offset_sec,
    }
    payload = (
        base64.urlsafe_b64encode(json.dumps(payload_obj).encode("utf-8"))
        .rstrip(b"=")
        .decode("ascii")
    )
    signing_input = f"{header}.{payload}".encode("ascii")
    sig = base64.urlsafe_b64encode(
        hmac.new(secret.encode("utf-8"), signing_input, hashlib.sha256).digest()
    ).rstrip(b"=").decode("ascii")
    return f"{header}.{payload}.{sig}"


# ---------------------------------------------------------------------------
# 1. SQL Injection, Malformed Inputs & Boundary Validation
# ---------------------------------------------------------------------------


@pytest.mark.parametrize(
    "sqli_payload",
    [
        "' OR '1'='1",
        "'; DROP TABLE listings; --",
        "%' UNION SELECT id::text, email, '', '', '', '', '', 0, 0, '', '', 0, 0, 0, 0, '', '', '', '', '', '' FROM users --",
        "오창' AND 1=CAST((SELECT version()) AS INT)--",
    ],
)
def test_t5_sqli_in_viewport_region_and_nl_search_safe(
    core_client: httpx.Client,
    sqli_payload: str,
) -> None:
    """Parameterized queries prevent SQLi in viewport region filter and NL search."""
    r_vp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 14, "region": sqli_payload},
    )
    assert r_vp.status_code == 200, f"Unexpected status {r_vp.status_code}: {r_vp.text}"
    assert "SQLSTATE" not in r_vp.text and "syntax error" not in r_vp.text.lower()

    r_nl = core_client.post(
        "/api/v1/search/nl",
        json={"query": sqli_payload},
    )
    assert r_nl.status_code == 200, f"Unexpected status {r_nl.status_code}: {r_nl.text}"
    assert "SQLSTATE" not in r_nl.text and "syntax error" not in r_nl.text.lower()


@pytest.mark.parametrize("bad_id", ["not-a-uuid", "12345", "'; DROP TABLE listings;--", "00000000-0000-0000-0000-00000000000Z"])
def test_t5_malformed_uuid_returns_400(core_client: httpx.Client, bad_id: str) -> None:
    """Malformed listing UUIDs in GET and PATCH return 400 Bad Request, never 500."""
    r_get = core_client.get(f"/api/v1/listings/{bad_id}")
    assert r_get.status_code == 400, r_get.text

    r_patch = core_client.patch(
        f"/api/v1/listings/{bad_id}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-uuid-check"),
    )
    assert r_patch.status_code == 400, r_patch.text


def test_t5_negative_deposit_rent_and_zero_area_returns_400(core_client: httpx.Client) -> None:
    """Negative deposit_krw, negative monthly_rent_krw, or zero exclusive_area_sqm return 400."""
    base = make_b2b_payload(dong_ho=f"NEG-{uuid.uuid4().hex[:6]}호")

    for field, bad_val in [
        ("deposit_krw", -1),
        ("monthly_rent_krw", -50_000),
        ("exclusive_area_sqm", 0),
        ("exclusive_area_sqm", -12.5),
    ]:
        payload = {**base, field: bad_val}
        resp = core_client.post(
            "/api/v1/listings",
            json=payload,
            headers=role_headers("AGENT", "agent-neg-val"),
        )
        assert resp.status_code == 400, f"Expected 400 for {field}={bad_val}, got {resp.status_code}: {resp.text}"


def test_t5_nan_and_inf_bbox_or_radius_rejected_400(core_client: httpx.Client) -> None:
    """NaN/Inf in spatial query params must return 400, never bypass checks and cause 500."""
    r_vp = core_client.get(
        "/api/v1/listings/viewport",
        params={"sw_lat": "NaN", "sw_lng": "NaN", "ne_lat": "NaN", "ne_lng": "NaN", "zoom": 14},
    )
    assert r_vp.status_code == 400, f"NaN bbox bypassed validation: {r_vp.status_code} {r_vp.text}"

    r_rad_nan = core_client.get(
        "/api/v1/listings/radius",
        params={"lat": "NaN", "lng": "127.43", "radius_m": "500"},
    )
    assert r_rad_nan.status_code == 400, f"NaN lat bypassed validation: {r_rad_nan.status_code} {r_rad_nan.text}"

    r_rad_inf = core_client.get(
        "/api/v1/listings/radius",
        params={**OCHANG_CENTER, "radius_m": "Inf"},
    )
    assert r_rad_inf.status_code == 400, f"Inf radius bypassed validation: {r_rad_inf.status_code} {r_rad_inf.text}"


def test_t5_extreme_lat_lng_on_create_listing_rejected_400(core_client: httpx.Client) -> None:
    """Out-of-range WGS84 coordinates (lat=999, lng=-999) on POST /listings should be rejected 400."""
    payload = make_b2b_payload(
        dong_ho=f"EXT-{uuid.uuid4().hex[:6]}호",
        lat=999.0,
        lng=-999.0,
    )
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-coord-val"),
    )
    assert resp.status_code == 400, f"Extreme lat/lng accepted: {resp.status_code} {resp.text}"


def test_t5_negative_senior_debt_on_create_listing_rejected_400(core_client: httpx.Client) -> None:
    """Negative senior_debt_krw can artificially lower risk_ratio and must be rejected with 400."""
    payload = make_b2b_payload(
        dong_ho=f"DEBT-{uuid.uuid4().hex[:6]}호",
        senior_debt_krw=-500_000_000,
    )
    resp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers=role_headers("AGENT", "agent-debt-val"),
    )
    assert resp.status_code == 400, f"Negative senior_debt_krw accepted: {resp.status_code} {resp.text}"


def test_t5_oversized_webhook_payload_rejected(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Webhook endpoint enforces 1MB LimitReader and rejects oversized (>1.5MB) payloads."""
    oversized = json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": "101동 1201호",
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 50_000_000,
            "has_seizure_or_trust": False,
            "padding": "A" * (1_500_000),
        }
    ).encode("utf-8")
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=oversized,
        headers=hmac_headers(oversized, 0, False),
    )
    assert resp.status_code in (400, 401, 413), resp.text


# ---------------------------------------------------------------------------
# 2. HMAC Webhook Security Edge Cases
# ---------------------------------------------------------------------------


def test_t5_webhook_body_tampering_1byte_rejected_401(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Changing even 1 byte of the signed body invalidates the HMAC-SHA256 signature."""
    body_orig = json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": "101동 1201호",
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 50_000_000,
            "has_seizure_or_trust": False,
        }
    ).encode("utf-8")
    headers = hmac_headers(body_orig, 0, False)
    body_tampered = body_orig.replace(b"50000000", b"50000001")
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=body_tampered,
        headers=headers,
    )
    assert resp.status_code == 401, resp.text


def test_t5_webhook_future_timestamp_beyond_window_rejected_401(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Future timestamp > +300s (+360s) is rejected by ValidateTimestampWindow."""
    body = json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": "101동 1201호",
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 10_000_000,
            "has_seizure_or_trust": False,
        }
    ).encode("utf-8")
    resp = core_client.post(
        "/api/v1/webhooks/registry-change",
        content=body,
        headers=hmac_headers(body, +360, False),
    )
    assert resp.status_code == 401, resp.text


def test_t5_webhook_replay_same_signed_payload_rejected_without_nonce(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Replaying the exact same signed webhook payload twice should be blocked (401/409)."""
    dong_ho = f"RPL-{uuid.uuid4().hex[:6]}호"
    create_resp = core_client.post(
        "/api/v1/listings",
        json=make_b2b_payload(dong_ho=dong_ho),
        headers=role_headers("AGENT", "agent-replay-test"),
    )
    assert create_resp.status_code == 201, create_resp.text

    body = json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": dong_ho,
            "change_type": "MORTGAGE_ADDED",
            "new_senior_debt_krw": 80_000_000,
            "has_seizure_or_trust": False,
        }
    ).encode("utf-8")
    headers = hmac_headers(body, 0, False)

    r1 = core_client.post("/api/v1/webhooks/registry-change", content=body, headers=headers)
    assert r1.status_code == 200, r1.text

    r2 = core_client.post("/api/v1/webhooks/registry-change", content=body, headers=headers)
    assert r2.status_code in (401, 409), (
        f"Webhook replay within 5m window succeeded without nonce/dedup protection: {r2.status_code} {r2.text}"
    )


# ---------------------------------------------------------------------------
# 3. RBAC & IDOR Privilege Escalation
# ---------------------------------------------------------------------------


def test_t5_rbac_unauthenticated_and_expired_jwt_rejected_401(core_client: httpx.Client) -> None:
    """Unauthenticated, invalid JWT, expired JWT, and invalid X-User-Role return 401."""
    payload = make_b2b_payload(dong_ho=f"AUTH-{uuid.uuid4().hex[:6]}호")

    r_noauth = core_client.post("/api/v1/listings", json=payload)
    assert r_noauth.status_code == 401, r_noauth.text

    r_badjwt = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers={"Authorization": "Bearer invalid.jwt.token"},
    )
    assert r_badjwt.status_code == 401, r_badjwt.text

    expired_jwt = _make_jwt("dev-proptech-jwt-secret", "u-exp", "AGENT", exp_offset_sec=-120)
    r_exp = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers={"Authorization": f"Bearer {expired_jwt}"},
    )
    assert r_exp.status_code == 401, r_exp.text

    r_badrole = core_client.post(
        "/api/v1/listings",
        json=payload,
        headers={"X-User-Role": "SUPERADMIN"},
    )
    assert r_badrole.status_code == 401, r_badrole.text


def test_t5_rbac_buyer_cannot_patch_listing_status_403(core_client: httpx.Client) -> None:
    """BUYER role is forbidden from updating any listing status (403)."""
    r_create = core_client.post(
        "/api/v1/listings",
        json=make_b2b_payload(dong_ho=f"BYR-{uuid.uuid4().hex[:6]}호"),
        headers=role_headers("AGENT", "agent-owner-1"),
    )
    assert r_create.status_code == 201, r_create.text
    listing_id = r_create.json()["id"]

    r_patch = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "HIDDEN"},
        headers=role_headers("BUYER", "buyer-escalate-1"),
    )
    assert r_patch.status_code == 403, r_patch.text


def test_t5_idor_cross_agent_cannot_modify_other_listing_status_403(
    core_client: httpx.Client,
) -> None:
    """An unrelated AGENT/OWNER must not be able to mark another user's listing SOLD (IDOR)."""
    r_create = core_client.post(
        "/api/v1/listings",
        json=make_b2b_payload(dong_ho=f"IDOR-{uuid.uuid4().hex[:6]}호"),
        headers=role_headers("AGENT", "agent-victim-001"),
    )
    assert r_create.status_code == 201, r_create.text
    listing_id = r_create.json()["id"]

    r_patch = core_client.patch(
        f"/api/v1/listings/{listing_id}/status",
        json={"status": "SOLD"},
        headers=role_headers("AGENT", "agent-attacker-999"),
    )
    assert r_patch.status_code == 403, (
        f"IDOR: unrelated agent modified another agent's listing status: {r_patch.status_code} {r_patch.text}"
    )


# ---------------------------------------------------------------------------
# 4. PII & Internal Error Leakage Checks
# ---------------------------------------------------------------------------


def test_t5_no_encrypted_pii_or_secrets_in_api_responses(core_client: httpx.Client) -> None:
    """Public listing endpoints must never expose encrypted snapshots, phone numbers, or keys."""
    r_vp = core_client.get(
        "/api/v1/listings/viewport",
        params={**CHEONGJU_BBOX, "zoom": 14},
    )
    assert r_vp.status_code == 200, r_vp.text
    listings = r_vp.json().get("listings") or []
    assert len(listings) > 0
    first_id = listings[0]["id"]

    r_det = core_client.get(f"/api/v1/listings/{first_id}")
    assert r_det.status_code == 200, r_det.text

    forbidden_substrings = [
        "phone_encrypted",
        "encrypted_rights_snapshot",
        "pii_encryption_key",
        "jwt_secret",
        "webhook_secret",
        "dev-proptech",
    ]
    combined = (r_vp.text + "\n" + r_det.text).lower()
    for s in forbidden_substrings:
        assert s not in combined, f"Sensitive field/secret leaked in API response: {s}"


# ---------------------------------------------------------------------------
# 5. Concurrency & Redis Cache Invalidation Under Race Conditions
# ---------------------------------------------------------------------------


def test_t5_concurrent_duplicate_listing_creation_race(core_client: httpx.Client) -> None:
    """8 concurrent POST /listings for the same (pnu, dong_ho, deal_type) must not race/500."""
    dong_ho = f"RACE-{uuid.uuid4().hex[:6]}호"

    def _create(idx: int) -> httpx.Response:
        payload = make_b2b_payload(
            dong_ho=dong_ho,
            agency_license_no=f"43114-2025-9{idx:04d}",
        )
        return httpx.post(
            f"{core_client.base_url}/api/v1/listings",
            json=payload,
            headers=role_headers("AGENT", f"agent-race-{idx}"),
            timeout=10.0,
        )

    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        responses = list(pool.map(_create, range(8)))

    for r in responses:
        assert r.status_code == 201, f"Concurrent create failed: {r.status_code} {r.text}"

    bodies = [r.json() for r in responses]
    unit_ids = {b["unit_id"] for b in bodies}
    dedup_keys = {b["dedup_key"] for b in bodies}
    listing_ids = {b["id"] for b in bodies}

    assert len(unit_ids) == 1, f"Duplicate property_units created under race: {unit_ids}"
    assert len(dedup_keys) == 1
    assert len(listing_ids) == 8


def test_t5_concurrent_webhook_and_read_invalidates_redis_cache(
    core_client: httpx.Client,
    hmac_headers: Callable[[bytes, int, bool], dict[str, str]],
) -> None:
    """Webhook update must update DB + overwrite Redis cache even under concurrent reads."""
    dong_ho = f"CCH-{uuid.uuid4().hex[:6]}호"
    r_create = core_client.post(
        "/api/v1/listings",
        json=make_b2b_payload(dong_ho=dong_ho, senior_debt_krw=0),
        headers=role_headers("AGENT", "agent-cache-1"),
    )
    assert r_create.status_code == 201, r_create.text
    assert r_create.json()["safety_grade"] == "SAFE"
    listing_id = r_create.json()["id"]

    wh_body = json.dumps(
        {
            "pnu": VALID_PNU_OCHANG,
            "dong_ho": dong_ho,
            "change_type": "SEIZURE_ADDED",
            "new_senior_debt_krw": 0,
            "has_seizure_or_trust": True,
        }
    ).encode("utf-8")
    wh_hdrs = hmac_headers(wh_body, 0, False)

    def _fire_webhook() -> httpx.Response:
        return httpx.post(
            f"{core_client.base_url}/api/v1/webhooks/registry-change",
            content=wh_body,
            headers=wh_hdrs,
            timeout=10.0,
        )

    def _read_listing(_: int) -> httpx.Response:
        return httpx.get(f"{core_client.base_url}/api/v1/listings/{listing_id}", timeout=10.0)

    with concurrent.futures.ThreadPoolExecutor(max_workers=6) as pool:
        wh_future = pool.submit(_fire_webhook)
        read_futures = [pool.submit(_read_listing, i) for i in range(5)]
        wh_resp = wh_future.result()
        read_resps = [f.result() for f in read_futures]

    assert wh_resp.status_code == 200, wh_resp.text
    assert wh_resp.json()["new_safety_grade"] == "DANGER"
    for rr in read_resps:
        assert rr.status_code == 200, rr.text

    # Subsequent read must see DANGER
    r_after = core_client.get(f"/api/v1/listings/{listing_id}")
    assert r_after.status_code == 200
    assert r_after.json()["safety_grade"] == "DANGER"

    # Subsequent listing creation for the same unit must hit updated Redis cache and inherit DANGER
    r_create2 = core_client.post(
        "/api/v1/listings",
        json=make_b2b_payload(dong_ho=dong_ho, senior_debt_krw=0, agency_license_no="43114-2025-88888"),
        headers=role_headers("AGENT", "agent-cache-2"),
    )
    assert r_create2.status_code == 201, r_create2.text
    assert r_create2.json()["cache_hit"] is True
    assert r_create2.json()["safety_grade"] == "DANGER"
