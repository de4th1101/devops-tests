# Task 07 — Secrets: No Credentials in Images

## Goal

Find every way credentials leak in `Dockerfile.broken`, prove it with commands, then produce a fixed version with no credentials in the image at any layer.

## What's provided

- `Dockerfile.broken` — two deliberate credential leaks baked in
- `app.py` — Flask app that reads credentials from environment at runtime
- `docker-compose.yml` — also has hardcoded credentials to fix
- `init.sql` — seeds the database

## Part 1 — Audit

Build the broken image and extract the credentials without running the container:

```bash
docker build -f Dockerfile.broken -t task07-broken .
```

Use these commands to find the leaks — fill in what you find:

```bash
docker history task07-broken          # what do you see?
docker inspect task07-broken          # look inside Config.Env
docker image save task07-broken | tar -xO  # advanced: unpack layer tarballs
```

Document in a file `FINDINGS.md`: what leaked, where, and how you found it.

## Part 2 — Fix

Create `Dockerfile.fixed` with no credentials anywhere in the image or its history.

- [ ] `docker history task07-fixed` shows no passwords or tokens
- [ ] `docker inspect task07-fixed | grep -i pass` returns nothing
- [ ] App still connects to DB and `/secret-data` returns data
- [ ] `docker-compose.yml` reads credentials from `.env` (not hardcoded)
- [ ] `.env` is in `.gitignore`

## Hints

- `ENV` in a Dockerfile sets values visible to `docker inspect` and all child processes
- Every `RUN` command is a layer — its full shell invocation is stored in image metadata
- The fix is runtime injection: the image should contain no credentials; the runtime provides them
- `env_file` in Compose loads a file of `KEY=value` pairs into the container environment

## Verify

```bash
cp .env.example .env   # create from template if provided
docker compose up -d --build
curl localhost:5000/secret-data   # must return the secret from DB
docker inspect task07-api-1 | grep -i pass   # must be empty
```
