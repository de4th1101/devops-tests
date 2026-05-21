# DevOps Practitioner Tasks — Docker, Linux, Networking

Hands-on tasks for practitioners who know the basics and want to build real security instincts around containers, Linux, and networking.

Each task is self-contained: read the task README, study the provided code, fix/extend what's marked with `TODO`, then run the verify steps.

---

## Track

| # | Task | Core Skill | Security Concept |
|---|------|-----------|-----------------|
| 01 | [Multi-stage Node.js build](task-01-multistage-nodejs/) | Dockerfile | Non-root, minimal image |
| 02 | [Distroless Go service](task-02-distroless-go/) | Dockerfile | Zero shell attack surface |
| 03 | [Compose: Web + PostgreSQL + Redis](task-03-compose-stack/) | Docker Compose | Port isolation, env secrets |
| 04 | [Read-only container filesystem](task-04-readonly-fs/) | Linux / Compose | Immutable runtime |
| 05 | [Drop Linux capabilities](task-05-capabilities/) | Linux capabilities | Kernel-level least privilege |
| 06 | [Reverse proxy with TLS + rate limiting](task-06-reverse-proxy/) | Networking / nginx | Single ingress point, TLS |
| 07 | [Secret management](task-07-secrets/) | Security audit | Layer inspection, runtime injection |
| 08 | [Container DNS and network segmentation](task-08-networking/) | Docker networking | Network isolation, DNS |
| 09 | [Vulnerability scanning and hardening](task-09-scanning/) | CVE management | Supply chain, image pinning |
| 10 | [Full production stack (capstone)](task-10-full-stack/) | Everything | All of the above |

---

## Prerequisites

- Docker Desktop or Docker Engine + Compose v2
- `curl`, `openssl` available in your shell
- Tasks 09: `trivy` (`brew install trivy`) or Docker Scout

No cloud account needed. Everything runs locally.

---

## How to work through each task

1. Read the task `README.md` — understand the goal and requirements
2. Look at the provided code and files — do NOT skip this step
3. Find all `TODO` comments — those are your work items
4. Run the **Verify** commands from the README to check your work
5. Move to the next task only when all checkboxes pass

---

## Progression notes

Tasks 01–02 are independent. Tasks 03–09 build on concepts introduced earlier but do not depend on each other's code. Task 10 requires concepts from all previous tasks — treat it as a final exam.

If you get stuck:
- Re-read the hints in the README
- Check Docker and nginx official docs
- Use `docker logs <container>` and `docker inspect <container>` — most answers are there
