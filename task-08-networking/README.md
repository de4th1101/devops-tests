# Task 08 — Container DNS and Network Segmentation

## Goal

Fix a broken compose stack so service-a can reach service-b by name, while service-c is isolated and cannot reach either.

## What's provided

- `service-a/` — calls service-b's `/hello` endpoint on demand
- `service-b/` — responds to `/hello` requests
- `service-c/` — attempts to reach service-a; this must fail after your fix
- `docker-compose.yml` — broken: no custom networks, wrong isolation

## Current bugs

1. `service-a` cannot reliably reach `service-b` (DNS resolution may fail)
2. `service-b` is exposed to the host unnecessarily
3. `service-c` CAN reach `service-a` — this is the security problem

## Requirements

- [ ] `curl localhost:8080/call-b` returns a response from service-b
- [ ] service-b has NO published port on the host
- [ ] `curl localhost:8082/try-reach-a` returns `"reached_a": false`
- [ ] Services communicate by name, not by IP
- [ ] Network topology is documented in a comment block at the top of `docker-compose.yml`

## Hints

- Docker creates a DNS server for each custom network — services on the same network resolve each other by service name
- Services on different networks cannot resolve each other's names (unless explicitly connected)
- A service can belong to multiple networks
- Removing `ports:` does not isolate a service — network membership does

## Verify

```bash
docker compose up -d --build
curl localhost:8080/call-b         # must succeed, shows message from B
curl localhost:8082/try-reach-a    # must fail, reached_a: false

# DNS check from inside service-a:
docker compose exec service-a nslookup service-b   # should resolve
docker compose exec service-a nslookup service-c   # should fail (different network)
```
