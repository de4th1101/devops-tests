# Task 06 — Reverse Proxy with TLS and Rate Limiting

## Goal

Place nginx in front of the backend API so only the proxy is reachable from the host. Add TLS and rate limiting.

## What's provided

- `backend/` — Flask API with `/health` and `/api/data` endpoints
- `nginx/nginx.conf` — skeleton with TODOs
- `docker-compose.yml` — skeleton with TODOs

## Requirements

- [ ] Only ports 80 and 443 are exposed to the host (backend has NO published ports)
- [ ] nginx proxies all traffic to the backend
- [ ] TLS configured with a self-signed certificate (self-signed is fine for this task)
- [ ] Rate limiting applied: max 10 requests/second per IP
- [ ] Real client IP forwarded to backend (`via_proxy` field in `/api/data` response must be `true`)
- [ ] `GET /api/data` from browser or curl goes through the proxy and returns correctly

## Hints

- Generate a self-signed cert: `openssl req -x509 -nodes -days 365 -newkey rsa:2048 -keyout ...`
- nginx `proxy_pass` uses the service name as hostname — Docker's internal DNS handles the rest
- `limit_req_zone` and `limit_req` are two separate directives — one defines the zone, one applies it
- HTTP → HTTPS redirect is a common nginx pattern worth adding as a bonus

## Verify

```bash
docker compose up -d --build
curl http://localhost/api/data                          # should redirect or respond via proxy
curl -k https://localhost/api/data                     # -k skips cert verification for self-signed
curl -k https://localhost/api/data | grep via_proxy    # must be true

# Rate limit test — fire 20 rapid requests, some must get 429
for i in $(seq 1 20); do curl -sk -o /dev/null -w "%{http_code}\n" https://localhost/api/data; done
```
