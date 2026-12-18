# Architecture Specification — ModulAjar

- Document ID: MJA-ARC-001
- Version: 2.0.0
- Status: DRAFT — target architecture; deployment not verified
- Decision record: [ADR-001 Vercel + Railway](../03-architecture/ADR/ADR-001-vercel-railway-hosting.md)

## Target technology and hosting

| Component | Technology | Target hosting |
|---|---|---|
| Frontend applications | Next.js | Vercel |
| Identity and authentication | Clerk | Clerk managed service |
| API | TypeScript + Fastify | Railway persistent service |
| Core and background worker | Go | Railway persistent service |
| Database | PostgreSQL 16+ | Neon |
| Queue | Existing database-backed job queue; implementation contract governs | Neon PostgreSQL |
| Artifact storage | Google Cloud Storage | Google Cloud (interim; migration requires separate ADR) |
| Payments | Xendit integration | External provider |
| AI | Existing provider adapter(s) | Provider-managed services |

This is the approved target architecture, not evidence of deployed infrastructure. Railway/Vercel project configuration, domains, secrets, network paths, and production cutover remain NOT VERIFIED.

## Service boundaries

- Next.js frontends MUST NOT connect directly to PostgreSQL. Application data access flows through the Fastify API.
- The Fastify API verifies Clerk identity and enforces workspace membership and authorization on every protected operation.
- The Go worker processes asynchronous jobs independently from request/response handling.
- The worker MUST NOT be exposed as a public user-facing API. Use private networking only when service-to-service communication requires it; database-backed queue polling does not require a public worker endpoint.
- All database connections use TLS and a controlled connection budget. Use a pooled Neon connection endpoint where appropriate.
- Artifact storage credentials remain server-side and least-privileged.
- AI calls go through provider adapters; business logic must not contain uncontrolled provider-specific prompt or transport coupling.

## Deployment and release constraints

- Vercel is the target for frontend deployment.
- Railway is the target for API and worker deployment.
- CI remains responsible for build, lint, unit/integration tests, migration validation, and security checks.
- Database migrations run as a single controlled release operation, not concurrently at every service startup.
- Production secrets MUST NOT be committed to source control, exposed in frontend bundles, or emitted in logs.
- Cloud Run/Cloud Build remains a legacy rollback path until Railway cutover acceptance; it is not the target deployment path.

## Quality attributes

Architecture decisions and verification must cover availability, performance efficiency, compatibility, usability, reliability, security, maintainability, and safety. Measurable quality requirements and acceptance thresholds are maintained in the NFR and quality-plan documents; values not yet approved must be marked TBD rather than invented.

## References

- ADR-001 Vercel + Railway Hosting Target
- Canonical domain, API, job lifecycle, billing, and observability contracts in docs/canon/
- Deployment target runbook in docs/deployment/RAILWAY_VERCEL_TARGET.md
