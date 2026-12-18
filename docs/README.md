# ModulAjar Documentation System

**Document ID:** MA-DOC-INDEX-001  
**Version:** 1.0.0  
**Status:** CONTROLLED BASELINE — proposed through PR  
**Effective date:** 2026-12-18  
**Owner:** ModulAjar Product / Engineering

## Purpose

This index defines the controlled documentation system for ModulAjar. It is the entry point for locating approved requirements, architecture, security, quality, operations and audit evidence.

## Authority and precedence

1. Approved product and business decisions are recorded in the Decision Register.
2. Approved requirements and acceptance criteria define expected product behavior.
3. Approved architecture decisions and contracts define technical design.
4. Source code, migrations, infrastructure configuration and executed tests are implementation evidence; they do not silently amend requirements.
5. Audit reports are point-in-time assessments, not normative specifications.
6. Where documents conflict, record a finding in the Documentation Audit Register. Do not silently choose one interpretation. Resolve through a reviewed change and update traceability.

## Controlled structure

| Area | Purpose | Current entry point |
|---|---|---|
| Governance | Document control, standards, decisions, risks, change control | [00-governance](./00-governance/README.md) |
| Product | Product scope, personas, outcomes and acceptance | Planned; inventory before authoring |
| Requirements | Functional and non-functional requirements | Planned; reconcile existing contracts first |
| Architecture | Context, components, data, interfaces and ADRs | Existing technical contracts in [canon](./canon/) pending reconciliation |
| Security | Threat model, access control, privacy and security requirements | Planned; evidence audit required |
| Quality | Quality plan, test strategy and traceability | Planned; existing CI/test evidence to be reconciled |
| Operations | Deployment, backup, recovery, incident and observability | [deployment](./deployment/) and [canon/05-observability](./canon/05-observability.md) |
| Verification | Verification matrix, validation and release readiness | Existing checklists are historical until evidence is refreshed |
| Audit | Findings, evidence index and audit history | [Documentation audit](./08-audit/DOCUMENTATION_AUDIT.md) |

## Legacy and transitional material

- `docs/canon/` contains technical contracts that remain useful reference material. They are **not automatically approved** merely because their filenames say Canon. Each document must be reconciled against current code and tests before being assigned Approved status.
- `docs/canonical/` is a legacy specification set with older stack assumptions and a narrower original product scope. Preserve it for history; do not use it as the current architecture authority.
- Existing audit reports and release checklists are point-in-time records. Their status and evidence date must be visible wherever they are referenced.
- Existing reports are not deleted during this baseline.

## Document status vocabulary

- **Draft:** being authored; not an implementation authority.
- **In Review:** awaiting designated review.
- **Approved:** reviewed, versioned and accepted as normative.
- **Superseded:** replaced by a newer controlled document; retained for traceability.
- **Historical:** point-in-time record; not a current conformance claim.
- **Not Verified:** evidence is absent, stale, incomplete or not independently reproduced.
- **Blocked:** cannot be assessed until a dependency is resolved.

## Change control

Changes to Approved requirements, architecture, security controls or acceptance criteria require:
1. Change ID and rationale.
2. Impact analysis across requirements, APIs, data, security, operations and tests.
3. Updated affected documents and traceability links.
4. Review and approval recorded in the PR.
5. Evidence from CI or controlled manual verification where applicable.

## Important limitation

This repository documentation baseline is not an ISO certification, conformity assessment or assertion that every referenced standard clause is implemented. The standards register identifies guidance and project applicability; clause-level assessment requires access to the applicable normative publications and documented evidence.
