# Task 04 — Linux: Read-only Container Filesystem

## Goal

Run nginx with an immutable root filesystem so no process inside the container can write to it at runtime.

## What's provided

- `docker-compose.yml` — nginx skeleton with gaps to fill
- `html/index.html` — static page served by nginx

## Requirements

- [ ] Container root filesystem is read-only
- [ ] nginx still serves pages correctly on port 8080
- [ ] `docker exec <container> touch /etc/pwned` must fail with a permission error
- [ ] `security_opt: no-new-privileges:true` is set

## Hints

- nginx writes PID files and caches to specific directories at startup — figure out which ones by reading the nginx error log when you enable `read_only` and it crashes
- `tmpfs` mounts in Compose are in-memory and writable — use them for paths nginx needs to write to
- The static content volume should be mounted `:ro` (already done) — think about what else needs to be writable vs. what should not

## Verify

```bash
docker compose up -d
curl localhost:8080                            # page loads
docker exec task-04-web-1 touch /etc/pwned    # must fail
docker exec task-04-web-1 touch /tmp/ok       # must succeed (tmpfs)
```

## Bonus

Run `docker diff <container>` before and after enabling `read_only` — what changes?
