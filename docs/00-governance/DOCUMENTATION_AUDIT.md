# Documentation Audit — ModulAjar

- Document ID: MJA-AUD-001
- Version: 1.1.0
- Audit date: 2026-12-18
- Baseline reviewed: main at commit c0954896310493d247c3b803a916082a91a4b4f7
- Scope: repository documentation structure, architecture and deployment documentation, selected domain/API/job/billing/observability contracts
- Method: read-only source inspection; no runtime or production verification
- Status: PARTIAL — further inventory and code-to-document reconciliation required

## 1. Executive conclusion

The repository has useful engineering specifications, but documentation control and consistency are not yet sufficient to support a defensible production-readiness or ISO-alignment claim. The highest-priority issues are competing canonical directories, stale audit baselines, architecture/deployment drift, and missing evidence traceability.

The target hosting decision is Vercel for frontend applications and Railway for Fastify API and Go worker. Neon and Clerk remain. Cloudflare R2 is the selected target object storage; GCS is retained only as the migration source and rollback path until R2 cutover acceptance. These are target architecture decisions only. Provisioning, data migration, and production deployment have not been verified.

## 2. Findings register

| Finding ID | Severity | Finding | Evidence / affected documents | Required action | Status |
|---|---|---|---|---|---|
| DOC-001 | High | Legacy docs/canonical/README.md claimed immutable authority while docs/README.md already defined docs/canon as current contract candidates | docs/README.md; docs/canon/; docs/canonical/README.md | Updated docs/README.md and docs/canonical/README.md to clarify authority; full contract reconciliation remains open | IN BRANCH |
| DOC-002 | Critical | Historical audit report is stale relative to repository evolution | docs/AUDIT_REPORT_FULL.md describes 7 migrations and older branch/commit context; current repository inventory previously identified migrations 001–024 | Mark historical snapshot; create current audit with commit, scope, evidence, and NOT VERIFIED status | OPEN |
| DOC-003 | High | Architecture spec describes Cloud Run and older runtime baselines | docs/canonical/ARCHITECTURE.md | Updated in this branch to Vercel + Railway + R2 target; verify implementation separately | IN BRANCH |
| DOC-004 | High | Cloud Build guide reads as active deployment instruction despite target platform decision | docs/deployment/CLOUD_BUILD.md and cloudbuild.yaml | Legacy guide marked superseded as target; retain rollback evidence | IN BRANCH |
| DOC-005 | High | Production readiness claims lack consistent links to test runs and objective evidence | docs/AUDIT_REPORT_FULL.md and related audit reports | Introduce evidence index and requirement-to-test traceability; mark unsupported claims NOT VERIFIED | OPEN |
| DOC-006 | High | Billing webhook contract must be reconciled against transactional failure handling | docs/canon/04-billing-contract.md | Verify event reservation, business transaction, retry behavior, and ledger idempotency in code/tests | OPEN |
| DOC-007 | High | Tenant isolation statements are primarily narrative and need adversarial cross-workspace tests | docs/canon/02-api-contract.md and domain contracts | Map every workspace-scoped route/query to negative authorization tests | OPEN |
| DOC-008 | Medium | Observability metric names and units are duplicated across canon and implementation | docs/canon/05-observability.md and metrics source | Generate/verify metric inventory from implementation; document units, labels, cardinality and alert thresholds | OPEN |
| DOC-009 | Medium | Document ownership, approval, versioning, and supersession rules are not consistently represented | Multiple docs directories | Apply document control metadata and PR-based change control | IN BRANCH |
| DOC-010 | Medium | Existing deployment docs do not yet define Railway operational acceptance and rollback evidence | docs/deployment | Added target runbook; open items require environment-specific validation | IN BRANCH |

## 3. Work performed in this branch

- Added document control policy and status vocabulary.
- Added initial standards register with explicit applicability caveats.
- Added decision register for hosting, identity, database, and object storage decisions.
- Added ADR-001 for Vercel + Railway target architecture.
- Added ADR-002 for Cloudflare R2 object storage and GCS migration controls.
- Added Railway/Vercel/R2 target deployment runbook with service boundaries, security controls, release sequence, rollback, and NOT VERIFIED items.
- Updated canonical architecture spec to reflect Vercel + Railway + R2 target architecture.
- Updated canonical index to clarify that docs/canon and docs/canonical still require reconciliation.
- Marked Cloud Build / Cloud Run deployment guide as superseded target guidance while preserving it for rollback history.

No application code, infrastructure configuration, secrets, DNS, database, or production deployment was changed.

## 4. Standards alignment approach

This audit uses the standards register as a reference baseline, not a declaration of conformity. The next step is to create an applicability matrix that maps each selected standard/control to internal requirements, implementation artifacts, verification procedures, results, and evidence.

No certification or full ISO conformity claim is made.

## 5. Limitations

- The review is based on repository documents and selected source snapshots, not a full clause-by-clause standard assessment.
- Runtime behavior, production environment variables, Railway/Vercel configuration, R2 account/bucket configuration, cloud account settings, DNS, backups, and live service status were not inspected.
- Historical audit findings have not all been re-tested against current code.
- The current main branch may have changed since the recorded baseline commit; rebase/review against latest main is required before merge.

## 6. Exit criteria for documentation baseline

- [ ] Full inventory of docs/, root docs, ADRs, contracts, runbooks, and audit reports.
- [ ] Resolve docs/canon vs docs/canonical ownership and duplicate contracts.
- [ ] Mark stale audit reports as historical snapshots with explicit baseline commits.
- [ ] Create requirements catalog with stable IDs and measurable acceptance criteria.
- [ ] Create requirement-to-design-to-code-to-test-to-evidence traceability matrix.
- [ ] Reconcile API, domain, job lifecycle, billing, storage, security, and observability contracts with current implementation.
- [ ] Create security/privacy risk register and applicability mapping.
- [ ] Validate Railway Docker builds, health checks, worker lifecycle, secrets, private networking, Neon connectivity, and R2 access in staging.
- [ ] Define and test GCS-to-R2 migration, object integrity verification, backup/restore, RPO/RTO, incident response, monitoring and release gates.
- [ ] Complete review and merge through pull request; do not deploy as part of this documentation change.

## 7. Change history

| Version | Date | Change |
|---|---|---|
| 1.0.0 | 2026-12-18 | Initial documentation audit baseline and target hosting reconciliation |
| 1.1.0 | 2026-12-18 | Selected Cloudflare R2 as target object storage; documented migration and rollback controls |
