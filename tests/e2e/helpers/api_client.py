"""Opaque-box HTTP header and HMAC signing helpers."""

from __future__ import annotations

import hashlib
import hmac
import time

VALID_ROLES = {"BUYER", "OWNER", "AGENT", "ADMIN"}


def role_headers(role: str, user_id: str = "e2e-user-1") -> dict[str, str]:
    """Return authorization and role headers for RBAC-protected endpoints."""
    normalized = role.upper()
    if normalized not in VALID_ROLES:
        raise ValueError(f"Unsupported role: {role}")
    return {
        "Authorization": f"Bearer e2e-token-{normalized.lower()}-{user_id}",
        "X-User-Role": normalized,
        "X-User-Id": user_id,
    }


def build_hmac_headers(
    body_bytes: bytes,
    secret: str,
    ts_offset_sec: int = 0,
    bad_sig: bool = False,
) -> dict[str, str]:
    """Build X-Registry-Signature (HMAC-SHA256) and X-Registry-Timestamp headers."""
    ts = str(int(time.time()) + ts_offset_sec)
    if bad_sig:
        sig_hex = "0" * 64
    else:
        signing_input = ts.encode("utf-8") + b"." + body_bytes
        sig_hex = hmac.new(
            secret.encode("utf-8"),
            signing_input,
            hashlib.sha256,
        ).hexdigest()
    return {
        "X-Registry-Timestamp": ts,
        "X-Registry-Signature": f"sha256={sig_hex}",
        "Content-Type": "application/json",
    }
