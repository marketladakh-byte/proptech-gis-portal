"""B2B Compliant AI Copywriter filtering prohibited exaggerated terms under 공인중개사법."""

from __future__ import annotations

import re
from dataclasses import dataclass
from typing import Literal

from app.etl.normalizer import format_korean_price_krw, sqm_to_pyeong

DealType = Literal["SALE", "JEONSE", "MONTHLY"]

_DEAL_TYPE_KO: dict[DealType, str] = {
    "SALE": "매매",
    "JEONSE": "전세",
    "MONTHLY": "월세",
}

# Prohibited exaggerated / false-advertising terms under 공인중개사법 (ordered longest-first for matching)
PROHIBITED_TERMS: tuple[str, ...] = tuple(
    sorted(
        [
            "무조건",
            "100% 안전",
            "100%안전",
            "100% 보장",
            "100%보장",
            "최고 수익 보장",
            "최고수익보장",
            "시세차익 보장",
            "시세차익보장",
            "확정 수익",
            "확정수익",
            "급매물 독점",
            "급매물독점",
            "원금 보장",
            "원금보장",
            "완벽 보장",
            "완벽보장",
            "초특급",
            "최고급",
            "절대",
            "독점",
        ],
        key=len,
        reverse=True,
    )
)


@dataclass(frozen=True, slots=True)
class B2BCopyResult:
    copy: str
    filtered_terms: list[str]


def _sanitize_text(text: str, collected_terms: list[str]) -> str:
    """Strip prohibited terms from text, recording matched terms in order without duplicates."""
    text = re.sub(r"\s+", " ", text).strip()
    # Find all matches with their start positions so filtered_terms preserves appearance order
    matches: list[tuple[int, int, str]] = []
    occupied = [False] * len(text)

    for term in PROHIBITED_TERMS:
        pattern = re.escape(term)
        for m in re.finditer(pattern, text):
            start, end = m.start(), m.end()
            if not any(occupied[start:end]):
                for idx in range(start, end):
                    occupied[idx] = True
                matches.append((start, end, term))

    matches.sort(key=lambda item: item[0])
    for _, _, term in matches:
        if term not in collected_terms:
            collected_terms.append(term)

    if not matches:
        return re.sub(r"\s+", " ", text).strip()

    # Rebuild string skipping matched spans
    parts: list[str] = []
    cursor = 0
    for start, end, _ in matches:
        parts.append(text[cursor:start])
        cursor = end
    parts.append(text[cursor:])

    cleaned = "".join(parts)
    cleaned = re.sub(r"\s+", " ", cleaned).strip()
    cleaned = re.sub(r"^[,./·\-\s]+|[,./·\-\s]+$", "", cleaned).strip()
    return cleaned


def generate_b2b_copy(
    title: str,
    features: list[str],
    deal_type: DealType,
    area_sqm: float,
    deposit_krw: int,
) -> B2BCopyResult:
    """Generate compliant Korean real-estate marketing copy with prohibited terms removed."""
    filtered_terms: list[str] = []

    clean_title = _sanitize_text(title, filtered_terms)
    clean_features: list[str] = []
    for feat in features:
        sanitized_feat = _sanitize_text(feat, filtered_terms)
        if sanitized_feat:
            clean_features.append(sanitized_feat)

    deal_label = _DEAL_TYPE_KO[deal_type]
    pyeong = sqm_to_pyeong(area_sqm)
    price_text = format_korean_price_krw(deposit_krw)

    headline = clean_title if clean_title else f"{deal_label} 추천 매물"
    lines = [
        f"[{deal_label}] {headline}",
        f"- 면적: 전용 {area_sqm:.2f}㎡ (약 {pyeong:.1f}평)",
        f"- 금액: {price_text}",
    ]
    if clean_features:
        lines.append(f"- 주요 특징: {', '.join(clean_features)}")
    lines.append("※ 공인중개사법 준수 안내: 등기부등본 및 건축물대장 확인 후 계약 진행을 권장합니다.")

    return B2BCopyResult(
        copy="\n".join(lines),
        filtered_terms=filtered_terms,
    )
