# Task 01 — Multi-stage Dockerfile: Node.js API

## Goal

Harden the provided Dockerfile so the final image is production-ready: small, secure, and runs without root privileges.

## What's provided

- `app.js` — Express API with `/health` and `/api/items` endpoints
- `package.json` — deps including devDependencies
- `Dockerfile` — single-stage, runs as root, ships dev deps

## Requirements

- [ ] Final image uses `node:20-alpine` as base
- [ ] Dev dependencies are NOT present in the final image
- [ ] Container does NOT run as root
- [ ] `HEALTHCHECK` is configured
- [ ] Final image size is under 150 MB

## Hints

- Docker supports multiple `FROM` instructions in one file — each starts a new stage
- `npm install` has a flag specifically for production dependency installation
- The `node` image ships with a pre-created non-root user — you don't need to create one
- `HEALTHCHECK` needs a command that exits 0 on success and 1 on failure; `wget` or `curl` work inside alpine

## Verify

```bash
docker build -t task01 .
docker inspect task01 | grep -i user
docker images task01
docker run --rm -d -p 3000:3000 --name t1 task01
curl localhost:3000/health
docker inspect --format='{{json .State.Health}}' t1
```

Expected: non-empty user, image under 150 MB, health status eventually `healthy`.
