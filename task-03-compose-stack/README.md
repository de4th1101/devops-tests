# Task 03 — Docker Compose: Web + PostgreSQL + Redis

## Goal

Wire up a three-service stack so the API talks to both the database and the cache, with proper startup ordering, network isolation, and no hardcoded credentials.

## What's provided

- `app.py` — Flask API: `/users` queries PostgreSQL, caches result in Redis for 30s
- `Dockerfile` — builds the API image
- `docker-compose.yml` — skeleton with several deliberate gaps (marked with TODO)
- `init.sql` — seeds the database on first run
- `.env.example` — template for credentials

## Requirements

- [ ] Credentials come from an `.env` file, not hardcoded in `docker-compose.yml`
- [ ] `db` and `redis` have NO ports exposed to the host
- [ ] Services are on a custom named network (not `default`)
- [ ] `api` only starts after `db` and `redis` pass their health checks
- [ ] DB data persists across `docker compose down` / `up` cycles
- [ ] `GET /users` returns data; second call shows `"source": "cache"`

## Hints

- `env_file` is a Compose key that loads variables from a file at startup
- Health checks in Compose use `healthcheck:` on each service — `pg_isready` and `redis-cli ping` are your friends
- `depends_on` accepts a `condition:` field; read what values it accepts
- Named volumes are declared under a top-level `volumes:` key in compose
- Docker's internal DNS resolves service names — containers reach each other by service name, not IP

## Verify

```bash
cp .env.example .env
docker compose up -d
docker compose ps          # all services should be healthy
curl localhost:5000/users  # source: db
curl localhost:5000/users  # source: cache
docker compose down
docker compose up -d
curl localhost:5000/users  # data still there (volume persisted)
```
