"""Unit tests for B2B compliant copywriter."""

from __future__ import annotations

from app.agents.copywriter import generate_b2b_copy


def test_deduplicates_and_preserves_order_of_filtered_terms() -> None:
    res = generate_b2b_copy(
        title="초특급 최고 수익 보장 오창 아파트",
        features=["무조건 계약", "초특급 역세권", "시세차익 보장", "무조건 추천"],
        deal_type="SALE",
        area_sqm=84.97,
        deposit_krw=450_000_000,
    )
    assert res.filtered_terms == ["초특급", "최고 수익 보장", "무조건", "시세차익 보장"]
    for term in res.filtered_terms:
        assert term not in res.copy
    assert "매매" in res.copy
    assert "오창 아파트" in res.copy
    assert "역세권" in res.copy
    assert "4억 5,000만원" in res.copy


def test_clean_input_produces_empty_filtered_terms() -> None:
    res = generate_b2b_copy(
        title="오창 롯데캐슬 남향 15층",
        features=["호수공원 도보 5분", "HUG 전세보증보험 가입 가능"],
        deal_type="JEONSE",
        area_sqm=84.97,
        deposit_krw=280_000_000,
    )
    assert res.filtered_terms == []
    assert "오창 롯데캐슬 남향 15층" in res.copy
    assert "호수공원 도보 5분" in res.copy
    assert "2억 8,000만원" in res.copy


def test_filters_absolute_and_perfect_guarantee_terms() -> None:
    res = generate_b2b_copy(
        title="절대 후회없는 완벽 보장 원룸",
        features=["독점 매물", "채광 우수"],
        deal_type="MONTHLY",
        area_sqm=24.5,
        deposit_krw=10_000_000,
    )
    assert res.filtered_terms == ["절대", "완벽 보장", "독점"]
    assert "월세" in res.copy
    assert "채광 우수" in res.copy
    assert "1,000만원" in res.copy


def test_filters_luxury_guaranteed_return_and_100_percent_terms() -> None:
    res = generate_b2b_copy(
        title="최고급 확정수익 오창 오피스텔",
        features=["무조건 임대", "100%보장", "역세권"],
        deal_type="SALE",
        area_sqm=45.0,
        deposit_krw=220_000_000,
    )
    expected = ["최고급", "확정수익", "무조건", "100%보장"]
    assert res.filtered_terms == expected
    for term in expected:
        assert term not in res.copy
    assert "오창 오피스텔" in res.copy
    assert "역세권" in res.copy


def test_filters_whitespace_evasion_variants() -> None:
    res = generate_b2b_copy(
        title="100%  안전 오창 아파트",
        features=["원금\t보장", "최고  수익  보장", "시세차익   보장", "100%\n보장", "남향"],
        deal_type="SALE",
        area_sqm=84.97,
        deposit_krw=350_000_000,
    )
    expected = ["100% 안전", "원금 보장", "최고 수익 보장", "시세차익 보장", "100% 보장"]
    assert res.filtered_terms == expected
    for term in expected:
        assert term not in res.copy
    assert "100%" not in res.copy
    assert "오창 아파트" in res.copy
    assert "남향" in res.copy
