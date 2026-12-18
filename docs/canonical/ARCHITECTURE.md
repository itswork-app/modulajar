# Architecture Specification — ModulAjar

- Document ID: MJA-ARC-001
- Version: 2.1.0
- Status: DRAFT — target architecture; deployment not verified
- Decision record: [ADR-001 Vercel + Railway](../03-architecture/ADR/ADR-001-vercel-railway-hosting.md)
- Storage decision: [ADR-002 Cloudflare R2](../03-architecture/ADR/ADR-002-cloudflare-r2-object-storage.md)

## Target technology and hosting

| Component | Technology | Target hosting |
|---|---|---|
| Frontend applications | Next.js | Vercel |
| Identity and authentication | Clerk | Clerk managed service |
| API | TypeScript + Fastify | Railway persistent service |
| Core and background worker | Go | Railway persistent service |
| Database | PostgreSQL 16+ | Neon |
| Queue | Existing database-backed job queue; implementation contract governs | Neon PostgreSQL |
| Object storage | S3-compatible object API | Cloudflare R2 |
| Payments | Xendit integration | External provider |
| AI | Existing provider adapter(s) | Provider-managed services |

This is the approved target architecture, not evidence of deployed infrastructure. Railway/Vercel project configuration, R2 buckets, domains, secrets, network paths, object migration, and production cutover remain NOT VERIFIED. Google Cloud Storage is retained only as legacy source/rollback storage until R2 migration acceptance.

## Service boundaries

- Next.js frontends MUST NOT connect directly to PostgreSQL. Application data access flows through the Fastify API.
- The Fastify API verifies Clerk identity and enforces workspace membership and authorization on every protected operation.
- The Go worker processes asynchronous jobs independently from request/response handling.
- The worker MUST NOT be exposed as a public user-facing API. Use private networking only when service-to-service communication requires it; database-backed queue polling does not require a public worker endpoint.
- All database connections use TLS and a controlled connection budget. Use a pooled Neon connection endpoint where appropriate.
- Object storage access is server-side through a defined storage abstraction. Browser-direct transfer, if required, uses narrowly scoped short-lived presigned URLs issued only after API authorization.
- Buckets remain private by default. Object keys are generated/validated server-side and bound to workspace/resource ownership; object-key secrecy is not authorization.
- PostgreSQL remains the system of record for object metadata and ownership. Object bytes reside in R2.
- AI calls go through provider adapters; business logic must not contain uncontrolled provider-specific prompt or transport coupling.

## Deployment and release constraints

- Vercel is the target for frontend deployment.
- Railway is the target for API and worker deployment.
- Cloudflare R2 is the target for object storage.
- CI remains responsible for build, lint, unit/integration tests, migration validation, and security checks.
- Database migrations run as a single controlled release operation, not concurrently at every service startup.
- Production secrets MUST NOT be committed to source control, exposed in frontend bundles, or emitted in logs.
- GCS-to-R2 migration must be inventory-driven, retry-safe, checksum-verified, and reversible during the approved observation window.
- Cloud Run/Cloud Build remains a legacy rollback path until Railway cutover acceptance; it is not the target deployment path.

## Quality attributes

Architecture decisions and verification must cover availability, performance efficiency, compatibility, usability, reliability, security, maintainability, and safety. Measurable quality requirements and acceptance thresholds are maintained in the NFR and quality-plan documents; values not yet approved must be marked TBD rather than invented.

## References

- ADR-001 Vercel + Railway Hosting Target
- ADR-002 Cloudflare R2 Object Storage
- Canonical domain, API, job lifecycle, billing, and observability contracts in docs/canon/
- Deployment target runbook in docs/deployment/RAILWAY_VERCEL_TARGET.md
