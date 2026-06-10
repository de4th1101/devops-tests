# Task 02 — Distroless Container: Go HTTP Service

## Goal

Build the Go service into an image with zero OS tooling in the final layer — no shell, no package manager, nothing an attacker could use.

## What's provided

- `main.go` — minimal HTTP server with `/health` endpoint
- `Dockerfile` — single-stage, final image is the full Go toolchain (~800 MB)

## Requirements

- [ ] Multi-stage build: separate compile stage from runtime stage
- [ ] Final image is based on `gcr.io/distroless/static-debian12`
- [ ] Binary is statically compiled (no libc dependency)
- [ ] `docker exec <container> sh` must fail — no shell present
- [ ] `/health` returns 200 with JSON body

## Hints

- Look at Go build environment variables that control C bindings and target OS
- Distroless images are published by Google — find them on GitHub (`GoogleContainerTools/distroless`)
- The `static` variant has no libc; the `base` variant does — choose based on how you compiled
- To verify no shell: try `docker exec` after container starts — the error message tells you everything

## Verify

```bash
docker build -t task02 .
docker run -d --name t2 -p 8080:8080 task02
curl localhost:8080/health
docker exec t2 sh        # this must fail
docker images task02     # compare size to the original single-stage
```
