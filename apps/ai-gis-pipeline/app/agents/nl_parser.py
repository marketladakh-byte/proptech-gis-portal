"""Natural language Korean real-estate search parser with Gemini LLM adapter and deterministic fallback."""

from __future__ import annotations

import json
import logging
import re
from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import Literal

import httpx

from app.db.config import get_settings
from app.etl.normalizer import parse_korean_price_krw

logger = logging.getLogger(__name__)

DealTypeOrEmpty = Literal["SALE", "JEONSE", "MONTHLY", ""]

DEFAULT_CENTER_LAT = 36.6424
DEFAULT_CENTER_LNG = 127.4890

# Ordered from most specific (eup/myeon/dong) to broader (sigungu/sido)
REGION_COORDINATES: list[tuple[str, list[str], float, float]] = [
    ("오창읍", ["오창읍", "오창"], 36.7128, 127.4342),
    ("복대동", ["복대동", "복대"], 36.6422, 127.4278),
    ("용암동", ["용암동", "용암"], 36.6184, 127.5031),
    ("산남동", ["산남동", "산남"], 36.6119, 127.4682),
    ("청원구", ["청원구"], 36.7128, 127.4342),
    ("흥덕구", ["흥덕구"], 36.6422, 127.4278),
    ("상당구", ["상당구"], 36.6184, 127.5031),
    ("서원구", ["서원구"], 36.6119, 127.4682),
    ("청주시", ["청주시", "청주"], 36.6424, 127.4890),
    ("강남구", ["강남구", "강남"], 37.5172, 127.0473),
    ("서초구", ["서초구", "서초"], 37.4837, 127.0324),
    ("송파구", ["송파구", "송파", "잠실"], 37.5145, 127.1059),
    ("마포구", ["마포구", "마포"], 37.5663, 126.9014),
    ("분당구", ["분당구", "분당", "판교"], 37.3826, 127.1189),
    ("수원시", ["수원시", "수원"], 37.2636, 127.0286),
    ("대전시", ["대전시", "대전"], 36.3504, 127.3845),
    ("세종시", ["세종시", "세종"], 36.4801, 127.2890),
    ("서울시", ["서울시", "서울"], 37.5665, 126.9780),
]

SAFETY_KEYWORDS: tuple[str, ...] = (
    "안전",
    "안심",
    "전세사기",
    "보증보험",
    "hug",
    "깡통전세",
)

VALID_DEAL_TYPES = {"SALE", "JEONSE", "MONTHLY", ""}


@dataclass(frozen=True, slots=True)
class NLParseResult:
    region: str
    deal_type: DealTypeOrEmpty
    max_deposit_krw: int
    safety_only: bool
    center_lat: float
    center_lng: float
    engine: str


class NLParserAdapter(ABC):
    """Adapter interface for natural language real-estate search parsing."""

    @abstractmethod
    async def parse(self, query: str, user_budget_krw: int = 0) -> NLParseResult:
        """Parse a Korean real-estate search query into structured spatial filters."""


def _lookup_region(text: str) -> tuple[str, float, float]:
    """Find best matching region and coordinates, defaulting to Cheongju center."""
    for canonical, aliases, lat, lng in REGION_COORDINATES:
        for alias in aliases:
            if alias in text:
                return canonical, lat, lng
    return "", DEFAULT_CENTER_LAT, DEFAULT_CENTER_LNG


def _detect_deal_type(text: str) -> DealTypeOrEmpty:
    """Detect deal type from Korean real-estate terms (checking 반전세/월세 before 전세)."""
    if "월세" in text or "반전세" in text:
        return "MONTHLY"
    if "전세" in text:
        return "JEONSE"
    if "매매" in text or "분양" in text:
        return "SALE"
    return ""


def _detect_safety_only(text: str) -> bool:
    """Detect safety/HUG/anti-fraud intent keywords."""
    lowered = text.lower()
    return any(kw in lowered for kw in SAFETY_KEYWORDS)


class DeterministicKoNLPParser(NLParserAdapter):
    """Deterministic Korean real-estate NLP parser fallback."""

    engine_name = "deterministic-ko-nlp"

    async def parse(self, query: str, user_budget_krw: int = 0) -> NLParseResult:
        normalized_query = query.strip()
        region, center_lat, center_lng = _lookup_region(normalized_query)
        deal_type = _detect_deal_type(normalized_query)
        parsed_amount = parse_korean_price_krw(normalized_query)
        max_deposit_krw = parsed_amount if parsed_amount > 0 else max(0, int(user_budget_krw))
        safety_only = _detect_safety_only(normalized_query)

        return NLParseResult(
            region=region,
            deal_type=deal_type,
            max_deposit_krw=max_deposit_krw,
            safety_only=safety_only,
            center_lat=center_lat,
            center_lng=center_lng,
            engine=self.engine_name,
        )


class GeminiNLParserAdapter(NLParserAdapter):
    """Gemini LLM adapter with automatic safe fallback to DeterministicKoNLPParser."""

    def __init__(
        self,
        api_key: str | None = None,
        model: str | None = None,
        timeout_seconds: float | None = None,
        fallback: NLParserAdapter | None = None,
    ) -> None:
        settings = get_settings()
        self.api_key = (api_key if api_key is not None else settings.gemini_api_key).strip()
        self.model = model or settings.gemini_model
        self.timeout_seconds = timeout_seconds or settings.gemini_timeout_seconds
        self.fallback = fallback or DeterministicKoNLPParser()

    async def parse(self, query: str, user_budget_krw: int = 0) -> NLParseResult:
        if not self.api_key:
            return await self.fallback.parse(query, user_budget_krw)

        prompt = (
            "Extract Korean real-estate search filters as JSON with keys: "
            "region (string), deal_type ('SALE'|'JEONSE'|'MONTHLY'|''), "
            "max_deposit_krw (integer KRW), safety_only (boolean), "
            "center_lat (float), center_lng (float). "
            f"User default budget KRW: {max(0, int(user_budget_krw))}. "
            f"Query: {query.strip()}"
        )
        url = (
            f"https://generativelanguage.googleapis.com/v1beta/models/"
            f"{self.model}:generateContent?key={self.api_key}"
        )
        payload = {
            "contents": [{"parts": [{"text": prompt}]}],
            "generationConfig": {"responseMimeType": "application/json", "temperature": 0.0},
        }

        try:
            async with httpx.AsyncClient(timeout=self.timeout_seconds) as client:
                resp = await client.post(url, json=payload)
                resp.raise_for_status()
                body = resp.json()

            text_content = body["candidates"][0]["content"]["parts"][0]["text"]
            # Strip optional markdown code fences if present
            text_content = re.sub(r"^```(?:json)?\s*|\s*```$", "", text_content.strip())
            parsed = json.loads(text_content)

            region = str(parsed.get("region") or "").strip()
            deal_type_raw = str(parsed.get("deal_type") or "").strip().upper()
            deal_type: DealTypeOrEmpty = (
                deal_type_raw if deal_type_raw in VALID_DEAL_TYPES else ""  # type: ignore[assignment]
            )
            max_deposit_krw = max(0, int(parsed.get("max_deposit_krw") or 0))
            if max_deposit_krw == 0 and user_budget_krw > 0:
                max_deposit_krw = int(user_budget_krw)
            safety_only = bool(parsed.get("safety_only", False))

            _, fallback_lat, fallback_lng = _lookup_region(region or query)
            center_lat = float(parsed.get("center_lat") or fallback_lat)
            center_lng = float(parsed.get("center_lng") or fallback_lng)

            return NLParseResult(
                region=region,
                deal_type=deal_type,
                max_deposit_krw=max_deposit_krw,
                safety_only=safety_only,
                center_lat=center_lat,
                center_lng=center_lng,
                engine=self.model,
            )
        except Exception as exc:
            logger.warning("Gemini NL parse failed (%s); falling back to deterministic parser", exc)
            return await self.fallback.parse(query, user_budget_krw)


def get_nl_parser() -> NLParserAdapter:
    """Factory returning the configured NL parser adapter."""
    settings = get_settings()
    if settings.has_gemini_key:
        return GeminiNLParserAdapter(
            api_key=settings.gemini_api_key,
            model=settings.gemini_model,
            timeout_seconds=settings.gemini_timeout_seconds,
        )
    return DeterministicKoNLPParser()
