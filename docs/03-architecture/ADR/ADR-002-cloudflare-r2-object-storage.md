# ADR-002: Cloudflare R2 Object Storage

- Document ID: MJA-ADR-002
- Status: ACCEPTED — target storage; implementation and migration pending
- Date: 2026-12-18
- Scope: binary object storage for user uploads, generated documents, and application artifacts

## Context
The current architecture documentation references Google Cloud Storage (GCS). The product owner selected Cloudflare R2 as the target object storage while retaining Neon PostgreSQL as the system of record for application data and object metadata. The selection does not establish that an R2 account, bucket, credentials, or application integration exists.

## Decision
- Use Cloudflare R2 as the target object storage.
- Access R2 from trusted backend services (Railway API and worker) through its S3-compatible API.
- Keep buckets private by default. Public access, if ever required, needs a separate threat-modelled decision.
- Keep credentials exclusively in server-side secret configuration; never expose them through Next.js client bundles.
- Keep object ownership, workspace association, lifecycle state, and application metadata in Neon.
- Issue short-lived presigned URLs only after API authorization when browser-direct transfer is required.
- Retain GCS objects as the migration source and rollback copy until migration acceptance and the agreed observation window complete.

## Security and integrity requirements
1. Authorize workspace/resource ownership before upload initiation, signed URL issuance, read, overwrite, or delete.
2. Generate object keys server-side from trusted identifiers; never accept arbitrary client object keys as authority.
3. Use least-privilege R2 credentials and separate development, staging, and production buckets or equivalent isolation.
4. Set explicit maximum object sizes and allowed content types; validate actual content rather than trusting file extensions or client MIME headers.
5. Define checksum verification and idempotent upload completion semantics.
6. Define malware/content scanning requirements for untrusted uploads according to file risk and product policy.
7. Keep presigned URL lifetimes short and constrain operation, object key, and method.
8. Define retention, deletion, and lifecycle policies. R2 is object storage, not by itself a complete backup/archival strategy.
9. Avoid logging credentials, signed query strings, or sensitive object metadata.

## Migration requirements
- Inventory all GCS objects and application references before transfer.
- Preserve stable logical object IDs and application references; avoid exposing provider-specific URLs as durable identifiers.
- Transfer with resumable, bounded, retry-safe jobs.
- Compare object counts, byte sizes, and cryptographic checksums where available.
- Reconcile failed, missing, duplicate, and orphaned objects.
- Test read/write behavior from Railway staging and worker workloads.
- Switch reads/writes through a controlled release; do not introduce dual-write without a defined consistency and reconciliation design.
- Retain GCS source data until cutover, integrity checks, and rollback observation are formally accepted.

## Acceptance criteria
- [ ] R2 development and staging buckets provisioned with private access.
- [ ] S3-compatible client configuration tested from Railway API and Go worker.
- [ ] Upload, download, delete, metadata, signed URL expiry, multipart, large-file, and retry behavior tested.
- [ ] Cross-workspace access tests prove isolation for every object operation.
- [ ] Content-type, size, checksum, and upload completion validation implemented and tested.
- [ ] Secret rotation and least-privilege credential scope verified.
- [ ] GCS inventory and migration reconciliation report approved.
- [ ] Rollback to GCS tested before source objects are deleted.
- [ ] Retention, deletion, and recovery procedures approved.
- [ ] Production cutover evidence linked to release record.

## Consequences
- Application storage integration should use a provider-neutral storage interface so R2-specific details do not spread through domain logic.
- Existing GCS objects require a planned migration; changing environment variables alone is not a migration.
- Signed URLs are bearer capabilities and must be treated as secrets until expiry.
- Storage availability, request limits, transfer behavior, and cost must be validated against actual file volume and access patterns.

## Evidence status
Decision accepted as target. R2 provisioning, SDK integration, security tests, GCS migration, and production cutover are NOT VERIFIED.
