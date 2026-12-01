"""FastAPI v1 router for AI & GIS endpoints."""

from __future__ import annotations

from fastapi import APIRouter

from app.agents.avm import estimate_avm
from app.agents.copywriter import generate_b2b_copy
from app.agents.nl_parser import get_nl_parser
from app.api.v1.schemas import (
    AVMEstimateRequest,
    AVMEstimateResponse,
    B2BCopyRequest,
    B2BCopyResponse,
    NLParseRequest,
    NLParseResponse,
)

router = APIRouter(prefix="/api/v1/ai", tags=["AI"])


@router.post("/nl-parse", response_model=NLParseResponse)
async def parse_natural_language_query(payload: NLParseRequest) -> NLParseResponse:
    """Parse Korean natural language real-estate query into structured spatial filters."""
    parser = get_nl_parser()
    result = await parser.parse(
        query=payload.query,
        user_budget_krw=payload.user_budget_krw,
    )
    return NLParseResponse(
        region=result.region,
        deal_type=result.deal_type,
        max_deposit_krw=result.max_deposit_krw,
        safety_only=result.safety_only,
        center_lat=result.center_lat,
        center_lng=result.center_lng,
        engine=result.engine,
    )


@router.post("/avm/estimate", response_model=AVMEstimateResponse)
async def estimate_property_avm(payload: AVMEstimateRequest) -> AVMEstimateResponse:
    """Estimate property market value, confidence bounds, and HUG deposit limit."""
    result = estimate_avm(
        region=payload.region,
        exclusive_area_sqm=payload.exclusive_area_sqm,
        floor=payload.floor,
        total_floors=payload.total_floors,
        built_year=payload.built_year,
        official_price_krw=payload.official_price_krw,
        recent_trade_krw=payload.recent_trade_krw,
    )
    return AVMEstimateResponse(
        estimated_price_krw=result.estimated_price_krw,
        confidence_low_krw=result.confidence_low_krw,
        confidence_high_krw=result.confidence_high_krw,
        hug_max_deposit_krw=result.hug_max_deposit_krw,
        price_per_pyeong_krw=result.price_per_pyeong_krw,
        model_version=result.model_version,
    )


@router.post("/b2b/copy", response_model=B2BCopyResponse)
async def generate_compliant_b2b_copy(payload: B2BCopyRequest) -> B2BCopyResponse:
    """Generate compliant B2B listing copy with prohibited exaggerated terms filtered."""
    result = generate_b2b_copy(
        title=payload.title,
        features=payload.features,
        deal_type=payload.deal_type,
        area_sqm=payload.area_sqm,
        deposit_krw=payload.deposit_krw,
    )
    return B2BCopyResponse(
        copy=result.copy,
        filtered_terms=result.filtered_terms,
    )
