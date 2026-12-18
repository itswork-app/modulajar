# Document Control — ModulAjar

- Document ID: MJA-GOV-DOC-001
- Version: 1.0.0
- Status: DRAFT
- Owner: ModulAjar Product/Engineering
- Approval: pending pull-request review

## Purpose
Define how repository documents are identified, reviewed, approved, changed, superseded, and retained. This control supports lifecycle information management; it does not claim ISO certification.

## Normative hierarchy
1. Approved product and governance decisions.
2. Approved requirements and acceptance criteria.
3. Approved architecture decisions and architecture descriptions.
4. Approved interface, data, security, quality, and operational specifications.
5. Implementation and test evidence.
6. Audit reports and historical records.

Lower-level documents MUST NOT silently override higher-level approved decisions. Conflicts are recorded and resolved through a reviewed change.

## Document metadata
Controlled documents SHOULD include document ID, title, version, status, owner, approver when approved, dates, scope, references, and change history.

Allowed statuses: DRAFT, IN_REVIEW, APPROVED, SUPERSEDED, ARCHIVED. Only APPROVED documents are normative. Superseded documents remain in version control and link to replacements.

## Change control
Changes to approved requirements, architecture, security controls, data contracts, or release gates MUST use a pull request. The PR states rationale, affected document IDs, implementation impact, risks, validation evidence, and rollback considerations. Historical audit conclusions must not be silently rewritten.

Code/configuration changes are outside a documentation-only PR unless separately authorized. Repository review/merge evidence records approval; authors must not self-declare external certification.

## Traceability
Requirements and controls use stable IDs. Each applicable item links to architecture/design, implementation location, verification method, result, and evidence. Missing evidence is NOT VERIFIED, never PASS.

## Standards alignment
This control is informed by ISO/IEC/IEEE 15289 and ISO/IEC/IEEE 12207. Applicability and conformity must be assessed against licensed standard text and organizational scope. This document is not a clause-by-clause conformity claim.
