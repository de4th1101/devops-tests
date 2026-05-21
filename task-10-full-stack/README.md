# Task 10 — Full Production-Ready Stack (Capstone)

## Goal

Apply everything from tasks 01–09 to a real multi-service stack. No partial credit — every item on the checklist must pass.

## Architecture

```
Internet
    │
 [proxy]  ← only service reachable from host (ports 80, 443)
    │
    │  frontend network
    │
  [api]  ← Go HTTP API
    │
    │  backend network (internal: true)
    ├── [db]      PostgreSQL
    ├── [redis]   Redis queue
    └── [worker]  Python background job processor
```

## What's provided

- `api/` — Go API: `POST /jobs` queues work, `GET /jobs` lists processed jobs, `GET /health` checks DB + Redis
- `worker/` — Python worker: pops jobs from Redis, writes results to PostgreSQL
- `proxy/nginx.conf` — skeleton with TODOs
- `docker-compose.yml` — skeleton with TODOs and a full checklist at the bottom
- `init.sql` — creates the jobs table

## Setup

```bash
cp .env.example .env
# edit .env — set a real DB_PASS
```

## Requirements — all must pass

- [ ] All containers run as non-root
- [ ] No credentials in images or compose file (`.env` only)
- [ ] Root filesystem read-only where possible (`tmpfs` for writable paths)
- [ ] `cap_drop: [ALL]` + minimum `cap_add` on every service
- [ ] `no-new-privileges: true` on every service
- [ ] Only ports 80 and 443 exposed on the host (proxy only)
- [ ] Health checks on every service; `depends_on` uses `condition: service_healthy`
- [ ] Named volume for PostgreSQL data
- [ ] `trivy image` passes with zero CRITICAL CVEs on all custom images
- [ ] Base images pinned to digest

## Hints

- Work service by service — get each one hardened and healthy before moving on
- The `backend` network has `internal: true` — services on it cannot make outbound internet calls; think about what that means for image pulls vs. runtime
- For `read_only` on the worker: Python may need to write `.pyc` cache — use `tmpfs` or set `PYTHONDONTWRITEBYTECODE=1`
- TLS cert generation: `openssl req -x509 -nodes -days 365 -newkey rsa:2048 -keyout certs/key.pem -out certs/cert.pem -subj "/CN=localhost"` — store in `certs/` (already gitignored)

## Verify

```bash
cp .env.example .env
docker compose up -d --build
docker compose ps              # all services healthy

# Submit a job
curl -sk -X POST https://localhost/jobs \
  -H "Content-Type: application/json" \
  -d '{"payload":"hello-world"}'

# Wait 2s for worker to process, then list:
curl -sk https://localhost/jobs

# Security checks
docker compose ps --format json | jq '.[].Name' | xargs -I{} \
  docker inspect {} --format '{{.Name}} user={{.Config.User}}'

# Scan all custom images
trivy image task-10-full-stack-api
trivy image task-10-full-stack-worker
```
