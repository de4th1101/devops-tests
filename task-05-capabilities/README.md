# Task 05 — Drop Linux Capabilities

## Goal

Apply the principle of least privilege at the kernel level — give nginx only the capabilities it needs and nothing more.

## What's provided

- `docker-compose.yml` — nginx with no capability configuration (inherits Docker defaults)
- `html/index.html` — static page

## Requirements

- [ ] `cap_drop: [ALL]` is set
- [ ] Only the minimum required capabilities are added back via `cap_add`
- [ ] `no-new-privileges` security option is set
- [ ] nginx still serves on port 8080
- [ ] Each added capability has a comment explaining why it's needed

## Hints

- Linux capabilities split root's omnipotence into discrete units — `man 7 capabilities` lists them all
- Docker grants a default set of capabilities even to non-root containers — inspect what they are
- Binding to ports below 1024 requires a specific capability — look it up
- `capsh --print` inside a running container shows the active capability set
- Some capabilities may be needed by the master process but not workers — that's expected

## Verify

```bash
docker compose up -d
curl localhost:8080                  # must work
# Check effective capabilities:
docker exec task-05-web-1 cat /proc/1/status | grep Cap
# Decode the hex:
capsh --decode=<CapEff value>
```

## Bonus

Compare the `CapEff` value before and after your changes. How many capabilities did you remove?
