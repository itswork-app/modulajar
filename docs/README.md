# ModulAjar Documentation System

- Document ID: MJA-DOC-INDEX-001
- Version: 1.2.0
- Status: DRAFT — controlled through pull request
- Effective date: 2026-12-18
- Owner: ModulAjar Product / Engineering

## Purpose
This index is the entry point for controlled requirements, architecture, security, quality, operations and audit evidence.

## Authority and precedence
1. Approved product and business decisions are recorded in the Decision Register.
2. Approved requirements and acceptance criteria define expected behavior.
3. Approved architecture decisions and contracts define technical design.
4. Source code, migrations, infrastructure configuration and executed tests are implementation evidence; they do not silently amend requirements.
5. Audit reports are point-in-time assessments, not normative specifications.
6. Where documents conflict, record a finding and resolve through a reviewed change.

## Controlled structure

| Area | Purpose | Entry point |
|---|---|---|
| Governance | Document control, standards, decisions and audit register | [00-governance](./00-governance/) |
| Product | Product scope, personas, outcomes and acceptance | Inventory and authoring pending |
| Requirements | Functional/non-functional requirements | Inventory and reconciliation pending |
| Architecture | Context, components, data, interfaces and ADRs | [canon](./canon/), [ADR-001 hosting](./03-architecture/ADR/ADR-001-vercel-railway-hosting.md), [ADR-002 R2 storage](./03-architecture/ADR/ADR-002-cloudflare-r2-object-storage.md) |
| Security | Threat model, access control, privacy | Inventory and evidence audit pending |
| Quality | Quality plan, test strategy and traceability | Existing CI/test evidence requires reconciliation |
| Operations | Deployment, backup, recovery and observability | [deployment](./deployment/) |
| Verification | Verification matrix, validation and release readiness | Existing checklists require evidence refresh |
| Audit | Findings and evidence history | [Documentation audit](./00-governance/DOCUMENTATION_AUDIT.md) |

## Legacy and transitional material
- docs/canon/ contains current technical contract candidates. They are not automatically Approved; reconcile each against current code and tests.
- docs/canonical/ is a legacy specification set with older stack assumptions and original product scope. Preserve it for history; do not use it as the current architecture authority. The architecture file in that folder is a transition reference to the accepted Vercel/Railway/R2 target.
- Existing audit reports and release checklists are point-in-time records. Their evidence date and baseline commit must remain visible.
- Historical reports are not deleted during this baseline.

## Document status vocabulary
- DRAFT: being authored; not normative.
- IN_REVIEW: awaiting review.
- APPROVED: reviewed and accepted as normative.
- SUPERSEDED: replaced; retained for traceability.
- HISTORICAL: point-in-time record; not a current conformance claim.
- NOT VERIFIED: evidence absent, stale, incomplete or not independently reproduced.
- BLOCKED: assessment depends on an unresolved prerequisite.

## Change control
Changes to approved requirements, architecture, security controls or acceptance criteria require a change rationale, impact analysis, updated documents and traceability, PR review, and verification evidence where applicable.

## Important limitation
This documentation baseline is not an ISO certification or assertion that every referenced clause is implemented. The standards register identifies reference baselines; clause-level assessment requires normative publications, applicability decisions and objective evidence.
