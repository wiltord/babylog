# BabyLog

Comprehensive newborn/infant/toddler tracking app with:
- React Native (Expo) mobile client
- Go + Gin backend API
- PostgreSQL database
- Layered Docker Compose setup for local Docker and Unraid

Product planning and governance:
- Task board: `TODO.md`
- Decision ledger: `DECISIONS.md`
- Competitive analysis: `MARKET_RESEARCH.md`

## Implemented scope
- Child profiles
- Trackers:
- Feeding
- Pumping
- Medicine/supplements
- Activities
- Milestones
- Body vitals/measurements
- Daily summary endpoint for dashboard cards
- Minimalist mobile UX with dashboard, logs, add entry, trends, settings

## Repository structure
- `/backend` Go API service
- `/mobile` React Native (Expo) app
- `/compose.yaml` base stack (`db`, `api`)
- `/compose.override.yaml` local dev additions (`mobile`, profile: `mobile`)
- `/compose.unraid.yaml` Unraid-specific runtime overrides
- `/docker-compose.yml` compatibility mirror of base stack

## Quick start (local Docker)
1. Copy local env template:
```bash
cp .env.local.example .env
```
2. Build and start backend stack:
```bash
docker compose up --build
```
3. Optional: include mobile Expo service:
```bash
docker compose --profile mobile up --build
```
4. API health check:
```bash
curl http://localhost:8080/health
```
5. Mobile dev server:
- Expo dev server (when profile is enabled) runs on port `8081`.
- Open Expo client and connect to the exposed server URL.

## Quick start (Unraid)
1. Copy Unraid env template and edit values:
```bash
cp .env.unraid.example .env
```
2. Ensure `POSTGRES_DATA_DIR` points to a persistent Unraid path like `/mnt/user/appdata/babylog/postgres`.
3. Start services using base + Unraid override:
```bash
docker compose -f compose.yaml -f compose.unraid.yaml --env-file .env up -d --build
```
4. Validate API:
```bash
curl http://<UNRAID_IP>:8080/health
```
5. Recommended for mobile on Unraid:
- Run only `db` + `api` on Unraid.
- Run React Native/Expo locally and point API URL to `http://<UNRAID_IP>:8080/api/v1`.

## Environment configuration
- `.env.local.example`: local Docker defaults.
- `.env.unraid.example`: Unraid-oriented defaults.
- `.env.example`: reference template.

For Android emulator outside Docker, prefer `http://10.0.2.2:8080/api/v1`.

## API overview
Base path: `/api/v1`

- `POST /dev/seed`
- `GET /children`
- `POST /children`
- `GET /children/:childID/summary?date=YYYY-MM-DD`
- `GET|POST /children/:childID/feedings`
- `GET|POST /children/:childID/pumping`
- `GET|POST /children/:childID/medications`
- `GET|POST /children/:childID/activities`
- `GET|POST /children/:childID/milestones`
- `GET|POST /children/:childID/measurements`

Error format:
```json
{
  "error": {
    "code": "machine_code",
    "message": "Human readable message"
  }
}
```

## Design direction
- Calm, minimalist, non-overstimulating visual system
- High readability and generous spacing
- Quick add patterns optimized for one-hand use

## Known limitations
- Authentication/authorization is intentionally deferred for this baseline.
- Trends API currently uses daily aggregate summary; richer historical series is a next step.
- Local environment in this session did not include `go`, so `gofmt` and `go test` were not executed here.
