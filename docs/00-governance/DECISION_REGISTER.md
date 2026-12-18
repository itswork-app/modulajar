# Architecture and Governance Decision Register

- Document ID: MJA-GOV-DEC-001
- Version: 1.2.0
- Status: DRAFT

| Decision ID | Date | Decision | Status |
|---|---|---|---|
| MJA-ADR-001 | 2026-12-18 | Vercel hosts frontend applications; Railway hosts Fastify API and Go worker | ACCEPTED target; deployment NOT VERIFIED |
| MJA-ADR-002 | 2026-12-18 | Cloudflare R2 is target object storage; GCS retained only as migration source/rollback until cutover acceptance | ACCEPTED target; migration NOT VERIFIED |
| MJA-ADR-003 | 2026-12-18 | Retain Neon PostgreSQL and Clerk identity; no Supabase migration | ACCEPTED |
| MJA-ADR-004 | 2026-12-18 | Target hosting/storage documentation is not evidence of completed deployment or migration | ACCEPTED |

Each material decision requires an ADR recording context, decision, consequences, alternatives, status, and evidence. Superseded decisions remain traceable.
