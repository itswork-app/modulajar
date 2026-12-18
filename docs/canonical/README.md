# Canonical Specification Index — ModulAjar

- Document ID: MJA-ARC-INDEX-001
- Status: DRAFT — consolidation in progress

This folder contains product/domain specifications retained from the earlier ModulAjar v1 baseline. Documents are not automatically immutable or approved merely because they are stored here. Normative status is controlled by document metadata and the governance process in docs/00-governance/DOCUMENT_CONTROL.md.

## Current architecture decision
The target hosting architecture is Vercel for frontend applications and Railway for Fastify API and Go worker. Neon remains the PostgreSQL system of record; Clerk remains identity; Google Cloud Storage remains interim artifact storage. See [ADR-001](../03-architecture/ADR/ADR-001-vercel-railway-hosting.md) and [Architecture Specification](./ARCHITECTURE.md).

## Existing domain references
- [Architecture](./ARCHITECTURE.md)
- [ID Specification](./ID-SPEC.md)
- [Slot Contracts](./SLOT_CONTRACTS.md)
- [Verification](./VERIFICATION.md)
- [PDF Rendering](./PDF_RENDER_SPEC.md)
- [Workspace Model](./WORKSPACE_MODEL.md)
- [PR Governance](./PR_GOVERNANCE.md)

## Canonical documentation consolidation
The repository also contains docs/canon/. The two locations currently have overlapping authority claims. Until a dedicated reconciliation PR is completed, do not assume either directory is the sole source of truth. Record conflicts in the documentation audit register and resolve them without deleting historical records.
