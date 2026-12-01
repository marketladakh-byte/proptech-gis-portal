"""End-to-end API tests exercising FastAPI routes with TestClient."""

from __future__ import annotations

import pytest
from fastapi.testclient import TestClient

from app.main import app


@pytest.fixture()
def client() -> TestClient:
    return TestClient(app)


def test_health_endpoint(client: TestClient) -> None:
    resp = client.get("/health")
    assert resp.status_code == 200
    data = resp.json()
    assert data == {"status": "ok", "service": "ai-gis-pipeline"}


def test_nl_parse_ochang_safe_jeonse(client: TestClient, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("GEMINI_API_KEY", raising=False)
    from app.db.config import get_settings

    get_settings.cache_clear()
    resp = client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "오창읍 3억 5천 이하 보증보험 되는 안전 전세", "user_budget_krw": 200_000_000},
    )
    assert resp.status_code == 200
    data = resp.json()
    assert data["region"] == "오창읍"
    assert data["deal_type"] == "JEONSE"
    assert data["max_deposit_krw"] == 350_000_000
    assert data["safety_only"] is True
    assert data["center_lat"] == pytest.approx(36.7128)
    assert data["center_lng"] == pytest.approx(127.4342)
    assert data["engine"] == "deterministic-ko-nlp"


def test_nl_parse_fallback_to_user_budget(client: TestClient, monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.delenv("GEMINI_API_KEY", raising=False)
    from app.db.config import get_settings

    get_settings.cache_clear()
    resp = client.post(
        "/api/v1/ai/nl-parse",
        json={"query": "복대동 반전세 추천", "user_budget_krw": 180_000_000},
    )
    assert resp.status_code == 200
    data = resp.json()
    assert data["region"] == "복대동"
    assert data["deal_type"] == "MONTHLY"
    assert data["max_deposit_krw"] == 180_000_000
    assert data["safety_only"] is False
    assert data["center_lat"] == pytest.approx(36.6422)
    assert data["center_lng"] == pytest.approx(127.4278)


@pytest.mark.parametrize("bad_query", ["", "   ", "\t\n"])
def test_nl_parse_empty_query_returns_400(client: TestClient, bad_query: str) -> None:
    resp = client.post("/api/v1/ai/nl-parse", json={"query": bad_query})
    assert resp.status_code == 400
    body = resp.json()
    assert isinstance(body["detail"], str)
    assert len(body["detail"]) > 0


def test_avm_estimate_valid_request(client: TestClient) -> None:
    payload = {
        "region": "오창읍",
        "exclusive_area_sqm": 84.97,
        "floor": 15,
        "total_floors": 39,
        "built_year": 2018,
        "official_price_krw": 310_000_000,
        "recent_trade_krw": 450_000_000,
    }
    resp = client.post("/api/v1/ai/avm/estimate", json=payload)
    assert resp.status_code == 200
    data = resp.json()
    assert data["hug_max_deposit_krw"] == int(310_000_000 * 1.26)
    assert data["confidence_low_krw"] < data["estimated_price_krw"] < data["confidence_high_krw"]
    expected_pyeong_price = int(data["estimated_price_krw"] / (84.97 / 3.305785))
    assert data["price_per_pyeong_krw"] == expected_pyeong_price
    assert data["model_version"].startswith("avm-")


@pytest.mark.parametrize(
    "bad_payload",
    [
        {
            "region": "오창읍",
            "exclusive_area_sqm": 0,
            "floor": 5,
            "total_floors": 10,
            "built_year": 2018,
            "official_price_krw": 300_000_000,
            "recent_trade_krw": 0,
        },
        {
            "region": "오창읍",
            "exclusive_area_sqm": 84.0,
            "floor": 12,
            "total_floors": 10,
            "built_year": 2018,
            "official_price_krw": 300_000_000,
            "recent_trade_krw": 0,
        },
        {
            "region": "오창읍",
            "exclusive_area_sqm": 84.0,
            "floor": 0,
            "total_floors": 10,
            "built_year": 2018,
            "official_price_krw": 300_000_000,
            "recent_trade_krw": 0,
        },
    ],
)
def test_avm_estimate_invalid_returns_400(client: TestClient, bad_payload: dict) -> None:
    resp = client.post("/api/v1/ai/avm/estimate", json=bad_payload)
    assert resp.status_code == 400
    assert isinstance(resp.json()["detail"], str)


def test_b2b_copy_filters_prohibited_terms(client: TestClient) -> None:
    payload = {
        "title": "무조건 100% 안전 오창 롯데캐슬 급매물 독점",
        "features": ["확정 수익 가능", "남향 로열층", "원금 보장 물건"],
        "deal_type": "JEONSE",
        "area_sqm": 84.97,
        "deposit_krw": 280_000_000,
    }
    resp = client.post("/api/v1/ai/b2b/copy", json=payload)
    assert resp.status_code == 200
    data = resp.json()
    assert data["filtered_terms"] == ["무조건", "100% 안전", "급매물 독점", "확정 수익", "원금 보장"]
    for term in data["filtered_terms"]:
        assert term not in data["copy"]
    assert "남향 로열층" in data["copy"]
    assert "전세" in data["copy"]
    assert "2억 8,000만원" in data["copy"]


def test_b2b_copy_invalid_deal_type_returns_400(client: TestClient) -> None:
    payload = {
        "title": "깨끗한 매물",
        "features": ["주차 가능"],
        "deal_type": "INVALID_TYPE",
        "area_sqm": 59.9,
        "deposit_krw": 100_000_000,
    }
    resp = client.post("/api/v1/ai/b2b/copy", json=payload)
    assert resp.status_code == 400
    assert isinstance(resp.json()["detail"], str)
