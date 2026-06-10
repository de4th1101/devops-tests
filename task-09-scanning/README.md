# Task 09 — Image Vulnerability Scanning and Hardening

## Goal

Scan the provided image, understand what CVEs mean, pick a better base, re-scan, and pin the final image to a digest.

## What's provided

- `Dockerfile` — uses `node:16` (EOL, many known CVEs)
- `app.js` — minimal HTTP server (no changes needed)

## Part 1 — Audit (do this BEFORE changing the Dockerfile)

```bash
docker build -t task09-original .
```

Install a scanner if needed:
- `trivy`: `brew install trivy` / `apt install trivy`
- Or use Docker Scout: `docker scout cves task09-original`

Run the scan and answer in `REPORT.md`:
- How many CRITICAL / HIGH CVEs?
- Which packages are affected?
- Pick 2 CVEs, look them up on NVD (nvd.nist.gov) — what do they actually allow an attacker to do?

## Part 2 — Harden

- [ ] Switch to a minimal base that reduces CVE count (consider `node:20-alpine` or `node:20-slim`)
- [ ] Re-scan and compare CRITICAL/HIGH count
- [ ] Pin the final base image to its exact digest (`FROM node:20-alpine@sha256:...`)
- [ ] App still works: `curl localhost:3000/health` returns 200

## Hints

- `docker pull node:20-alpine` then `docker inspect node:20-alpine | grep -i digest` to get the digest
- Not all remaining CVEs need to be fixed — some may have no fix available; document which and why you accept them
- Image digest pinning means no silent base image changes on rebuild — understand why this matters for supply chain security

## Verify

```bash
docker build -t task09-hardened -f Dockerfile .
trivy image task09-hardened          # compare output to original scan
docker run --rm -p 3000:3000 task09-hardened &
curl localhost:3000/health
```

Write your before/after CVE counts in `REPORT.md`.
