"""FastAPI application entrypoint for PropTech GIS Portal AI & GIS Pipeline."""

from __future__ import annotations

from fastapi import FastAPI, Request
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

from app.api.v1.router import router as ai_v1_router
from app.api.v1.schemas import HealthResponse
from app.db.config import get_settings

settings = get_settings()

app = FastAPI(
    title="PropTech GIS Portal AI & GIS Pipeline API",
    version="1.0.0",
    description="Python FastAPI (:8000) for natural language search parsing, self-hosted AVM valuation, and B2B compliant copywriting.",
)


@app.exception_handler(RequestValidationError)
async def validation_exception_handler(
    request: Request, exc: RequestValidationError
) -> JSONResponse:
    """Return HTTP 400 ErrorResponse matching contracts/openapi/ai-gis-api.yaml."""
    messages: list[str] = []
    for err in exc.errors():
        loc = ".".join(str(part) for part in err.get("loc", []))
        msg = err.get("msg", "Invalid input")
        messages.append(f"{loc}: {msg}" if loc else msg)
    detail = "; ".join(messages) if messages else "Invalid request payload"
    return JSONResponse(status_code=400, content={"detail": detail})


@app.get("/health", response_model=HealthResponse, tags=["System"])
async def health_check() -> HealthResponse:
    """Service health check."""
    return HealthResponse(status="ok", service=settings.service_name)


app.include_router(ai_v1_router)
