"""Lightweight environment-based configuration without requiring live DB/Redis at startup."""

from __future__ import annotations

import os
from dataclasses import dataclass
from functools import lru_cache


@dataclass(frozen=True, slots=True)
class Settings:
    """Application runtime settings loaded from environment variables."""

    service_name: str = "ai-gis-pipeline"
    app_env: str = "development"
    log_level: str = "INFO"
    database_url: str = ""
    redis_url: str = ""
    gemini_api_key: str = ""
    gemini_model: str = "gemini-2.0-flash"
    gemini_timeout_seconds: float = 8.0

    @property
    def has_gemini_key(self) -> bool:
        return bool(self.gemini_api_key.strip())


@lru_cache(maxsize=1)
def get_settings() -> Settings:
    """Return cached runtime settings from process environment."""
    timeout_raw = os.getenv("GEMINI_TIMEOUT_SECONDS", "8.0")
    try:
        timeout_val = max(1.0, float(timeout_raw))
    except ValueError:
        timeout_val = 8.0

    return Settings(
        service_name=os.getenv("SERVICE_NAME", "ai-gis-pipeline"),
        app_env=os.getenv("APP_ENV", "development"),
        log_level=os.getenv("LOG_LEVEL", "INFO"),
        database_url=os.getenv("DATABASE_URL", ""),
        redis_url=os.getenv("REDIS_URL", ""),
        gemini_api_key=os.getenv("GEMINI_API_KEY", "").strip(),
        gemini_model=os.getenv("GEMINI_MODEL", "gemini-2.0-flash").strip() or "gemini-2.0-flash",
        gemini_timeout_seconds=timeout_val,
    )
