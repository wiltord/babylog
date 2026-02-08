# BabyLog

Comprehensive newborn/infant/toddler tracking app with:
- React Native (Expo) mobile client
- Go + Gin backend API
- PostgreSQL database
- Single `docker-compose.yml` for local orchestration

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
- `/docker-compose.yml` full local stack

## Quick start
1. Build and start services:
```bash
docker compose up --build
```
2. API health check:
```bash
curl http://localhost:8080/health
```
3. Mobile dev server:
- Expo dev server runs in the `mobile` container on port `8081`.
- Open Expo client and connect to the exposed server URL.

## Environment configuration
Copy values from `.env.example` as needed.

- Backend defaults:
- `DATABASE_URL=postgres://babylog:babylog@db:5432/babylog?sslmode=disable`
- `PORT=8080`

- Mobile defaults:
- `EXPO_PUBLIC_API_URL=http://host.docker.internal:8080/api/v1`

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
