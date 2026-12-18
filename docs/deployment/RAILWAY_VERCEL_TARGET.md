# Deployment Target: Vercel + Railway + Cloudflare R2

- Document ID: MJA-OPS-DEP-001
- Version: 1.1.0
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
| Object storage | Cloudflare R2 | Private buckets; server-side access and controlled signed URLs |

## Deployment status
This is a target design. Railway services, Vercel projects, R2 buckets, DNS, secrets, data migration, and production cutover are NOT VERIFIED.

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
- Use R2 through the same storage contract as the API; test worker upload/download and retry behavior.

## Neon controls
- Use TLS and suitable pooled endpoint for application traffic.
- Budget aggregate connections across API, worker, migration jobs and operations.
- Run migrations as a single controlled release step, not on every app startup.
- Test migrations, rollback/forward-fix, restore and compatibility with previous release.
- Never commit production DB credentials or expose them in CI logs.

## Cloudflare R2 controls
- Use the S3-compatible API endpoint for the intended account/bucket; keep endpoint, bucket name and credentials in server-side environment configuration.
- Use separate buckets or clearly isolated prefixes for development, staging, and production. Never let preview environments write to production buckets.
- Keep buckets private by default. Do not expose account secrets or S3 credentials to browser bundles.
- Generate short-lived presigned URLs server-side when direct client upload/download is needed; bind signatures to the intended object, method, and expiry.
- Enforce authorization and tenant ownership before issuing a signed URL and before metadata/delete operations.
- Derive object keys server-side from trusted tenant and resource identifiers; never trust a client-supplied arbitrary object key.
- Define allowed content types, maximum size, upload completion validation, checksum strategy, and malware/content scanning requirements according to file risk.
- Test multipart upload, interrupted transfer, retry/idempotency, delete semantics, and large files against actual application workloads.
- Configure CORS narrowly for approved frontend origins only if browser-direct transfers are enabled.
- Define lifecycle/retention and deletion policies, including legal or business retention requirements. Do not assume object storage is a backup.
- Record object key, provider, size, checksum, content type, owner/workspace, and lifecycle status in the application metadata store as appropriate; PostgreSQL remains the metadata system of record.

## GCS-to-R2 migration controls
- Inventory source objects and references before transfer.
- Use a resumable, rate-limited, retry-safe migration job; preserve stable application object identifiers.
- Verify destination object count, byte size, and cryptographic checksums where available.
- Reconcile missing, duplicate, failed, and orphaned objects; produce a signed-off migration report.
- Support a controlled read fallback or rollback window; do not delete GCS source objects before acceptance.
- Switch writes and reads only through a reviewed release plan; avoid dual-write without explicit consistency and reconciliation design.

## Vercel controls
- Configure explicit Vercel projects and root directories for each Next.js app.
- Separate Preview and Production environment variables.
- Only public non-secret values may use NEXT_PUBLIC_ variables.
- Configure production domains and Clerk allowed origins/redirect URLs.
- Protect Preview and Ops according to access policy.
- Verify security headers, CSP, caching and source-map exposure before release.

## Release sequence
1. Provision Railway project and non-production environment.
2. Configure secrets, Neon connectivity, R2 non-production bucket, health checks and private networking.
3. Deploy API and worker to staging.
4. Test API contracts, tenant isolation, wallet concurrency, webhook replay, queue recovery, PDF/R2, and load.
5. Deploy Vercel previews and test authentication and critical journeys.
6. Run GCS-to-R2 inventory, transfer, checksum verification, and reconciliation in a controlled migration window.
7. Cut over production with an explicit rollback window.
8. Verify queue continuity, ledger integrity, webhook idempotency, file access/integrity, latency, errors and resource usage.
9. After acceptance, disable Cloud Run deployment triggers and mark legacy deployment docs SUPERSEDED.

## Rollback
Do not delete Cloud Run services, images, service accounts or deployment configuration during migration. Do not delete GCS objects during the R2 rollback/observation window. Retain a tested rollback route. Do not make destructive database changes as part of hosting/storage migration.

## Open items — NOT VERIFIED
- Railway project/environment/service identifiers and regions.
- Docker build/start commands validated on Railway.
- Railway private networking for selected plan.
- API domain, DNS, TLS and CORS allowlist.
- Worker queue acquisition and shutdown under Railway restarts.
- R2 account, bucket names, jurisdiction/location choice, credentials and lifecycle policy.
- R2 SDK/client compatibility and upload/download integration tests.
- Tenant authorization and signed URL expiry tests.
- GCS object inventory, transfer, checksum reconciliation and rollback evidence.
- Secret inventory and rotation status.
- Database connection limits and pooling configuration.
- Backup/restore RPO and RTO evidence.
- Alerting, log retention and incident ownership.
