# E2E Test Suite Ready (`TEST_READY.md`)

**Status**: `READY_FOR_M5_LIVE_EXECUTION`  
**Specification**: `/home/antigravity/TEST_INFRA.md`  
**Suite Location**: `/home/antigravity/tests/e2e/`  
**Total Collected Tests**: `86` (`0` collection errors, `py_compile` exit `0`)

---

## 1. Suite Inventory & Threshold Verification

| Tier | Description | Collected | Threshold | Status |
|---|---|---|---|---|
| **Tier 1** | Feature Coverage (A1–A6: Spatial, Listings/Lifecycle, Safety, AI/GIS, RBAC/Webhook/Tools, Web UI) | **38** | `>= 30` (`>= 5`/area) | PASS |
| **Tier 2** | Boundary & Corner Cases (A1–A6: Zoom 11/12, 500m, 400/403/404, 6-Tier Safety Matrix, HMAC 5m Replay, UI Empty/Satellite/Mobile) | **35** | `>= 30` (`>= 5`/area) | PASS |
| **Tier 3** | Cross-Feature Pairwise Combinations | **8** | `>= 8` | PASS |
| **Tier 4** | Real-World End-to-End Workflows (Cheongju Ochang Jeonse, B2B Co-Brokerage, C2C SOLD+Auto-Cancel, Risk Downgrade, Multi-Map) | **5** | `>= 5` | PASS |
| **Total** | **All Tiers** | **86** | **>= 73** | **PASS** |

---

## 2. How to Run (M5 `final-e2e` Gate)

### Environment Variables
- `WEB_URL` (default: `http://localhost:3000`)
- `CORE_API_URL` (default: `http://localhost:8080`)
- `AI_API_URL` (default: `http://localhost:8000`)
- `WEBHOOK_SECRET` (default: `dev-registry-webhook-secret`)
- `E2E_SKIP_IF_DOWN` (`0` by default — fails fast with `[E2E_CONNECTION_ERROR]` if any service is unreachable; set `1` only for partial-stack dry runs)

### Commands
```bash
# Collect all 86 tests
/home/antigravity/tests/e2e/run_e2e.sh --collect-only

# Run full E2E suite against live services (M5 acceptance gate)
/home/antigravity/tests/e2e/run_e2e.sh --junit /tmp/e2e-results.xml

# Run a specific tier
/home/antigravity/tests/e2e/run_e2e.sh --tier 1
/home/antigravity/tests/e2e/run_e2e.sh --tier 4
```

---

## 3. Verification Sign-Off
- **Primary Reviewer**: PASS (`86 tests collected`, `py_compile` exit 0, all `PROJECT.md § Feature Inventory` items mapped)
- **Secondary Reviewer**: PASS (Playwright `executable_path="/usr/bin/google-chrome"` headless, 3-zone UI, drawers, `평 ↔ ㎡`, map adapters, layers, satellite border, empty state)
- **Challenger 1**: PASS (verified fail-fast `[E2E_CONNECTION_ERROR]` when `E2E_SKIP_IF_DOWN=0`, clean skip `[E2E_SKIPPED_DOWN]` when `E2E_SKIP_IF_DOWN=1`, JUnit XML output, Chrome launch)
- **Challenger 2**: PASS (verified 6-tier safety precedence matrix, HMAC-SHA256 5m replay window, zero hardcoded URLs)
- **Auditor**: PASS (0 mocks/stubs, 0 trivial assertions, 0 application source modifications)
