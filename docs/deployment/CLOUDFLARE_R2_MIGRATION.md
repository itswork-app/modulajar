# Cloudflare R2 Storage Migration

Status: **DECIDED — IMPLEMENTATION IN PROGRESS**

## Decision

Cloudflare R2 is the target object-storage provider for ModulAjar. Neon PostgreSQL remains the system of record for application metadata and object references.

## Environment isolation

| Environment | Bucket | Access |
|---|---|---|
| Staging | `modulajar-staging` | Private |
| Production | `modulajar-production` | Private |

Do not reuse credentials or buckets across environments.

## Runtime contract

The API and Go worker must use the S3-compatible endpoint:

`https://<ACCOUNT_ID>.r2.cloudflarestorage.com`

Required secrets/configuration:

- `R2_ACCOUNT_ID`
- `R2_ACCESS_KEY_ID`
- `R2_SECRET_ACCESS_KEY`
- `R2_BUCKET`

The endpoint is derived from the account ID. Credentials must be scoped to the required buckets and kept in the runtime secret manager; never commit credentials to Git.

## Security and behavior requirements

1. Buckets remain private; no public bucket access.
2. Downloads use short-lived presigned GET URLs (default 10 minutes).
3. Object keys remain workspace-scoped and deterministic.
4. Uploads set explicit content type and private cache policy.
5. API authorization must verify workspace ownership before issuing a signed URL.
6. Worker must fail closed in production if required storage configuration is missing; it must not silently report a generated artifact as durable.
7. Upload retries must be safe for the same deterministic object key.
8. Do not delete existing GCS objects or references as part of the cutover. Migration/backfill and rollback are separate, reviewed operations.

## Implementation sequence

- [x] Select R2 as the target provider.
- [x] Create an isolated feature branch from the staged source baseline.
- [ ] Implement and test the TypeScript S3/R2 adapter.
- [ ] Implement and test the Go S3/R2 adapter.
- [ ] Reconcile all GCS-specific call sites, metrics, URI formats, and documentation.
- [ ] Add staging-only R2 credentials after buckets and scoped API token exist.
- [ ] Run integration tests against a disposable staging object prefix.
- [ ] Verify upload, HEAD/exists, download, presigned GET, content type, and workspace authorization.
- [ ] Approve a controlled staging deployment and smoke test.
- [ ] Plan production cutover only after staging evidence is accepted.

## Current limitations

R2 has not yet been provisioned or connected. The application still contains GCS-specific implementations and must not be deployed as an R2-ready build until both runtime adapters and their tests pass.
