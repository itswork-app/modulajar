# Deployment Target: Vercel + Railway

- Document ID: MJA-OPS-DEP-001
- Version: 1.0.0
- Status: DRAFT — target runbook, not an executed deployment record

## Target topology

| Workload | Platform | Exposure |
|---|---|---|
| Console Next.js | Vercel | Public application domain |
| Ops Next.js | Vercel | Restricted domain; enforce Clerk and application RBAC |
| Marketing Next.js | Vercel | Public website |
| Fastify API | Railway persistent service | Public HTTPS API domain |
| Go worker | Railway persistent service | Private/non-public unless a documented callback requires ingress |
| PostgreSQL | Neon | TLS; pooled endpoint where appropriate |
| Identity | Clerk | Managed identity |
| Artifact storage | Google Cloud Storage | Existing interim storage; server-side access |

## Deployment status
This is a target design. Railway services, Vercel projects, DNS, secrets, and production cutover are NOT VERIFIED.

## Railway API requirements
- Build from repository root with API Dockerfile and correct monorepo build context.
- Confirm runtime command and listening port; bind to 0.0.0.0.
- Define liveness and readiness checks. Readiness must not disclose secrets or internal topology.
- Implement graceful SIGTERM shutdown and bounded request draining.
- Store production environment variables and secrets in Railway service configuration.
- Set replicas/resources only after load and database connection-budget tests.
- Restrict CORS to approved frontend origins.
- Enforce Clerk JWT verification and workspace authorization at API boundary.

## Railway worker requirements
- Build independently from repository root with worker Dockerfile and correct monorepo context.
- Run as persistent worker; do not expose a public web port unless runtime requires it.
- Keep administrative endpoints private; a hidden URL is not access control.
- On shutdown, stop acquiring jobs and safely finish or release in-flight work.
- Fail closed if required production secrets are missing.
- Set concurrency/replicas based on queue locking, idempotency, resource limits and DB connection budget.
- Validate Chrome/Chromium and PDF rendering dependencies in deployed image.

## Neon controls
- Use TLS and suitable pooled endpoint for application traffic.
- Budget aggregate connections across API, worker, migration jobs and operations.
- Run migrations as a single controlled release step, not on every app startup.
- Test migrations, rollback/forward-fix, restore and compatibility with previous release.
- Never commit production DB credentials or expose them in CI logs.

## Vercel controls
- Configure explicit Vercel projects and root directories for each Next.js app.
- Separate Preview and Production environment variables.
- Only public non-secret values may use NEXT_PUBLIC_ variables.
- Configure production domains and Clerk allowed origins/redirect URLs.
- Protect Preview and Ops according to access policy.
- Verify security headers, CSP, caching and source-map exposure before release.

## Release sequence
1. Provision Railway project and non-production environment.
2. Configure secrets, Neon connectivity, GCS access, health checks and private networking.
3. Deploy API and worker to staging.
4. Test API contracts, tenant isolation, wallet concurrency, webhook replay, queue recovery, PDF/GCS, and load.
5. Deploy Vercel previews and test authentication and critical journeys.
6. Cut over production with an explicit rollback window.
7. Verify queue continuity, ledger integrity, webhook idempotency, latency, errors and resource usage.
8. After acceptance, disable Cloud Run deployment triggers and mark legacy deployment docs SUPERSEDED.

## Rollback
Do not delete Cloud Run services, images, service accounts or deployment configuration during migration. Retain a tested rollback route through the observation window. Do not make destructive database changes as part of hosting migration.

## Open items — NOT VERIFIED
- Railway project/environment/service identifiers and regions.
- Docker build/start commands validated on Railway.
- Railway private networking for selected plan.
- API domain, DNS, TLS and CORS allowlist.
- Worker queue acquisition and shutdown under Railway restarts.
- Secret inventory and rotation status.
- Database connection limits and pooling configuration.
- GCS credential and least-privilege validation.
- Backup/restore RPO and RTO evidence.
- Alerting, log retention and incident ownership.
