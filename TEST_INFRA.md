# E2E Test Infrastructure & Specification (`TEST_INFRA.md`)

**Project**: 전국 단위 GIS 기반 부동산 토탈 포털 (PropTech GIS Portal)  
**Sources**: `/home/antigravity/.agents/teamwork/ORIGINAL_REQUEST.md` (`앱구축`), `/home/antigravity/PROJECT.md`, `/tmp/survey_drive/` (`01_ui_ux_design_req.md`, `02_dds.md`, `03_architecture_blueprint.md`)  
**Methodology**: Project Pattern Dual Track — Opaque-Box, Requirement-Driven E2E Testing

---

## 1. Feature Inventory Mapping

Every feature in `PROJECT.md § Feature Inventory` is mapped to an E2E test module in `/home/antigravity/tests/e2e/`:

| Area ID | Feature Inventory (#) | Feature Area | API / UI Scope | E2E Test Modules |
|---|---|---|---|---|
| **A1** | #7, #8, #6 | Spatial Search & Layers (Viewport, Zoom 1–11 vs ≥12, 500m Radius, 4 Spatial Layers) | Core API + Web UI | `tier1/test_t1_spatial_search.py`, `tier2/test_t2_spatial_boundaries.py` |
| **A2** | #9, #10 | Unified B2B/C2C Listings, Deduplication, Statutory Validation, 24h PNU Cache & Lifecycle | Core API | `tier1/test_t1_listings_lifecycle.py`, `tier2/test_t2_listings_boundaries.py` |
| **A3** | #11 | 6-Tier Safety Traffic Light (`SAFE` / `CAUTION` / `DANGER`, `RiskRatio`, `HUGLimit`) | Core API + Web UI | `tier1/test_t1_safety_traffic_light.py`, `tier2/test_t2_safety_matrix.py` |
| **A4** | #13, #14, #15 | AI/GIS Pipeline (Hybrid NL Search, Self-Hosted AVM, B2B Prohibited-Term Copywriter) | AI API + Core Proxy | `tier1/test_t1_ai_pipeline.py`, `tier2/test_t2_ai_boundaries.py` |
| **A5** | #12, #17, #16 | Security & Tools (HMAC-SHA256 Webhook, 5m Replay, Auto-Unsubscribe, 4-Role RBAC, Loan/Fee Calc) | Core API | `tier1/test_t1_rbac_webhook_tools.py`, `tier2/test_t2_security_webhook_boundaries.py` |
| **A6** | #1, #2, #3, #4, #5 | Web UI 3-Zone Layout, `평 ↔ ㎡` Toggle, Multi-Map Adapter, Satellite Style, Empty State Recovery | Web UI (Playwright) | `tier1/test_t1_web_ui_layout.py`, `tier2/test_t2_web_ui_boundaries.py` |
| **X1** | Cross-Feature | Pairwise Feature Interactions (NL→Map→Radius→Drawer→Toggle, B2B→Cache→Webhook→Downgrade, etc.) | Full Stack | `tier3/test_t3_cross_feature_pairs.py` |
| **W1** | End-to-End | Real-World Application Scenarios (≥5 complete user journeys in Cheongju/Ochang & nationwide) | Full Stack + UI | `tier4/test_t4_real_world_workflows.py` |

---

## 2. Test Runner Architecture

### Directory Layout
```text
tests/e2e/
├── requirements.txt          # pytest, httpx, playwright
├── pytest.ini                # markers (tier1..tier4, api, ui, slow), testpaths, asyncio/timeout defaults
├── conftest.py               # URL config, httpx clients, HMAC signer, Playwright browser/page fixtures
├── run_e2e.sh                # Unified runner (setup check, collection, tier selection, JUnit/summary output)
├── helpers/
│   ├── __init__.py
│   ├── api_client.py         # Opaque-box HTTP helpers, auth/role headers, HMAC-SHA256 signature generator
│   └── seed_data.py          # Cheongju/Ochang coordinates, valid/invalid PNUs, statutory payloads
├── tier1/                    # Feature Coverage (>=5 isolated happy-path tests per feature area)
├── tier2/                    # Boundary & Corner Cases (>=5 per feature area)
├── tier3/                    # Cross-Feature Pairwise Combinations
└── tier4/                    # Real-World Application Scenarios (>=5 full workflows)
```

### Configurable Endpoints & Browser
- `WEB_URL` (default: `http://localhost:3000`)
- `CORE_API_URL` (default: `http://localhost:8080`)
- `AI_API_URL` (default: `http://localhost:8000`)
- `WEBHOOK_SECRET` (default: `dev-registry-webhook-secret`)
- **Playwright**: Chromium launched via `executable_path="/usr/bin/google-chrome"`, `headless=True`, viewport `1440x900` (desktop) and `390x844` (mobile drawer check).

---

## 3. Pass/Fail Semantics & Connection Diagnostics

- **Opaque-Box Rule**: Tests interact *only* via public HTTP endpoints (`CORE_API_URL`, `AI_API_URL`) and rendered DOM/network in Playwright (`WEB_URL`). No internal source imports, no DB/Redis direct mocking, and no stubbing of the system under test.
- **Connection Diagnostics**:
  - Before executing tests against a target service, session/module fixtures perform a health/TCP probe (`GET /health` or `WEB_URL`).
  - If a service is unreachable:
    - By default (`E2E_SKIP_IF_DOWN=0`), tests **fail fast with a clear, structured diagnostic** (`[E2E_CONNECTION_ERROR] Service <name> at <url> unreachable: <exc>`) so CI/M5 never silently passes on dead services.
    - When `E2E_SKIP_IF_DOWN=1` is explicitly passed (e.g., running partial-stack checks), `pytest.skip(...)` is emitted with the exact unreachable URL.
- **M5 Acceptance Gate**: `100%` pass rate across Tiers 1–4 with `E2E_SKIP_IF_DOWN=0` against the live full-stack (`docker compose` / local servers).

---

## 4. Tier 1–4 Thresholds

| Tier | Name | Minimum Threshold | Focus |
|---|---|---|---|
| **Tier 1** | Feature Coverage | `>= 5` isolated happy-path tests per feature area (A1–A6, total `>= 30`) | Core functional correctness of every feature in `PROJECT.md` |
| **Tier 2** | Boundary & Corner Cases | `>= 5` boundary/negative tests per feature area (A1–A6, total `>= 30`) | `400`/`401`/`403`/`404`, 6-tier safety precedence, zoom 11 vs 12, 500m radius, HMAC 5m replay, empty state |
| **Tier 3** | Cross-Feature Combinations | `>= 8` pairwise integration tests | State & data flow across 2–4 features (NL→Viewport→Radius→Drawer→Toggle, B2B→Cache→Webhook→Downgrade) |
| **Tier 4** | Real-World Scenarios | `>= 5` complete end-to-end workflows | Realistic Buyer, Agent, and Owner journeys (Cheongju Ochang Jeonse safety, B2B CRM+AI copy, C2C SOLD+auto-cancel, etc.) |
