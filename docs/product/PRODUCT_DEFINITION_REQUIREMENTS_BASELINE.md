# ModulAjar — Product Definition & Requirements Baseline (PDRB)

| Field | Value |
|---|---|
| Document ID | MA-PDRB-001 |
| Version | 1.0-draft |
| Status | Draft baseline for product review |
| Product | ModulAjar — AI Teacher OS Indonesia |
| Repository | `itswork-app/modulajar` |
| Owner | Product Owner |
| Effective date | 2026-12-18 |
| Supersedes | No consolidated product baseline |
| Classification | Internal product and engineering specification |

> **Baseline rule:** This document defines product intent and requirements. It does not certify that an existing UI, API, worker, integration, or deployment implements them. Implementation status must be proven separately through code inspection, automated tests, operational evidence, and acceptance records.

## 1. Purpose and authority

This PDRB establishes one coherent product definition for ModulAjar and is the product-level reference for subsequent requirements, architecture, UX, implementation, verification, and release planning.

It is intended to resolve inconsistencies among legacy product notes, wizard specifications, template documents, billing documents, workspace documents, and historical capability claims. Where legacy documents conflict with this baseline, the conflict must be recorded and reconciled; no implementation or migration is implied merely by this document.

### 1.1 Product decision status

| Decision | Status | Baseline |
|---|---|---|
| Product direction | Accepted | AI Teacher OS for Indonesian educators |
| Initial curriculum/grade scope | **Accepted by Product Owner** | SD kelas 4 pilot |
| Architecture scope | **Accepted by Product Owner** | Universal/extensible beyond the pilot |
| Individual teacher experience | Proposed baseline | Primary launch persona |
| Institutional/school experience | Partially specified | Capability intent exists; launch entitlement and multi-seat scope remain TBD |
| Monetization | **Accepted by Product Owner** | Hybrid Subscription + PAYG; plan prices, included usage, PAYG packs, expiry, and lifecycle parameters remain TBD; see `docs/product/MONETIZATION_ENTITLEMENT_SPECIFICATION.md` |
| AI providers | Existing technical capability; policy TBD | Provider adapters exist; routing, model selection, and cost policy require separate controlled specification |
| Hosting target | Accepted in separate architecture decision | Vercel for Next.js; Railway for API and Go worker; Neon PostgreSQL remains SSOT |
| Object storage | Migration status unverified | Cloudflare R2 is the target direction; do not claim GCS-to-R2 migration complete |
| Production release | Not authorized by this document | Requires independent release gates |

### 1.2 Normative language

The terms **MUST**, **MUST NOT**, **SHOULD**, **SHOULD NOT**, and **MAY** express requirement strength. Each requirement has a stable identifier for traceability.

## 2. Product vision

**ModulAjar helps Indonesian teachers plan teaching, create and improve learning documents, and manage their teaching-administration work in one dependable workspace—with AI assistance and teacher control.**

ModulAjar is not merely a prompt interface or a one-click document generator. It is a teacher productivity platform whose value is the complete workflow:

1. Establish the teacher's teaching context.
2. Plan learning topics and objectives.
3. Generate structured teaching-administration documents.
4. Review, edit, improve, and validate the documents.
5. Export, retrieve, and reuse approved work.
6. Track usage and, when approved, manage paid entitlements.

The teacher remains accountable for reviewing educational content before using it. AI output is a draft or recommendation, not an authoritative curriculum source or a substitute for professional judgment.

## 3. Product goals and non-goals

### 3.1 Goals

- **G-01 — Reduce administrative effort:** reduce repetitive preparation and formatting work for teachers.
- **G-02 — Improve document consistency:** produce structured documents with predictable sections, metadata, and export behavior.
- **G-03 — Keep teachers in control:** allow review and editing before a document is treated as final.
- **G-04 — Make AI output inspectable:** show generation status, validation feedback, and document version history.
- **G-05 — Establish a reliable foundation:** provide tenant isolation, durable job processing, traceable billing events, and observable operations.
- **G-06 — Validate a focused pilot:** verify product usefulness and quality for SD kelas 4 before widening curriculum coverage.
- **G-07 — Preserve extensibility:** avoid hard-coded grade-4 assumptions in core domain contracts.

### 3.2 Non-goals for the initial pilot

Unless separately approved, the initial pilot does not include:
- Full coverage of every Indonesian education level and curriculum.
- A student-facing learning management system, student accounts, attendance, grading, or classroom delivery platform.
- A parent portal or parent communication suite.
- A complete school ERP, finance, HR, or asset-management system.
- Autonomous publishing or submission of AI-generated documents without teacher review.
- Guaranteed official curriculum compliance solely because a document was generated by AI.
- WhatsApp/Telegram automation as a launch dependency.
- A public marketplace for teacher-created content.
- Multi-provider AI model selection exposed as a user-facing feature.

## 4. Target users and stakeholders

### 4.1 Primary persona — Individual teacher

An Indonesian teacher who needs to plan learning activities and prepare teaching documents with limited time and varying levels of digital proficiency.

**Needs**
- Enter teaching context once and reuse it.
- Select grade, subject, semester, and learning topics without navigating complex technical settings.
- Generate useful drafts quickly.
- Edit individual sections without regenerating the entire document.
- Understand what is incomplete, uncertain, or needs teacher review.
- Export and retrieve prior work reliably.

### 4.2 Secondary persona — School administrator

A school leader or delegated administrator who may need to configure school identity, manage teacher access, and understand document-production activity.

This persona is a product direction, but the launch entitlement model, number of seats, administrator permissions, and commercial packaging are **TBD**. Do not infer that a complete multi-seat institutional subscription is already approved.

### 4.3 Internal stakeholders

- Product owner: approves scope, priorities, and commercial decisions.
- Engineering: implements and maintains the product.
- Operations: monitors availability, job processing, cost, and incidents.
- Support: handles user issues and payment/document disputes.

## 5. Product scope and curriculum architecture

### 5.1 Pilot boundary

The first validated curriculum experience is **SD kelas 4**. Pilot content, templates, examples, and acceptance tests may be restricted to this grade.

### 5.2 Universal architecture requirement

The domain model MUST support growth beyond SD kelas 4 without requiring a redesign of tenant identity, document lifecycle, job processing, or billing.

At minimum, curriculum context must be represented through explicit, versionable data concepts:
- Education level (e.g. SD, SMP, SMA, SMK).
- Grade or class.
- Phase, where applicable.
- Curriculum identifier and version.
- Subject or learning area.
- Academic year and semester.
- Learning topic and learning objective.
- Document type and template version.

The system MUST NOT treat a grade number as globally unique without its education-level context. It MUST NOT assume every education level shares the same phase, subject taxonomy, learning-objective structure, or document requirements.

### 5.3 Curriculum data governance

- Curriculum catalog entries MUST have provenance, version, and effective status.
- AI MUST NOT silently invent official curriculum references or claim official approval.
- Where authoritative source data is unavailable, the UI MUST identify the content as a suggested draft and allow teacher correction.
- Curriculum catalog updates MUST be traceable and must not silently rewrite previously approved document versions.
- The initial pilot MUST use a reviewed and explicitly identified SD kelas 4 catalog/template set.

## 6. Product capability model

### 6.1 Teacher Workspace

Purpose: establish a reusable teaching context and a clear starting point.

Expected capabilities:
- Teacher profile and teaching identity.
- School identity associated with the active workspace.
- Teaching assignments: education level, grade, subject, academic year, and semester.
- Dashboard for recent work, active generation jobs, and relevant actions.
- Search and retrieval of the teacher's documents.

### 6.2 Teaching Planner

Purpose: help teachers organize learning before generating documents.

Expected capabilities:
- Select or review curriculum topics.
- Suggest topic sequences from a known catalog.
- Allow teacher reorder, add, remove, and edit actions.
- Capture context and notes that guide document generation.
- Preserve the teacher-approved plan as the input to subsequent generation.

AI suggestions MUST be distinguishable from teacher-confirmed choices.

### 6.3 AI Document Studio

Purpose: generate and manage teaching-administration documents.

Initial candidate document types, subject to product validation and template readiness:
- Modul Ajar.
- Alur Tujuan Pembelajaran (ATP).
- Program Tahunan (Prota).
- Program Semester (Promes).

The pilot MUST clearly identify which document types are actually supported and tested. The existence of a route, template record, or specification is not sufficient proof of a working capability.

### 6.4 Document Intelligence

Purpose: make generated content reviewable, editable, and dependable.

Expected capabilities:
- Structured document editor.
- Section-level edit and AI-assisted revision.
- Preview and export.
- Immutable document version history or equivalent auditable version semantics.
- Quality checks with actionable explanations.
- Clear distinction between generated, edited, reviewed, and exported states.
- Document provenance: generation/template/model metadata as permitted by privacy and security policy.

A quality score MUST NOT be presented as proof of curriculum correctness. The evaluator's criteria, limitations, and version MUST be identifiable.

### 6.5 School Workspace

Purpose: support school identity and future coordinated use.

Potential capabilities:
- Institution profile and school identity.
- Teacher membership and role management.
- Shared school templates and letterhead.
- Aggregate usage and document activity.

The boundary between personal workspace and institution workspace, the organization-to-workspace mapping, invitation flow, role matrix, and multi-seat entitlements MUST be reconciled into one authoritative specification before institutional launch.

### 6.6 Billing and entitlement

Purpose: provide transparent and auditable access to paid capabilities.

The approved commercial model is **Hybrid Subscription + PAYG**. Subscription grants feature access and a defined periodic AI allowance; PAYG purchases add-on AI usage and do not independently unlock subscription-only features. Detailed entitlement, reservation, settlement, payment, refund, and reconciliation requirements are defined in `docs/product/MONETIZATION_ENTITLEMENT_SPECIFICATION.md`.

Plan names, prices, included quotas, PAYG pack sizes/rates, expiry, renewal/grace/cancellation rules, and school seat pricing remain **TBD**. The approved model does not authorize production billing activation.

## 7. Key user journeys

### 7.1 First-time teacher journey

1. User signs up and authenticates.
2. User completes the minimum teacher profile.
3. User selects or confirms school identity and workspace.
4. User selects teaching context for the SD kelas 4 pilot.
5. User reviews the available topics/plan.
6. User chooses a supported document type and template.
7. User reviews generation inputs and confirms generation.
8. System creates a durable generation job and shows its status.
9. User opens the generated draft, reviews quality feedback, and edits as needed.
10. User exports or saves the document and can retrieve it later.

The onboarding flow MUST avoid asking for information that is not needed for the user's immediate task. Conflicting legacy onboarding descriptions must be reconciled before implementation changes.

### 7.2 Returning teacher journey

1. User opens the workspace.
2. System shows recent documents and active jobs.
3. User resumes a draft or starts a new task using saved teaching context.
4. User can inspect previous versions and export the required version.

### 7.3 Batch planning/generation journey

1. Teacher selects an academic period and a reviewed topic set.
2. Teacher confirms the scope and document types.
3. System presents a clear estimate of required usage before execution, once the commercial model is approved.
4. System creates trackable jobs with per-item status.
5. Partial failures are visible and retryable without duplicating completed work or charging twice.
6. Teacher reviews the resulting documents.

Batch limits and pricing units must be consistent across product UI, API contract, worker behavior, and ledger.

### 7.4 Institutional journey

Institutional onboarding, invitation, seat assignment, centralized billing, and cross-teacher reporting remain **TBD**. Existing screens or documents do not constitute approval of these workflows.

## 8. Functional requirements

Priority definitions: **P0** = required for pilot release; **P1** = important after pilot; **P2** = later capability. Priorities are proposed baseline priorities and require implementation mapping.

### 8.1 Identity, profile, and workspace

| ID | Requirement | Priority |
|---|---|---|
| FR-IAM-001 | The system MUST authenticate users through the approved identity provider. | P0 |
| FR-IAM-002 | A user MUST be associated with an explicitly identified workspace context before accessing tenant-scoped data. | P0 |
| FR-IAM-003 | The system MUST enforce tenant isolation server-side for all workspace-owned resources. | P0 |
| FR-IAM-004 | Teacher profile fields MUST be explicit, validated, and editable according to role. | P0 |
| FR-IAM-005 | School identity fields MUST distinguish user-entered information from verified information. | P1 |
| FR-IAM-006 | Personal and institutional workspace semantics MUST be documented before institutional multi-seat release. | P1 |

### 8.2 Curriculum and planning

| ID | Requirement | Priority |
|---|---|---|
| FR-PLAN-001 | The system MUST capture education level, grade, curriculum version, subject, academic year, and semester as applicable. | P0 |
| FR-PLAN-002 | Pilot planning MUST support the reviewed SD kelas 4 catalog. | P0 |
| FR-PLAN-003 | Curriculum entities MUST be modeled independently of the pilot grade. | P0 |
| FR-PLAN-004 | Topic suggestions MUST be based on identifiable catalog entries where catalog data exists. | P0 |
| FR-PLAN-005 | Teachers MUST be able to review and modify suggested topic sequences before generation. | P0 |
| FR-PLAN-006 | Curriculum catalog changes MUST be versioned and traceable. | P1 |

### 8.3 Document generation and lifecycle

| ID | Requirement | Priority |
|---|---|---|
| FR-DOC-001 | The system MUST expose only document types that have a defined schema, supported template, and verified generation path. | P0 |
| FR-DOC-002 | Generation MUST use a validated input contract and a versioned template. | P0 |
| FR-DOC-003 | Every generation request MUST create a durable, traceable job. | P0 |
| FR-DOC-004 | Job states and terminal outcomes MUST be explicit and consistently represented in API and UI. | P0 |
| FR-DOC-005 | The UI MUST show progress, success, failure, and retry availability accurately. | P0 |
| FR-DOC-006 | A retry MUST be safe against duplicate documents and duplicate billing. | P0 |
| FR-DOC-007 | Generated documents MUST be editable before being treated as teacher-approved output. | P0 |
| FR-DOC-008 | Document versions MUST preserve prior approved/saved content and be traceable. | P0 |
| FR-DOC-009 | Exported files MUST correspond to a specific document version. | P0 |
| FR-DOC-010 | The system SHOULD support section-level AI assistance without silently replacing unrelated sections. | P1 |
| FR-DOC-011 | The system SHOULD support batch generation with per-item status and safe partial retry. | P1 |

### 8.4 Quality, provenance, and AI behavior

| ID | Requirement | Priority |
|---|---|---|
| FR-AI-001 | AI output MUST be treated as a draft requiring teacher review. | P0 |
| FR-AI-002 | The system MUST validate structured AI output against the expected schema before persistence or rendering. | P0 |
| FR-AI-003 | Validation failures MUST be recorded and surfaced as actionable errors without exposing secrets or internal prompts. | P0 |
| FR-AI-004 | Quality feedback MUST explain detected issues and MUST NOT claim guaranteed pedagogical correctness. | P0 |
| FR-AI-005 | The system MUST retain sufficient provenance to investigate generation failures and quality regressions, subject to data minimization. | P1 |
| FR-AI-006 | Provider/model routing, fallback, retention, and cost controls MUST be specified in a separate AI operations policy. | P1 |
| FR-AI-007 | User content MUST NOT be added to a training/evaluation dataset unless the applicable consent, anonymization, retention, and governance requirements are satisfied. | P0 |

### 8.5 Billing and payments

| ID | Requirement | Priority |
|---|---|---|
| FR-BILL-001 | Paid usage MUST be governed by a versioned entitlement policy. | P0 before paid release |
| FR-BILL-002 | Every debit, credit, refund, and adjustment MUST be traceable and idempotent. | P0 before paid release |
| FR-BILL-003 | Payment webhook processing MUST be authenticated, idempotent, and reconciliable. | P0 before paid release |
| FR-BILL-004 | The UI MUST show the user's available entitlement/usage and relevant transaction history. | P0 before paid release |
| FR-BILL-005 | The system MUST not charge for failed or duplicated work contrary to the approved billing policy. | P0 before paid release |
| FR-BILL-006 | Pricing, included quota, PAYG, and institutional billing MUST remain unconfigured until formally approved. | P0 governance |

### 8.6 Institutional capabilities

| ID | Requirement | Priority |
|---|---|---|
| FR-SCH-001 | School identity MUST be separable from an individual teacher's profile. | P1 |
| FR-SCH-002 | Shared resources MUST have explicit owner, scope, and access policy. | P1 |
| FR-SCH-003 | Institutional membership and roles MUST be enforced server-side. | P1 |
| FR-SCH-004 | Cross-teacher reporting MUST respect role authorization and tenant boundaries. | P1 |
| FR-SCH-005 | Multi-seat packaging and centralized billing MUST NOT be released before commercial approval. | P1 |

## 9. Non-functional requirements

The following are product requirements; numeric SLOs and thresholds must be approved in the operational SLO specification.

### 9.1 Security and privacy
- **NFR-SEC-001:** All tenant-owned records MUST be authorized on the server; frontend filtering is not a security boundary.
- **NFR-SEC-002:** Authentication, authorization, tenant isolation, and payment verification MUST have negative/adversarial tests.
- **NFR-SEC-003:** Secrets MUST be stored in managed secret configuration and MUST NOT appear in logs, client bundles, or repository history.
- **NFR-SEC-004:** Personal data MUST be minimized, access-controlled, and retained only according to an approved retention policy.
- **NFR-SEC-005:** Student personal data is not required for the SD kelas 4 teacher-document pilot and MUST NOT be collected without an approved product need and privacy review.
- **NFR-SEC-006:** File downloads MUST use authorization-aware, time-bounded access where signed URLs are used.
- **NFR-SEC-007:** Security controls and verification evidence SHOULD be mapped to OWASP ASVS and applicable organizational security policy.

### 9.2 Reliability and integrity
- **NFR-REL-001:** Generation jobs MUST survive process restarts and worker redeployments without silent loss.
- **NFR-REL-002:** Job retries MUST be bounded, observable, and safe for side effects.
- **NFR-REL-003:** Document persistence, job state, and billing side effects MUST have explicit consistency and recovery rules.
- **NFR-REL-004:** Backups and restore procedures MUST be tested before production release.
- **NFR-REL-005:** The system MUST expose operational health for API, worker, database connectivity, queue/job processing, storage, and payment callbacks.

### 9.3 Performance and usability
- **NFR-PERF-001:** Common dashboard and document navigation interactions SHOULD remain responsive under the approved pilot load.
- **NFR-PERF-002:** Long-running AI work MUST be asynchronous and MUST NOT depend on a single browser request remaining open.
- **NFR-UX-001:** Primary teacher workflows MUST be understandable without knowledge of AI prompts or technical configuration.
- **NFR-UX-002:** Forms MUST use teacher-friendly Indonesian labels, contextual defaults, validation messages, and progressive disclosure.
- **NFR-UX-003:** The UI MUST distinguish actions that are available, unavailable, in progress, and failed.
- **NFR-UX-004:** Mobile-width usability MUST be included in pilot acceptance.
- **NFR-UX-005:** Error messages MUST explain the next safe action without exposing internal stack traces.

### 9.4 Maintainability and portability
- **NFR-MNT-001:** Domain concepts and contracts MUST not encode SD kelas 4 as a universal invariant.
- **NFR-MNT-002:** API schemas, data models, templates, and UI forms MUST be versioned and traceable.
- **NFR-MNT-003:** Deployment architecture documentation MUST match the approved Vercel + Railway target; historical Cloud Run references MUST be clearly marked as historical or rollback-only.
- **NFR-MNT-004:** PostgreSQL on Neon remains the system of record unless an approved architecture decision supersedes it.
- **NFR-MNT-005:** Storage provider migration to Cloudflare R2 MUST be treated as incomplete until implementation and restore/retention evidence are verified.

## 10. Domain and data requirements

The following is a logical domain vocabulary, not a database migration specification:

- **User:** authenticated person.
- **Workspace:** tenant and authorization boundary.
- **WorkspaceMembership:** relationship between user, workspace, and role.
- **TeacherProfile:** educator-specific profile.
- **SchoolIdentity:** institution information with verification state.
- **Curriculum:** identifiable curriculum source/version.
- **EducationLevel:** SD/SMP/SMA/SMK or future supported levels.
- **Grade:** grade/class within an education level.
- **Phase:** curriculum phase where applicable.
- **Subject:** learning area associated with a curriculum context.
- **AcademicPeriod:** academic year and semester.
- **Topic / LearningObjective:** curriculum-linked planning concepts.
- **TeachingPlan:** teacher-reviewed plan for a defined context.
- **Document:** logical teaching document.
- **DocumentVersion:** immutable or otherwise auditable snapshot of document content.
- **Template / TemplateVersion:** reusable structure and rendering rules.
- **GenerationJob:** durable asynchronous work request and outcome.
- **UsageEvent / LedgerEntry:** auditable usage or monetary event, subject to approved billing model.
- **Artifact:** exported file linked to a specific document version.

### 10.1 Data integrity rules

- Workspace ownership MUST be explicit on tenant-scoped entities.
- Foreign-key and authorization checks MUST prevent cross-workspace references.
- Document versions MUST identify their parent document and creation provenance.
- Template versions MUST remain identifiable after new templates are published.
- Historical documents MUST remain interpretable when curriculum catalogs or templates change.
- Billing records MUST be append-only or provide equivalent tamper-evident audit semantics.
- Generated artifact metadata MUST identify the source document version.

## 11. UX principles and product language

1. Teacher-first: organize the experience around teaching tasks, not internal service modules.
2. Clear progression: plan → generate → review → edit → export.
3. Progressive disclosure: show advanced controls only when needed.
4. Explainable AI: label suggestions, uncertainty, and validation findings.
5. No false certainty: avoid “guaranteed correct”, “officially compliant”, or similar unsupported claims.
6. Recoverability: drafts, versions, and failed jobs must be understandable and recoverable.
7. Consistency: the same curriculum context and document concepts must use the same labels across wizard, editor, dashboard, and exports.

## 12. Product analytics and success measures

Metrics must be privacy-conscious and must not collect document content unnecessarily.

| Metric | Definition | Purpose |
|---|---|---|
| Activation rate | New teachers completing a first successful document workflow / eligible new teachers | Validate onboarding |
| Time to first useful document | Time from onboarding start to teacher-confirmed useful draft | Measure time-to-value |
| Document completion rate | Generated drafts that are reviewed and saved/exported | Measure workflow utility |
| Revision rate | Documents requiring meaningful edits after generation | Identify quality gaps |
| Generation success rate | Successful jobs / terminal jobs, segmented by document type | Reliability |
| Retry rate | Retried jobs / eligible jobs | Detect instability |
| Cost per successful document | Attributable AI + infrastructure cost / successful documents | Unit economics |
| 30-day active teacher rate | Teachers active in a rolling 30-day period | Retention |
| Support issue rate | Relevant support issues / active teachers | Detect friction |

Targets and thresholds are **TBD** pending baseline instrumentation and pilot measurement. Metrics MUST be segmented by document type and pilot context where useful; raw volume alone is not a quality measure.

## 13. Acceptance criteria for the SD kelas 4 pilot

A pilot release candidate is acceptable only when all applicable criteria are demonstrated with reproducible evidence:

- **AC-01:** A teacher can complete onboarding and reach a workspace without ambiguous or conflicting setup paths.
- **AC-02:** The teacher can select a valid SD kelas 4 teaching context using reviewed catalog data.
- **AC-03:** The teacher can review and modify the topic plan before generation.
- **AC-04:** Only document types with verified end-to-end support are presented as available.
- **AC-05:** A generation request creates a durable job and the UI reflects the actual job state.
- **AC-06:** Successful generation produces schema-valid, renderable content tied to a versioned template.
- **AC-07:** Teacher can edit and save a document without losing the prior version.
- **AC-08:** Exported output matches the selected document version and can be retrieved by an authorized user.
- **AC-09:** Invalid, unauthorized, cross-workspace, duplicate, and retry scenarios are covered by tests.
- **AC-10:** Payment and usage behavior is disabled or governed by a formally approved, tested policy; no undocumented charge path is allowed.
- **AC-11:** Operational logs and metrics allow investigation of failed jobs without leaking secrets or unnecessary personal data.
- **AC-12:** Mobile-width usability and Indonesian copy are reviewed.
- **AC-13:** Backup/restore, incident response, and rollback evidence exists for the production architecture.
- **AC-14:** No unresolved critical/high security or data-integrity finding remains open at release approval.

Passing these criteria requires test reports, screenshots or recordings where relevant, API/job traces, and release sign-off. A documentation statement alone is not evidence of implementation.

## 14. Requirements traceability and governance

Each requirement MUST be traceable across:

1. Product requirement ID in this PDRB.
2. UX flow or design specification.
3. Architecture decision or domain/API contract.
4. Code location.
5. Automated test or manual verification procedure.
6. Execution evidence and result.
7. Release gate and approval record.

A requirement without an implementation mapping is **not implemented**. A requirement with code but no verification evidence is **unverified**. A test pass without a defined requirement is not sufficient product acceptance.

### 14.1 Change control

- Changes to pilot scope, pricing, entitlement, workspace model, curriculum model, or document types require a recorded product decision.
- Changes to security, privacy, data retention, payment, or tenant isolation require appropriate technical/security review.
- Superseded requirements MUST remain traceable; do not silently delete historical decisions.
- Implementation teams MUST raise conflicts rather than selecting whichever legacy document is easiest to follow.

## 15. Open decisions register

| ID | Decision required | Current status | Required output |
|---|---|---|---|
| OD-01 | Subscription + bundled AI quota + PAYG versus credit top-up only | **TBD** | Approved pricing and entitlement policy |
| OD-02 | School-wide subscription, teacher seats, centralized usage/billing for launch or later | **TBD** | Approved institutional packaging and role/seat model |
| OD-03 | Exact SD kelas 4 document types included in pilot | **TBD** | Pilot capability matrix with verified templates |
| OD-04 | Official curriculum source, version, and update governance | **TBD** | Curriculum source register and update procedure |
| OD-05 | Template ownership and scope: system/global versus workspace | **TBD** | Template governance and authorization policy |
| OD-06 | Personal workspace versus institution workspace relationship | **TBD** | Canonical workspace model and migration/reconciliation plan |
| OD-07 | AI provider routing, model policy, fallback, retention, and per-task cost controls | **TBD** | AI operations policy |
| OD-08 | Document quality rubric, thresholds, and evaluator limitations | **TBD** | Versioned evaluation specification |
| OD-09 | Storage migration status and target cutover/rollback evidence for R2 | **Unverified** | Storage migration record and operational evidence |
| OD-10 | Numeric availability, latency, job completion, and recovery objectives | **TBD** | Approved SLO and operational readiness specification |
| OD-11 | Launch geography, pilot cohort size, and support model | **TBD** | Pilot rollout plan |

No item in this register is approved by implication.

## 16. Risks and controls

| Risk | Impact | Required control |
|---|---|---|
| Grade-4 assumptions spread through domain/API/UI | Expansion becomes costly or breaks data | Universal domain contracts; search and test for hard-coded assumptions |
| AI produces plausible but inaccurate content | Teacher trust and educational quality harmed | Teacher review, provenance, schema validation, quality feedback, source governance |
| Conflicting legacy specifications | Inconsistent UX, billing, and behavior | Canonical document hierarchy and conflict register |
| Duplicate jobs or payment callbacks | Double generation or double charge | Idempotency keys, transactional boundaries, reconciliation tests |
| Tenant isolation defects | Cross-school/teacher data exposure | Server-side authorization and adversarial tests |
| Unverified production-readiness claims | Unsafe release | Evidence-based gates and independent verification |
| AI/infrastructure costs exceed revenue | Negative unit economics | Cost attribution, usage limits, and approved entitlement model |
| Storage migration assumptions are wrong | Lost or inaccessible artifacts | Inventory, migration verification, checksums, restore and rollback tests |

## 17. Release governance

This PDRB does not authorize production release. The pilot release decision must be based on a separate readiness review covering:

- Product acceptance against Section 13.
- Security and privacy verification.
- Tenant-isolation and data-integrity testing.
- AI quality and cost controls.
- Payment and ledger verification, if monetization is enabled.
- API and worker reliability.
- Vercel/Railway deployment, health checks, logs, metrics, backup/restore, and rollback.
- R2 migration evidence if R2 is in the release path.
- Support, incident, and operational ownership.
- Explicit Product Owner release approval.

## 18. Relationship to other controlled documents

This PDRB is the product-level source for requirements. It does not replace:
- Document control and ISO standards register.
- Architecture decisions (ADR), including Vercel + Railway hosting.
- Canonical domain model and API contracts.
- Job lifecycle and worker operations.
- Billing, ledger, and payment contracts.
- Security, privacy, threat model, and incident procedures.
- UX specifications, design system, and accessibility checks.
- Test strategy, test cases, verification records, and release evidence.

The documentation index MUST link to this PDRB after review and approval. Conflicting legacy documents MUST be marked superseded, amended, or explicitly retained as historical references.

## 19. Approval record

| Role | Name | Decision | Date |
|---|---|---|---|
| Product Owner | Pending | Review required for PDRB v1.0 | Pending |
| Engineering | Pending | Technical feasibility and traceability review | Pending |
| Security/Operations | Pending | NFR and release-governance review | Pending |

**Current status:** Draft baseline. The SD kelas 4 pilot with universal architecture is an accepted product decision. Other open decisions remain TBD. This document must not be labeled fully approved until the approval record is completed.
