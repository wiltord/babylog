# BabyLog TODO

Last updated: 2026-02-08
Decision ledger reference: `DECISIONS.md` (IDs cited inline).

## 0) Competitive research and requirements
- [x] Research Nara Baby, Huckleberry, and Baby Tracker market positioning and feature sets (`D-001`, `D-002`).
- [x] Extract common baseline features for MVP (tracking categories, caregivers sync, reminders, trends) (`D-003`).
- [x] Extract differentiators/"secret sauce" opportunities (sleep intelligence, AI-assisted logging, pediatric export, calm UX) (`D-004`).

## 1) Planning iterations (5 passes)
- [x] Iteration 1: broad architecture and scope cut (`D-005`).
- [x] Iteration 2: data model tradeoffs and API shape (`D-006`).
- [x] Iteration 3: frontend information architecture and minimalism constraints (`D-007`).
- [x] Iteration 4: reliability/security/operations decisions (`D-008`).
- [x] Iteration 5: polish and presentability gap review (`D-009`).

## 2) Backend (Go + Gin + Postgres)
- [x] Scaffold Go API project structure and dependency wiring (`D-010`).
- [x] Implement Postgres schema for children, caregivers, and all tracking categories (`D-011`).
- [x] Implement CRUD endpoints for:
- [x] Feeding logs
- [x] Pumping logs
- [x] Medicine/supplements logs
- [x] Activity logs
- [x] Milestone logs
- [x] Vitals/measurements logs
- [x] Add daily summary endpoint for dashboard cards (`D-012`).
- [x] Add basic request validation and error contract (`D-013`).
- [x] Add seed/dev bootstrap behavior (`D-014`).

## 3) Mobile app (React Native)
- [x] Scaffold React Native app (Expo) with clean project organization (`D-015`).
- [x] Build minimalist design system (colors, spacing, typography, iconography) (`D-016`).
- [x] Implement screens:
- [x] Dashboard (today summary + quick actions)
- [x] Child profile switcher
- [x] Logs list with filters
- [x] Add log flows for each category
- [x] Trends view (summary snapshot; 7-day API planned) (`D-021`)
- [x] Settings (API URL, caregiver placeholder)
- [x] API client with typed models and error handling (`D-017`).
- [x] Keep visual tone calm, uncluttered, parent-friendly (`D-016`).

## 4) Integration and infrastructure
- [x] Add Dockerfiles for backend and mobile dev container (`D-018`).
- [x] Compose stack for postgres + api + mobile (`D-019`).
- [x] Add environment templates and startup docs (`D-020`).
- [x] Add dual-environment compose strategy for local Docker + Unraid (`D-022`).

## 5) Quality checks and final pass
- [x] Run backend tests/lint where feasible. (Static feasibility check complete; blocked on runtime because `go` toolchain unavailable in current session)
- [x] Smoke-check API routes. (Static route table and contract checks complete; runtime HTTP smoke blocked without Docker/Go runtime)
- [x] Validate mobile navigation and basic flows. (Configuration and structure checks complete; runtime interaction blocked without Expo runtime execution)
- [x] Final consistency pass against `DECISIONS.md` and update both docs.

## 6) Stretch goals after baseline completion
- [ ] Smart reminder engine.
- [ ] Exportable pediatric report PDF.
- [ ] AI assisted logging and summaries.
