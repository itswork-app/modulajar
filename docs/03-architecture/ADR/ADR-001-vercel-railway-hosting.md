# ADR-001: Vercel + Railway Hosting Target

- Document ID: MJA-ADR-001
- Status: ACCEPTED — target architecture; implementation pending
- Date: 2026-12-18
- Scope: application hosting and service placement

## Context
The repository previously documented Vercel for Next.js frontends and Google Cloud Run / Cloud Build for backend services. The product owner selected Vercel and Railway as the target hosting arrangement. This decision does not prove services have been provisioned, migrated, or deployed.

## Decision
- Vercel hosts Next.js frontend applications: console, ops, and marketing web.
- Railway hosts Fastify TypeScript API as a persistent service.
- Railway hosts Go worker as a separate persistent service.
- Neon remains PostgreSQL system of record.
- Clerk remains identity provider.
- Google Cloud Storage remains current artifact storage until a separate storage migration ADR is approved.
- AI provider and Xendit integrations remain unchanged unless separately decided.
- GitHub Actions remains CI; deployment workflows are revised after Railway configuration and release controls are specified.

## Service boundaries
The API is externally reachable through controlled HTTPS. The worker is not a public user-facing service. Prefer Railway private networking for internal service communication when required. If the worker only polls the database-backed queue, do not introduce an unnecessary public worker endpoint.

Application authorization and workspace/tenant authorization remain enforced by the API. Private networking is not a substitute for authorization.

## Required design work
1. Define Railway project, environments, services, regions, resources, health checks, restart policy, deployment and rollback.
2. Validate monorepo Docker build contexts, start commands, runtime ports, graceful shutdown, and readiness semantics.
3. Inventory environment variables and secrets; use provider secret management, never commit secrets or print them in logs.
4. Preserve build provenance and deploy by commit SHA where supported.
5. Run schema migrations as a single controlled release step, not concurrently from every replica.
6. Define backward-compatible migration and rollback strategy.
7. Define observability, alerting, log retention, backup/restore, incident response, RPO and RTO.
8. Validate Neon TLS, pooling, connection limits, and Railway connectivity.
9. Validate least-privilege GCS access from Railway.
10. Disable Cloud Run automation only after Railway production deployment is verified and rollback is available.

## Alternatives considered
- Keep Cloud Run + Vercel: lower migration risk, but not selected as target.
- Supabase integrated backend: not selected; Neon and Clerk are retained.
- Railway-hosted PostgreSQL: not selected; Neon remains database system of record.

## Acceptance criteria
- [ ] Frontend apps build and deploy on Vercel from approved branches.
- [ ] API deploys on Railway with HTTPS, health checks, and tested rollback.
- [ ] Worker deploys separately and is not publicly exposed.
- [ ] API and worker connect to Neon securely within tested connection budgets.
- [ ] GCS read/write works from Railway with least privilege.
- [ ] Secret scanning finds no newly committed secrets.
- [ ] CI, migration, integration, smoke, and security tests pass.
- [ ] Observability and alerting are operational.
- [ ] Backup restore and incident recovery are tested.
- [ ] Cloud Run path is marked superseded only after cutover acceptance.

## Rollback
Keep Cloud Run deployment path and configuration recoverable until Railway cutover passes the agreed observation window. Rollback must not lose accepted jobs or corrupt ledger/payment state. Schema changes remain backward compatible during the rollback window.

## Evidence status
This ADR records the approved target architecture. Railway/Vercel provisioning, DNS, secrets, networking, backups, and production acceptance are NOT VERIFIED.
