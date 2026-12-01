# Project: 전국 단위 GIS 기반 부동산 토탈 포털 (PropTech GIS Portal)

## Architecture
- **Overview**: Greenfield monorepo implementing a nationwide GIS-based Real Estate Total Portal (`Next.js` Web/PWA + `Go` Core API + `Python FastAPI` AI/GIS Pipeline + `PostgreSQL/PostGIS` + `Redis`).
- **Architectural Decisions**:
  - **Runtime & Deployment Profile**: Local `docker compose` (`postgis/postgis:16-3.4`, `redis:7-alpine`, `nginx`) for integration/E2E, plus Zero-Cost Cloud configs (`render.yaml`, `apps/web/vercel.json`, Supabase Transaction Pooler port `6543`).
  - **Client Scope**: `apps/web` (Next.js App Router TypeScript PWA) implementing DRS v1.2.0 Map-First 3-Zone UI.
  - **IPC & Eventing**: REST/OpenAPI (`contracts/openapi/*.yaml`) between Web ↔ Go Core API (`:8080`) ↔ Python AI/GIS (`:8000`), Redis Streams (`contracts/events/redis-streams.json`) for async events, and `contracts/proto/ai_service.proto` contract retained for gRPC compatibility.
  - **External API Fallbacks**: All external providers (MapLibre default + lazy Naver/Kakao/Google adapters, Court Registry/Building Ledger, LLM NL Parser, AVM) are wrapped behind adapter interfaces with deterministic local fallbacks and Cheongju/Ochang seed data when API keys are absent.

## Code Layout
```text
/home/antigravity/
├── Makefile                        # Unified build, test, lint, docker, dev targets
├── pnpm-workspace.yaml             # JS workspace (apps/web, packages/design-tokens)
├── render.yaml                     # Render free-tier deployment blueprint
├── contracts/
│   ├── openapi/
│   │   ├── core-api.yaml           # Go Core API OpenAPI 3.1 spec
│   │   └── ai-gis-api.yaml         # Python AI/GIS API OpenAPI 3.1 spec
│   ├── proto/
│   │   └── ai_service.proto        # gRPC contract (ParseNaturalQuery, EstimateAVM, GenerateB2BCopy)
│   └── events/
│       └── redis-streams.json      # Event schemas (listing.created, listing.verified, listing.status_changed, registry.alert.critical)
├── packages/
│   └── design-tokens/              # DRS v1.2.0 tokens.json -> tokens.css & tokens.ts
├── apps/
│   ├── web/                        # Next.js (App Router, TypeScript, Tailwind, MapLibre GL)
│   │   ├── vercel.json
│   │   ├── src/app/
│   │   ├── src/components/{map,drawer,launcher,detail,crm}/
│   │   ├── src/stores/             # Zustand state (map, filters, unit toggle, auth/role, compare)
│   │   └── src/lib/                # api-client.ts, map-adapters/, formatters.ts
│   ├── core-api/                   # Go 1.24 Core API (:8080)
│   │   ├── cmd/server/main.go
│   │   └── internal/{config,handler,service,repository,model,crypto,auth}/
│   └── ai-gis-pipeline/            # Python 3.12 FastAPI (:8000)
│       ├── pyproject.toml
│       ├── app/{main.py,api/v1/,agents/,gis/,etl/,db/}/
│       └── tests/
├── infra/
│   ├── docker-compose.yml          # PostGIS 16 + Redis 7 + Nginx
│   ├── postgres/init-postgis.sql   # DDS v1.0 schema + Cheongju/Ochang seed data
│   └── nginx/default.conf          # Reverse proxy (/api/v1/core/*, /api/v1/ai/*, /ws/*)
└── tests/e2e/                      # E2E Testing Track suite (opaque-box, Tiers 1-4 + Tier 5)
```

## Feature Inventory
Every Survey feature assigned a milestone (none unassigned).

| # | Feature | Description | Milestone | Source |
|---|---------|-------------|-----------|--------|
| 1 | 3-Zone Top Navigation Bar (`56px`) | Left: App Launcher (`#app-launcher-btn`), Settings, `평 ↔ ㎡` unit toggle, Active Map Engine badge; Center: Integrated & AI NL search bar; Right: Favorites, Notifications, Profile, Role Switcher | M4 | `01_ui_ux_design_req.md` §2.1 |
| 2 | Left Slide Listing Drawer (`360–390px`) | Horizontal `translateX` slide-in/out panel, collapse/expand handle (`◀` / `매물목록 (N건) ▶`), hover marker highlight, empty state recovery (`[필터 초기화]`, `[반경 필터 해제]`) | M4 | `01_ui_ux_design_req.md` §2.2, §4.3 |
| 3 | Right Slide-Over Detail Drawer (`420–460px`) | Listing detail panel (`z-index: 1200`), gallery, Safety Traffic Light, real-transaction chart, loan/fee simulator, compare cart, viewing CTA | M4 | `01_ui_ux_design_req.md` §2.2, §2.3 |
| 4 | Design Tokens & Z-Index Stack | DRS v1.2.0 semantic colors, `Pretendard` + `tabular-nums`, `4px` grid, `44×44px` touch target, 7-tier Z-index (`1–1400`), `tokens.json` -> `tokens.css` & `tokens.ts` | M1 (tokens), M4 (UI) | `01_ui_ux_design_req.md` §3, §5 |
| 5 | Multi-Map Adapter (`IMapEngineAdapter`) | Default `MapLibreAdapter` + lazy `Naver`, `Kakao`, `Google` adapters (normal + satellite), preserving `{lat, lng, zoom, layers, selectedListingId}`, `2px solid #FFFFFF` satellite marker border | M4 | `02_dds.md` §4.1 |
| 6 | Spatial Layers & MVT/GeoJSON Tiles | 4 layers (`cadastral`, `price_h3`, `school_districts`, `poi`) served via Core API / tile endpoints and toggled in Web UI | M2 (API), M4 (UI) | `01_ui_ux_design_req.md` §4.2 |
| 7 | Viewport Bounding Box & 3-Tier Zoom Clustering | `GET /api/v1/listings/viewport`: Zoom 1–11 region clusters (`mv_region_listing_clusters`); Zoom ≥12 individual listings (`ST_MakeEnvelope`, `LIMIT 500`) | M2 | `02_dds.md` §1.2, §2.1 |
| 8 | 500m Radius Geodesic Filter | `GET /api/v1/listings/radius` (`ST_DWithin` ordered by `dist_m ASC`) + crosshair UI & 500m circle polygon | M2 (API), M4 (UI) | `01_ui_ux_design_req.md` §4.2; `02_dds.md` §2.1 |
| 9 | Unified B2B + C2C Listing & Deduplication | `POST /api/v1/listings`, `PATCH /api/v1/listings/{id}/status`, grouped by `PNU (19-char) + dong_ho + deal_type`, statutory validation, lifecycle state machine | M2 (API), M4 (UI) | `02_dds.md` §1.1, §2.1, §6.2 |
| 10 | Automated Registry Verification & 24h Redis Cache | `listing.created` verification, Redis `registry:pnu:{pnu}:{dongHo}` (TTL 86400s), `safety_reports` snapshot | M2 | `02_dds.md` §3, §5.1 |
| 11 | Safety Traffic Light (`SAFE`/`CAUTION`/`DANGER`) | 6-tier priority matrix (`is_illegal_building`, `has_seizure_or_trust`, `owner_matched`, `RiskRatio`, `HUGLimit = official_price * 1.26`) | M2 (logic), M4 (UI) | `02_dds.md` §5.2 |
| 12 | Real-Time Registry Change Webhook & Auto-Unsubscribe | `POST /api/v1/webhooks/registry-change` (HMAC-SHA256 + 5m replay window), cache invalidation, auto-cancel `registry_watches` when active listings drop to 0 | M2 | `02_dds.md` §2.1, §3.2, §6.2 |
| 13 | Hybrid NL Search & Autocomplete | `POST /api/v1/search/nl` → Python `NLParse` structured output → Go Spatial Search; autocomplete + Web search bar | M2 (proxy), M3 (NL), M4 (UI) | `02_dds.md` §2.1, §2.2 |
| 14 | Self-Hosted AVM & Personalized Ranking | Python AVM (`estimated_price_krw`, `confidence_low/high_krw`, `hug_max_deposit_krw`, `price_per_pyeong_krw`) + budget-aware ranking | M3 | `02_dds.md` §2.2 |
| 15 | Agent CRM, Co-Brokerage & AI Copywriter | Licensed agent verification, co-brokerage, `GenerateB2BCopy` filtering prohibited exaggerated terms, CRM UI | M2 (CRM), M3 (copy), M4 (UI) | `02_dds.md` §2.2, §6.2 |
| 16 | Loan/Fee Simulator & Ecosystem Hub | Mortgage/jeonse loan & brokerage fee calculator + HUG/partner lead hub | M2 (API), M4 (UI) | `03_architecture_blueprint.md` §4.1 |
| 17 | RBAC & Envelope Encryption | 4 roles (`BUYER`, `OWNER`, `AGENT`, `ADMIN`), AES-256-GCM encryption for `users.phone_encrypted` & `registry_watches.encrypted_rights_snapshot`, no plaintext PII logs | M2 | `02_dds.md` §6.1, §6.2 |
| 18 | Monorepo, Zero-Cost Tier & Local Docker Infra | `Makefile`, `pnpm-workspace.yaml`, `contracts/`, `infra/docker-compose.yml`, `init-postgis.sql`, `nginx/default.conf`, `render.yaml`, `vercel.json` | M1 | `04_infra_deploy.md`; `08_monorepo_structure.md` |
| 19 | Full-Stack Integration & E2E Acceptance | Pass 100% of E2E tests (Tiers 1–4) + Tier 5 Adversarial Coverage Hardening | M5 | Project Pattern Dual Track |

## Milestones
| # | Name | Scope | Dependencies | Status |
|---|------|-------|-------------|--------|
| M1 | `infra-contracts` | Monorepo root (`Makefile`, `pnpm-workspace.yaml`, `render.yaml`), `contracts/` (OpenAPI, Proto, Events), `packages/design-tokens/`, `infra/` (`docker-compose.yml`, `init-postgis.sql` + seed data, `nginx/default.conf`) | none | DONE (`cf4327015e058311b627549b9fc5cb3c`) |
| M2 | `core-api` | Go 1.24 Core API (`apps/core-api`): spatial search, listings CRUD/dedup, 6-tier safety traffic light, 24h Redis cache, HMAC webhook, RBAC, AES-256-GCM PII encryption, NL proxy, tiles/GeoJSON, unit & integration tests | M1 | DONE (`7c02b10fdd65d1ea9bebcb945c536d0a`) |
| M3 | `ai-gis-pipeline` | Python 3.12 FastAPI (`apps/ai-gis-pipeline`): NL search parser, AVM estimator, B2B compliant copywriter, personalized ranking, spatial/ETL helpers, `pytest` suite | M1 | DONE (`2537fa72770a3c8e75e25dfc3897ce5d`) |
| M4 | `web-portal` | Next.js App Router TypeScript PWA (`apps/web`): DRS v1.2.0 3-zone layout, `IMapEngineAdapter` (MapLibre + lazy Naver/Kakao/Google), drawers, `평 ↔ ㎡` toggle, safety UI, simulator, B2B CRM, `vitest` + `pnpm build` | M1 | DONE (`0290b9277d724e8e4b70e1fc2165b8b7`) |
| M5 | `final-e2e` | Final Milestone: Full-stack integration, pass 100% of E2E Testing Track suite (`TEST_READY.md`, Tiers 1–4), followed by Tier 5 adversarial coverage hardening | M2, M3, M4, E2E-Track | DONE (`c0d29943e9cb925e64c49cd366d3e128`) |

## Interface Contracts
### Web (`apps/web`) ↔ Go Core API (`:8080`)
- `GET /health` → `200 { status, db, redis }`
- `GET /api/v1/listings/viewport?sw_lat&sw_lng&ne_lat&ne_lng&zoom&deal_type&max_deposit&safety_only&region` → `{ mode: "clusters"|"listings", clusters?, listings?, total }`
- `GET /api/v1/listings/radius?lat&lng&radius_m=500&deal_type&safety_only` → `{ total, center, radius_m, listings[] }` (ordered by `dist_m ASC`)
- `GET /api/v1/listings/{id}` → full listing detail + `safety_report` + `real_transactions`
- `POST /api/v1/listings` → `201` (validates `B2B_AGENT` statutory fields, groups by `PNU + dong_ho + deal_type`)
- `PATCH /api/v1/listings/{id}/status` → `200 { status, registry_unsubscribed }`
- `POST /api/v1/search/nl` → `{ parsed, results }`
- `POST /api/v1/webhooks/registry-change` → HMAC-SHA256 (`X-Registry-Signature`, 5m replay window)
- `GET /api/v1/layers/{layer}` (`cadastral`, `price_h3`, `school_districts`, `poi`) → GeoJSON/MVT spatial features
- `POST /api/v1/tools/loan-fee-calc` → mortgage/jeonse loan & brokerage fee calculation

### Go Core API (`:8080`) ↔ Python AI/GIS (`:8000`)
- `GET /health` → `200 { status }`
- `POST /api/v1/ai/nl-parse` → `{ query, user_budget_krw }` → `{ region, deal_type, max_deposit_krw, safety_only, center_lat, center_lng, engine }`
- `POST /api/v1/ai/avm/estimate` → `{ region, exclusive_area_sqm, floor, total_floors, built_year, official_price_krw, recent_trade_krw }` → `{ estimated_price_krw, confidence_low_krw, confidence_high_krw, hug_max_deposit_krw, price_per_pyeong_krw, model_version }`
- `POST /api/v1/ai/b2b/copy` → `{ title, features, deal_type, area_sqm, deposit_krw }` → `{ copy, filtered_terms[] }`
- `contracts/proto/ai_service.proto` mirrors these 3 RPCs (`ParseNaturalQuery`, `EstimateAVM`, `GenerateB2BCopy`).
