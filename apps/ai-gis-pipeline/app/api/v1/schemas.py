"""Pydantic v2 request and response schemas aligned with contracts/openapi/ai-gis-api.yaml."""

from __future__ import annotations

from typing import Literal

from pydantic import BaseModel, Field, field_validator, model_validator


class HealthResponse(BaseModel):
    status: str = "ok"
    service: str = "ai-gis-pipeline"


class ErrorResponse(BaseModel):
    detail: str


class NLParseRequest(BaseModel):
    query: str = Field(..., min_length=1, description="Korean natural language real-estate query")
    user_budget_krw: int = Field(default=0, ge=0, description="Fallback user budget in KRW")

    @field_validator("query")
    @classmethod
    def query_must_not_be_blank(cls, value: str) -> str:
        stripped = value.strip()
        if not stripped:
            raise ValueError("query must not be empty or whitespace-only")
        return stripped


class NLParseResponse(BaseModel):
    region: str
    deal_type: Literal["SALE", "JEONSE", "MONTHLY", ""]
    max_deposit_krw: int
    safety_only: bool
    center_lat: float
    center_lng: float
    engine: str


class AVMEstimateRequest(BaseModel):
    region: str = Field(..., min_length=1)
    exclusive_area_sqm: float = Field(..., gt=0)
    floor: int = Field(..., ge=1)
    total_floors: int = Field(..., ge=1)
    built_year: int = Field(..., ge=1900, le=2035)
    official_price_krw: int = Field(..., ge=0)
    recent_trade_krw: int = Field(default=0, ge=0)

    @field_validator("region")
    @classmethod
    def region_must_not_be_blank(cls, value: str) -> str:
        stripped = value.strip()
        if not stripped:
            raise ValueError("region must not be empty or whitespace-only")
        return stripped

    @model_validator(mode="after")
    def validate_floor_bounds(self) -> AVMEstimateRequest:
        if self.floor > self.total_floors:
            raise ValueError("floor must be less than or equal to total_floors")
        return self


class AVMEstimateResponse(BaseModel):
    estimated_price_krw: int
    confidence_low_krw: int
    confidence_high_krw: int
    hug_max_deposit_krw: int
    price_per_pyeong_krw: int
    model_version: str


class B2BCopyRequest(BaseModel):
    title: str = Field(..., min_length=1)
    features: list[str] = Field(default_factory=list)
    deal_type: Literal["SALE", "JEONSE", "MONTHLY"]
    area_sqm: float = Field(..., gt=0)
    deposit_krw: int = Field(..., ge=0)

    @field_validator("title")
    @classmethod
    def title_must_not_be_blank(cls, value: str) -> str:
        stripped = value.strip()
        if not stripped:
            raise ValueError("title must not be empty or whitespace-only")
        return stripped


class B2BCopyResponse(BaseModel):
    copy: str
    filtered_terms: list[str]
