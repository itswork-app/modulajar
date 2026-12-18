# Legacy Deployment Record — Cloud Build / Cloud Run

- Document ID: MJA-OPS-DEP-LEGACY-001
- Status: SUPERSEDED AS TARGET — retained for migration and rollback history
- Superseded by: ADR-001 Vercel + Railway Hosting Target
- Current target runbook: RAILWAY_VERCEL_TARGET.md

## Historical context
The repository previously used Google Cloud Build to build and deploy Fastify API and Go worker to Google Cloud Run. The root cloudbuild.yaml and historical GitHub Actions deployment workflows represent that legacy deployment path.

## Important
This file is retained as a historical operational record and possible rollback reference. It is NOT the active target deployment instruction.

Do not execute Cloud Build or Cloud Run commands as the intended new deployment path. Do not delete legacy resources or disable deployment triggers until Railway cutover has passed acceptance and rollback criteria.

The Railway/Vercel target is accepted at architecture decision level; provisioning, migration, and production deployment remain NOT VERIFIED.
