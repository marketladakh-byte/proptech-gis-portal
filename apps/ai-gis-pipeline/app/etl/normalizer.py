"""Korean real-estate ETL normalization: price, area/pyeong, outlier filtering, PNU parser."""

from __future__ import annotations

import math
import re

PYEONG_TO_SQM = 3.305785

_LAND_TYPE_MAP = {
    "1": "대지(일반)",
    "2": "산(임야)",
    "3": "블록/기타",
}


def parse_korean_price_krw(text: str) -> int:
    """Parse Korean currency expressions into integer KRW.

    Supports forms such as:
    - "3억", "3억 5천", "3억5천만원", "3억5000만원", "3억 5,000만"
    - "5000만원", "5,000만", "2.5억", "1억 2천5백", "50000000원"
    Returns 0 if no recognizable Korean price expression is found.
    """
    if not text:
        return 0

    cleaned = text.replace(",", "").strip()

    # Pattern 1: X억 [Y천] [Z만원/만]
    eok_match = re.search(
        r"(\d+(?:\.\d+)?)\s*억(?:\s*(\d+(?:\.\d+)?)\s*천)?(?:\s*(\d+)\s*백)?(?:\s*(\d+)\s*(?:만|(?=$|\s)))?",
        cleaned,
    )
    if eok_match:
        eok_val = float(eok_match.group(1))
        total = round(eok_val * 100_000_000)

        cheon_group = eok_match.group(2)
        baek_group = eok_match.group(3)
        man_group = eok_match.group(4)

        if cheon_group is not None:
            total += round(float(cheon_group) * 10_000_000)
        if baek_group is not None:
            total += int(baek_group) * 1_000_000
        if man_group is not None:
            # e.g. "3억 5000만" -> man_group is 5000 (50,000,000),
            # whereas "3억 2천500만" -> cheon_group=2, man_group=500 (5,000,000)
            total += int(man_group) * 10_000

        return total

    # Pattern 2: X천만원 / X천만 (without 억)
    cheon_man_match = re.search(r"(\d+(?:\.\d+)?)\s*천\s*만?", cleaned)
    if cheon_man_match:
        return round(float(cheon_man_match.group(1)) * 10_000_000)

    # Pattern 3: X만원 / X만
    man_match = re.search(r"(\d+(?:\.\d+)?)\s*만\s*원?", cleaned)
    if man_match:
        return round(float(man_match.group(1)) * 10_000)

    # Pattern 4: Explicit 원 (at least 4 digits to avoid matching floors/areas)
    won_match = re.search(r"(\d{4,})\s*원", cleaned)
    if won_match:
        return int(won_match.group(1))

    return 0


def format_korean_price_krw(price_krw: int) -> str:
    """Format integer KRW into readable Korean real-estate units (억 / 만원)."""
    if price_krw <= 0:
        return "0원"
    eok = price_krw // 100_000_000
    remainder_man = (price_krw % 100_000_000) // 10_000
    if eok > 0 and remainder_man > 0:
        return f"{eok}억 {remainder_man:,}만원"
    if eok > 0:
        return f"{eok}억원"
    man = price_krw // 10_000
    if man > 0:
        return f"{man:,}만원"
    return f"{price_krw:,}원"


def sqm_to_pyeong(area_sqm: float) -> float:
    """Convert square meters (㎡) to Korean pyeong (평)."""
    if area_sqm <= 0:
        raise ValueError("area_sqm must be positive")
    return round(area_sqm / PYEONG_TO_SQM, 2)


def pyeong_to_sqm(pyeong: float) -> float:
    """Convert Korean pyeong (평) to square meters (㎡)."""
    if pyeong <= 0:
        raise ValueError("pyeong must be positive")
    return round(pyeong * PYEONG_TO_SQM, 2)


def filter_transaction_outliers(prices: list[int], z_threshold: float = 2.0) -> list[int]:
    """Filter anomalous real-transaction prices using modified Z-score (MAD) with mean/std fallback."""
    valid = [p for p in prices if p > 0]
    if len(valid) < 3:
        return valid

    sorted_vals = sorted(valid)
    n = len(sorted_vals)
    median = (
        sorted_vals[n // 2]
        if n % 2 == 1
        else (sorted_vals[n // 2 - 1] + sorted_vals[n // 2]) / 2.0
    )
    deviations = sorted(abs(x - median) for x in sorted_vals)
    mad = (
        deviations[n // 2]
        if n % 2 == 1
        else (deviations[n // 2 - 1] + deviations[n // 2]) / 2.0
    )

    if mad > 0:
        # 0.6745 is the 0.75th quartile of standard normal distribution
        return [
            p
            for p in valid
            if (0.6745 * abs(p - median) / mad) <= z_threshold
        ]

    # Fallback to standard deviation when MAD == 0
    mean = sum(valid) / n
    variance = sum((x - mean) ** 2 for x in valid) / n
    std = math.sqrt(variance)
    if std == 0:
        return valid
    return [p for p in valid if abs(p - mean) / std <= z_threshold]


def parse_pnu(pnu: str) -> dict[str, str]:
    """Parse a 19-character Korean Parcel Number Unit (PNU: 필지고유번호).

    Structure:
    - [0:5]   sigungu_code (시도 2 + 시군구 3)
    - [5:10]  bjdong_code (읍면동 3 + 리 2)
    - [10:11] land_type_code (1: 일반, 2: 산, 3: 블록)
    - [11:15] bonbun (본번 4자리)
    - [15:19] bubun (부번 4자리)
    """
    cleaned = pnu.strip()
    if len(cleaned) != 19 or not cleaned.isdigit():
        raise ValueError("PNU must be a 19-digit numeric string")

    land_code = cleaned[10:11]
    return {
        "pnu": cleaned,
        "sigungu_code": cleaned[0:5],
        "bjdong_code": cleaned[5:10],
        "land_type_code": land_code,
        "land_type": _LAND_TYPE_MAP.get(land_code, "기타"),
        "bonbun": str(int(cleaned[11:15])),
        "bubun": str(int(cleaned[15:19])),
    }
