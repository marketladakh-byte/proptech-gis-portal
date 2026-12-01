"""Unit tests for NL search parser and Gemini adapter fallback."""

from __future__ import annotations

import asyncio

import httpx
import pytest

from app.agents.nl_parser import (
    DEFAULT_CENTER_LAT,
    DEFAULT_CENTER_LNG,
    DeterministicKoNLPParser,
    GeminiNLParserAdapter,
)


@pytest.mark.parametrize(
    ("query", "expected_region", "expected_lat", "expected_lng"),
    [
        ("오창읍 전세", "오창읍", 36.7128, 127.4342),
        ("청원구 매매", "청원구", 36.7128, 127.4342),
        ("복대동 아파트", "복대동", 36.6422, 127.4278),
        ("흥덕구 월세", "흥덕구", 36.6422, 127.4278),
        ("용암동 전세", "용암동", 36.6184, 127.5031),
        ("상당구 분양", "상당구", 36.6184, 127.5031),
        ("산남동 빌라", "산남동", 36.6119, 127.4682),
        ("서원구 전세", "서원구", 36.6119, 127.4682),
        ("청주시 매매", "청주시", 36.6424, 127.4890),
        ("강남구 전세", "강남구", 37.5172, 127.0473),
        ("전국 안전 매물", "", DEFAULT_CENTER_LAT, DEFAULT_CENTER_LNG),
    ],
)
def test_region_coordinate_mapping(
    query: str, expected_region: str, expected_lat: float, expected_lng: float
) -> None:
    parser = DeterministicKoNLPParser()
    res = asyncio.run(parser.parse(query))
    assert res.region == expected_region
    assert res.center_lat == pytest.approx(expected_lat)
    assert res.center_lng == pytest.approx(expected_lng)


@pytest.mark.parametrize(
    ("query", "expected_deal"),
    [
        ("오창 전세 3억", "JEONSE"),
        ("복대동 반전세", "MONTHLY"),
        ("용암동 월세 5000만", "MONTHLY"),
        ("청주 아파트 매매", "SALE"),
        ("청주 신축 분양", "SALE"),
        ("오창읍 추천 집", ""),
    ],
)
def test_deal_type_detection(query: str, expected_deal: str) -> None:
    parser = DeterministicKoNLPParser()
    res = asyncio.run(parser.parse(query))
    assert res.deal_type == expected_deal


@pytest.mark.parametrize(
    ("query", "expected_krw"),
    [
        ("3억 이하 전세", 300_000_000),
        ("3억 5천 전세", 350_000_000),
        ("3억5000만원 매매", 350_000_000),
        ("5000만원 이하 월세", 50_000_000),
        ("5,000만 보증금", 50_000_000),
        ("2.5억 전세", 250_000_000),
    ],
)
def test_currency_parsing_in_nl_query(query: str, expected_krw: int) -> None:
    parser = DeterministicKoNLPParser()
    res = asyncio.run(parser.parse(query))
    assert res.max_deposit_krw == expected_krw


@pytest.mark.parametrize(
    "query",
    [
        "안전한 전세",
        "안심 전세 매물",
        "전세사기 없는 집",
        "보증보험 가입 가능",
        "HUG 인증 전세",
        "깡통전세 피하기",
    ],
)
def test_safety_keyword_detection(query: str) -> None:
    parser = DeterministicKoNLPParser()
    res = asyncio.run(parser.parse(query))
    assert res.safety_only is True


def test_gemini_adapter_falls_back_on_network_error(monkeypatch: pytest.MonkeyPatch) -> None:
    async def fail_post(*args, **kwargs):
        raise httpx.ConnectError("simulated network failure")

    monkeypatch.setattr(httpx.AsyncClient, "post", fail_post)

    adapter = GeminiNLParserAdapter(api_key="dummy-test-key", model="gemini-2.0-flash")
    res = asyncio.run(adapter.parse("오창읍 3억 안전 전세"))
    assert res.engine == "deterministic-ko-nlp"
    assert res.region == "오창읍"
    assert res.deal_type == "JEONSE"
    assert res.max_deposit_krw == 300_000_000
    assert res.safety_only is True
