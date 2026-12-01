"""Shared E2E fixtures for PropTech GIS Portal (opaque-box HTTP + Playwright)."""

from __future__ import annotations

import hashlib
import hmac
import os
import time
from typing import Callable, Generator

import httpx
import pytest
from playwright.sync_api import Browser, Page, sync_playwright


def ensure_service_up(url: str, name: str) -> None:
    """Probe a live service URL; fail fast unless E2E_SKIP_IF_DOWN=1."""
    try:
        resp = httpx.get(url, timeout=2.0, follow_redirects=True)
        if resp.status_code >= 500:
            raise httpx.RequestError(f"HTTP {resp.status_code} from {url}")
    except httpx.RequestError as exc:
        if os.getenv("E2E_SKIP_IF_DOWN") == "1":
            pytest.skip(f"[E2E_SKIPPED_DOWN] {name} at {url} unreachable: {exc}")
        pytest.fail(f"[E2E_CONNECTION_ERROR] Service {name} at {url} unreachable: {exc}")


@pytest.fixture(scope="session")
def web_url() -> str:
    return os.getenv("WEB_URL", "http://localhost:3000").rstrip("/")


@pytest.fixture(scope="session")
def core_api_url() -> str:
    return os.getenv("CORE_API_URL", "http://localhost:8080").rstrip("/")


@pytest.fixture(scope="session")
def ai_api_url() -> str:
    return os.getenv("AI_API_URL", "http://localhost:8000").rstrip("/")


@pytest.fixture(scope="session")
def webhook_secret() -> str:
    return os.getenv("WEBHOOK_SECRET", "dev-registry-webhook-secret")


@pytest.fixture(scope="session")
def core_client(core_api_url: str) -> Generator[httpx.Client, None, None]:
    ensure_service_up(f"{core_api_url}/health", "core-api")
    with httpx.Client(base_url=core_api_url, timeout=10.0) as client:
        yield client


@pytest.fixture(scope="session")
def ai_client(ai_api_url: str) -> Generator[httpx.Client, None, None]:
    ensure_service_up(f"{ai_api_url}/health", "ai-api")
    with httpx.Client(base_url=ai_api_url, timeout=10.0) as client:
        yield client


@pytest.fixture(scope="session")
def web_ready(web_url: str) -> str:
    ensure_service_up(web_url, "web")
    return web_url


@pytest.fixture(scope="session")
def browser() -> Generator[Browser, None, None]:
    with sync_playwright() as p:
        launched = p.chromium.launch(
            executable_path="/usr/bin/google-chrome",
            headless=True,
            args=["--no-sandbox", "--disable-dev-shm-usage"],
        )
        yield launched
        launched.close()


@pytest.fixture(scope="function")
def page(browser: Browser, web_ready: str) -> Generator[Page, None, None]:
    context = browser.new_context(viewport={"width": 1440, "height": 900})
    pg = context.new_page()
    pg.set_default_timeout(15000)
    yield pg
    context.close()


@pytest.fixture(scope="function")
def mobile_page(browser: Browser, web_ready: str) -> Generator[Page, None, None]:
    context = browser.new_context(viewport={"width": 390, "height": 844})
    pg = context.new_page()
    pg.set_default_timeout(15000)
    yield pg
    context.close()


@pytest.fixture(scope="session")
def hmac_headers(
    webhook_secret: str,
) -> Callable[[bytes, int, bool], dict[str, str]]:
    """Return a callable generating X-Registry-Signature & X-Registry-Timestamp."""

    def _build(
        body_bytes: bytes,
        ts_offset_sec: int = 0,
        bad_sig: bool = False,
    ) -> dict[str, str]:
        ts = str(int(time.time()) + ts_offset_sec)
        if bad_sig:
            sig_hex = "0" * 64
        else:
            signing_input = ts.encode("utf-8") + b"." + body_bytes
            sig_hex = hmac.new(
                webhook_secret.encode("utf-8"),
                signing_input,
                hashlib.sha256,
            ).hexdigest()
        return {
            "X-Registry-Timestamp": ts,
            "X-Registry-Signature": f"sha256={sig_hex}",
            "Content-Type": "application/json",
        }

    return _build
