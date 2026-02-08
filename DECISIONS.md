# BabyLog Decisions Ledger

Last updated: 2026-02-08

## D-001: Market research source set
- Decision: Use official product websites plus App Store listing content where site crawlability is limited.
- Why: Provides reliable baseline while handling sparse content on `babytrackers.com`.
- Tradeoff: Marketing pages can over-index on promotional language; mitigated by cross-checking feature pages.

## D-002: Competitive apps researched
- Decision: Focus on Nara Baby, Huckleberry, and Baby Tracker as requested.
- Why: Matches product benchmarking target.

## D-003: Common feature baseline
- Decision: Baseline app scope includes feeding, pumping, meds/supplements, sleep/activities, milestones, and measurements, plus timeline and summary views.
- Why: Shared core capabilities across market leaders.

## D-004: Differentiation opportunities (secret sauce)
- Decision: Prioritize calm minimalist UX, one-tap quick logging, lightweight insights, and pediatric-friendly data exports as strategic differentiators.
- Why: Huckleberry is strong on sleep intelligence; Nara on clean all-in-one tracking; Baby Tracker on broad practical logging. BabyLog should blend ease + insight without clutter.

## D-005: Planning iteration 1 (macro architecture)
- Decision: Monorepo with `backend/`, `mobile/`, `infra/` concerns, orchestrated via root `docker-compose.yml`.
- Tradeoff considered:
- Split repos improve isolation but increase setup friction.
- Monorepo accelerates cross-layer iteration and local onboarding.
- Outcome: choose monorepo for speed and coherence.

## D-006: Planning iteration 2 (data model)
- Decision: Use category-specific tables instead of one polymorphic event table.
- Tradeoff considered:
- Single table speeds initial coding but weakens validation/query ergonomics.
- Specific tables increase schema surface but preserve type safety and analytics clarity.
- Outcome: choose category-specific schema for maintainability.

## D-007: Planning iteration 3 (frontend UX)
- Decision: Tab navigation with a dashboard-first flow and quick-add entrypoints.
- Tradeoff considered:
- Dense dashboards expose more data but increase cognitive load.
- Minimal dashboard + drill-in screens is calmer and faster for sleep-deprived parents.
- Outcome: choose minimal dashboard and simple forms.

## D-008: Planning iteration 4 (ops/security)
- Decision: Start with local/dev auth placeholder and clear API boundaries; defer production auth and PHI-grade controls to next phase.
- Tradeoff considered:
- Full auth now raises complexity and delays usable product.
- No auth at all is risky and unclear.
- Outcome: explicit placeholder with secure-by-design extension points.

## D-009: Planning iteration 5 (quality/polish)
- Decision: Define "presentable" as: complete core flows, coherent schema, clean API contract, minimal visual system, dockerized startup docs.
- Tradeoff considered:
- Pursuing advanced ML insights now delays stable baseline.
- Strong baseline allows safer iteration.
- Outcome: complete baseline first, then layer intelligence features.

## D-010: Backend stack
- Decision: Go 1.22 + Gin + pgxpool.
- Why: Fast API development, strong Postgres support.

## D-011: Schema shape
- Decision: Core entities: `children`, `caregivers`, plus `feedings`, `pumping_sessions`, `medication_logs`, `activity_logs`, `milestones`, `measurement_logs`.
- Why: Matches feature set and supports future analytics.

## D-012: Dashboard data path
- Decision: Provide server-side daily summary endpoint (`/api/v1/children/:id/summary?date=YYYY-MM-DD`).
- Why: Reduces mobile-side aggregation complexity.

## D-013: Error and validation contract
- Decision: Standard JSON error payload with machine-readable code and human-readable message.
- Why: Consistent client handling.

## D-014: Seed strategy
- Decision: Add optional development seed endpoint to bootstrap a sample child profile.
- Why: Faster demo/testing loops.

## D-015: Mobile stack
- Decision: Expo React Native with TypeScript and React Navigation.
- Why: Developer velocity and predictable cross-platform behavior.

## D-016: Design language
- Decision: Calm neutral palette, high-contrast text, restrained icons, generous spacing.
- Why: Minimalist and non-overstimulating parent experience.

## D-017: API client pattern
- Decision: Small typed fetch client with centralized base URL and error handling.
- Why: Keeps mobile code simple and testable.

## D-018: Container strategy
- Decision: Separate backend and mobile Dockerfiles.
- Why: Different runtime/dependency needs.

## D-019: Compose topology
- Decision: Single compose with `db`, `api`, `mobile` services.
- Why: One-command local startup for full stack.

## D-020: Configuration model
- Decision: `.env.example` templates plus documented defaults.
- Why: Low-friction onboarding.

## D-021: Trends release shape
- Decision: Ship trends screen backed by daily summary now; defer true 7/30-day historical API to follow-up.
- Why: Preserves baseline delivery quality while keeping a visible path for richer analytics.
- Tradeoff considered:
- Immediate full charting would require additional aggregation endpoints and testing.
- Snapshot trends are less powerful but keep product coherent and shippable.

## D-022: Local Docker + Unraid compatibility model
- Decision: Adopt layered Compose configuration:
- `compose.yaml` as base (`db`, `api`)
- `compose.override.yaml` for local development additions (mobile profile)
- `compose.unraid.yaml` for Unraid runtime overrides
- Why: This pattern minimizes duplication and keeps environment-specific behavior explicit and maintainable.
- Tradeoff considered:
- One monolithic compose file is simpler at first but becomes brittle across environments.
- Full duplication per environment increases drift risk.
- Outcome: layered files + environment templates.
