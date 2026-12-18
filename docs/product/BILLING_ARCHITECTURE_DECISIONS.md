# Billing Architecture Decision Records — ModulAjar

| Field | Value |
|---|---|
| Document ID | MA-ADR-BILL-001 |
| Version | 1.0-draft |
| Status | Proposed for Engineering, Security/Ops, and Product review |
| Date | 2026-12-18 |
| Related specification | [MA-BILL-002 Billing Remediation Specification](./BILLING_REMEDIATION_SPECIFICATION.md) |
| Source traceability | [MA-BILL-003 Billing Source-to-Requirement Traceability Matrix](./BILLING_SOURCE_REQUIREMENT_TRACEABILITY.md) |
| Readiness audit | [MA-BILL-004 Billing Implementation Readiness Audit](./BILLING_IMPLEMENTATION_READINESS_AUDIT.md) |
| Writer inventory | [MA-BILL-005 Billing Writer Inventory and Schema Reconciliation](./BILLING_WRITER_INVENTORY_SCHEMA_RECONCILIATION.md) |
| Scope | Billing transaction safety, asynchronous delivery, payment callbacks, usage settlement, provider cost evidence |

## 1. Decision summary

This document records proposed technical decisions for implementing the approved Hybrid Subscription + PAYG model safely. These decisions are a review baseline, not implementation evidence or production authorization.

| ADR | Decision | Proposed status |
|---|---|---|
| ADR-BILL-001 | Serialize workspace billing mutations through a durable workspace billing-account row and PostgreSQL row lock | Proposed |
| ADR-BILL-002 | Use transactional outbox for job dispatch and other database-to-queue effects | Proposed |
| ADR-BILL-003 | Use durable webhook inbox with recoverable processing and provider-side verification | Proposed |
| ADR-BILL-004 | Use immutable usage reservations and settlements, with explicit grant allocation | Proposed |
| ADR-BILL-005 | Record every AI provider attempt and versioned cost evidence independently of customer usage settlement | Proposed |
| ADR-BILL-006 | Fence worker ownership with lease generation and attempt identity | Proposed |

No ADR is accepted until the required reviewers approve it and the implementation plan is reconciled with the actual database schema and production data.

---

## 2. Source baseline dependency

The current code/schema evidence and open implementation gaps are tracked in [MA-BILL-003](./BILLING_SOURCE_REQUIREMENT_TRACEABILITY.md). The ADRs must be reconciled against its source inventory and revalidated at the pinned implementation commit before coding.

## 3. ADR-BILL-001 — Workspace billing serialization

### Context

A workspace may submit multiple billable operations concurrently. A balance check followed by a ledger insert is unsafe unless competing transactions are serialized or use an isolation strategy proven to prevent overspending. A unique idempotency key only prevents duplicate operations with the same key; it does not prevent two distinct operations from consuming the same available units.

### Decision

Introduce a durable logical **workspace billing account** as the serialization point for all usage-grant and legacy wallet mutations.

Within a PostgreSQL transaction:

1. Ensure the workspace billing-account row exists using an idempotent insert.
2. Lock the row using `SELECT ... FOR UPDATE`.
3. Resolve active grants and outstanding reservations for that workspace.
4. Compute spendable usage according to the approved versioned allocation policy.
5. Insert the reservation and grant-allocation records.
6. Commit all records together.

All writers that mutate spendable usage MUST acquire the same workspace lock first. Lock acquisition order MUST be consistent to reduce deadlocks. Cross-workspace operations MUST NOT acquire locks in an order that can form cycles.

The account row is a mutex/serialization anchor, not a mutable source of financial truth. Balances remain derived from immutable grants, reservations, settlements, releases, and compensating events. A cached projection MAY be added later only if it is rebuildable and reconciled against the immutable records.

### Why this choice

- A database row lock is explicit, inspectable, and transaction-scoped.
- It avoids relying on an application-only mutex that cannot coordinate API replicas and workers.
- It avoids advisory-lock key derivation and hash-collision semantics.
- It supports deterministic grant allocation within one workspace transaction.

### Consequences

- Every billing mutation path must use a shared repository/service boundary.
- A workspace's billing mutations serialize, which may limit per-workspace throughput; measure before optimizing.
- Missing billing-account rows require safe lazy creation and a backfill plan.
- Lock timeouts and deadlocks require bounded retries with the same idempotency identity.

### Required verification

- Parallel distinct reservations cannot overspend.
- Parallel same-key requests create one logical reservation.
- Failed transactions leave no partial reservation.
- All legacy wallet writers are identified and either use the same lock or are isolated during migration.
- Load test documents lock wait and throughput at expected workspace concurrency.

**Rejected alternatives**

- Application memory mutex: not shared across API/worker replicas.
- CTE-only balance check: not accepted without a proven isolation/locking strategy.
- Advisory lock: possible, but adds key derivation and operational debugging complexity without a demonstrated need.

---

## 4. ADR-BILL-002 — Transactional outbox for job dispatch

### Context

The API must persist a generation job and reserve usage before asynchronous execution. Writing to PostgreSQL and publishing to an external queue cannot be made atomic with a normal database transaction. A crash between the two operations can strand a job or dispatch work without a durable reservation.

### Decision

Use the **transactional outbox pattern**.

The API transaction MUST atomically persist:
- Idempotency record and canonical request hash.
- Usage reservation and grant allocations.
- Generation job in an accepted/queued state.
- Outbox event containing a stable event ID, aggregate/job ID, event type, schema version, and minimal routing metadata.

A dispatcher reads unpublished outbox rows, publishes them to the configured queue, and records delivery attempts. Delivery is at-least-once. Consumers MUST be idempotent by stable event/job identity.

The outbox row is not deleted after publication. Delivery state and attempt history MUST be retained according to the audit retention policy. If an implementation uses a mutable delivery marker, the immutable event payload and append-only attempt history remain the audit evidence.

### Failure behavior

- DB transaction fails: no job, reservation, or outbox event is committed.
- Queue publish fails: outbox remains pending and is retried with bounded backoff.
- Publish succeeds but dispatcher crashes before marking delivered: event may be published again; consumer idempotency prevents duplicate business effect.
- Job is already terminal: duplicate dispatch is acknowledged without a second execution or charge.

### Consequences

- Queue delivery is asynchronous and may be delayed.
- A dispatcher, retry policy, dead-letter handling, and operational dashboard are required.
- Queue delivery does not imply job execution; job state remains authoritative in PostgreSQL.

### Required verification

Fault injection after every DB write and after queue publish proves the job/reservation/outbox invariants. Duplicate queue delivery creates one logical job execution effect.

---

## 5. ADR-BILL-003 — Durable webhook inbox and payment verification

### Context

Payment providers retry callbacks. A callback may be received, persisted, and then fail before fulfillment. A design that treats any existing event row as a successfully processed replay can permanently lose fulfillment.

### Decision

Use a durable **webhook inbox** with separate receipt and fulfillment phases.

**Ingress transaction**
1. Authenticate the callback using the provider-supported mechanism.
2. Validate payload shape and enforce size limits.
3. Persist provider, event identity (or a stable deduplication identity where the provider does not supply one), payload hash, minimal metadata, received timestamp, and state `received`.
4. Commit.
5. Return success to the provider only after durable persistence.

**Fulfillment worker**
1. Claim a `received` or retryable event with a lease.
2. Resolve the local pending payment intent by the persisted external reference/provider invoice mapping, not by trusting callback workspace fields.
3. Fetch or otherwise verify authoritative provider payment/invoice state using the exact supported Xendit API contract.
4. Validate provider identity, external reference, final paid status, amount, currency, and purchase purpose.
5. In one database transaction, record verification evidence, transition the receipt, create the appropriate subscription entitlement or PAYG grant, append any required monetary ledger entry, create reconciliation evidence, and mark the event processed.
6. On transient failure, retain a retryable state with attempt count and next retry time. On mismatch or suspicious data, quarantine for manual review.

The event state machine is:

`received → processing → processed`

with recoverable transitions:

`processing → retryable_failed → processing`

and terminal/manual states:

`processing → terminal_failed | quarantined`

Expired processing leases MUST be reclaimable. Duplicate events MUST map to one business effect even when multiple event IDs refer to the same invoice/payment.

### Xendit contract gate

The exact callback fields, invoice/payment lookup endpoint, paid amount semantics, currency representation, callback authentication, and refund/void states MUST be verified against the currently adopted Xendit API version and sandbox behavior before implementation. This ADR deliberately does not invent field names or endpoint semantics.

### Consequences

- Provider callback handling becomes resilient to process crashes.
- Payment fulfillment may be eventually consistent after callback acknowledgement.
- Operations must monitor event age, retries, quarantines, and receipt-to-provider discrepancies.
- A safe replay operation and audit log are mandatory.

### Required verification

Test duplicate callbacks, callback crash after persistence, crash during fulfillment transaction, wrong amount/currency, wrong external reference, expired invoice, late payment, refund/void, and multiple events for one invoice.

---

## 6. ADR-BILL-004 — Usage reservation, allocation, and settlement

### Context

Subscription feature access, included usage allowance, and PAYG usage are separate customer entitlements. A single legacy wallet-credit balance cannot safely express all three. AI execution cost may differ from estimated customer usage and may involve multiple provider attempts.

### Decision

Adopt immutable usage accounting with distinct logical records:

- **UsageGrant**: source, type, workspace, granted units, effective interval, expiry policy, policy version.
- **UsageReservation**: logical job, idempotency key, reserved units, quote/policy version, lifecycle state.
- **ReservationAllocation**: allocation of a reservation to one or more grants.
- **UsageEvent**: actual customer-billable usage, task, units, and policy version.
- **UsageSettlement**: immutable settlement linking reservation, usage event, and allocations.
- **UsageRelease**: immutable release of unused reserved units.
- **UsageAdjustment**: compensating event with reason and link to original record.

Do not mutate an immutable grant amount or erase reservation history. Available units are derived from grant amount less settled allocations and currently active reservations, with the workspace billing lock protecting concurrent calculations.

A reservation MUST be created before enqueue. It MUST be settled or released exactly once under an explicit terminal outcome. Partial completion MUST settle measured/approved usage and release unused reserved units.

### Allocation policy

The order for consuming subscription-included versus PAYG usage is a Product Owner decision and remains unresolved. The engine MUST accept a versioned allocation policy and MUST NOT hard-code “included first” until approved. The initial implementation may reject billable execution if no allocation policy has been approved.

### Quote and policy version

Every quote and reservation MUST bind to a versioned task-cost profile and usage policy. A quote MUST expire. Once a reservation is accepted, its applicable policy version MUST be retained for audit; a later pricing change MUST NOT silently rewrite an in-flight reservation.

### Consequences

- More records are required than the legacy binary wallet ledger.
- Usage balances are derived projections, not one mutable authoritative counter.
- Refund, expiry, cancellation, and chargeback semantics must be approved before exposing those behaviors.
- Legacy credit history remains intact and must not be silently converted to normalized usage units.

### Required verification

Prove no overspend under concurrency, exact-once settlement/release, partial usage handling, policy version reproducibility, and legacy balance parity during shadow mode.

---

## 7. ADR-BILL-005 — AI provider attempt and cost evidence

### Context

One logical generation may invoke multiple providers because of fallback, timeout, or retry. The final successful response alone is not sufficient to measure actual provider spend.

### Decision

Persist an immutable **ProviderAttempt** record for every provider invocation, including failed, timed-out, partial, fallback, and retried attempts where an invocation may have incurred cost.

Each attempt records:
- Logical job and attempt identity.
- Provider and exact model identifier.
- Start/end time and outcome classification.
- Provider request/response IDs where available.
- Input/output/cached/reasoning token dimensions where returned.
- Pricing catalog version and currency.
- Calculated cost plus calculation version/time.
- Prompt/output hashes and minimal diagnostic metadata.
- Reconciliation status, including `unknown_pending_reconciliation` when provider acceptance or cost is uncertain.

Provider cost MUST be kept separate from customer-billable normalized usage units. Customer settlement MUST follow the approved task usage policy, not an accidental pass-through of raw provider tokens or cost.

Provider pricing catalogs MUST be effective-dated and versioned so historical cost calculations can be reproduced. Raw prompts, personal data, and provider secrets MUST NOT be copied into billing audit records by default.

### Unknown outcomes

A timeout after a request may have reached the provider MUST NOT be treated as zero cost. Retain an unknown outcome and reconcile against provider usage/reporting where available. If the provider cannot establish cost, keep the uncertainty visible in margin reporting.

### Consequences

- Provider adapters need a common attempt lifecycle contract.
- Some providers may not expose complete usage for failed/partial calls; those records must remain explicitly incomplete.
- Cost dashboards must distinguish measured, estimated, and unknown costs.

### Required verification

Fallback and retry tests prove that every provider attempt is represented once; pricing changes do not alter historical cost; unknown outcomes remain visible and trigger reconciliation.

---

## 8. ADR-BILL-006 — Worker lease and fencing

### Context

A worker may exceed its lease, pause, lose connectivity, or continue after another worker has reclaimed the job. Without fencing, a stale worker may persist artifacts or settle usage after a newer attempt owns the job.

### Decision

Every job claim MUST increment a monotonically increasing lease generation or attempt fencing token stored with the job claim. The worker MUST include this token on every state transition, artifact-finalization operation, and billing settlement.

The database MUST reject writes from a stale token. Lease expiry MUST allow a new worker to claim the job under a new token. A worker that loses ownership MUST stop side effects where possible and MUST NOT settle or release usage.

External AI calls cannot always be canceled after lease loss. Their provider-attempt records remain associated with the logical job and actual worker attempt; duplicate customer settlement is prevented by reservation/settlement idempotency.

### Consequences

- Worker DB interfaces and state transition guards need token-aware methods.
- Artifact persistence must avoid stale overwrite; use immutable attempt-scoped artifact keys or conditional finalization.
- Lease duration, heartbeat, and maximum execution policy require operational tuning.

### Required verification

A stale worker attempting to complete, fail, retry, write artifacts, or settle after a newer claim MUST be rejected. A duplicate execution MUST NOT create duplicate customer usage settlement.

---

## 9. Cross-cutting invariants

The implementation MUST continuously preserve these invariants:

1. No usage is reserved without a workspace authorization check.
2. No job is accepted without a committed reservation and outbox event.
3. No job executes without a valid current lease/fencing token.
4. No grant or entitlement is created from an unauthenticated, unverified, mismatched, or unfulfilled payment.
5. A provider callback can be delivered repeatedly without duplicating business effects.
6. A crash at any boundary leaves a durable state that can be retried or reconciled.
7. No stale worker can settle or release a reservation.
8. Every provider invocation that may incur cost has an attempt record or an explicit observability gap.
9. Monetary amounts, legacy credits, and normalized usage units remain separate typed quantities.
10. No legacy ledger row is updated, deleted, or silently reinterpreted.
11. Historical costs and usage settlements remain reproducible from versioned policies.
12. All operations are tenant/workspace scoped and auditable.

## 10. Implementation dependency order

| Sequence | Work package | Depends on | Exit evidence |
|---|---|---|---|
| 0 | Revalidate schema, all billing writers, queue contract, deployed version, and production data dependencies | None | Source/schema map and pinned commit |
| 1 | Workspace billing lock and concurrency-safe reservation repository | 0 | PostgreSQL concurrency tests |
| 2 | Atomic job + reservation + outbox | 1 | Fault-injection and duplicate-delivery tests |
| 3 | Worker lease fencing and terminal compensation | 2 | Stale-worker and terminal-failure tests |
| 4 | Webhook inbox, provider verification, recoverable fulfillment | 0 | Xendit sandbox and crash-recovery evidence |
| 5 | Subscription/PAYG grant and entitlement projection | 1, 4, product policies | Grant and lifecycle tests |
| 6 | Provider-attempt and cost evidence | 0 | Fallback/retry cost reconciliation |
| 7 | Shadow accounting and legacy reconciliation | 1–6 | Signed-off parity report |
| 8 | Staging and controlled release | All gates | Operations and release approval |

The dependency graph is not permission to begin production rollout. Product and compliance decisions may block individual work packages.

## 11. Required review and open decisions

| Reviewer / owner | Required review |
|---|---|
| Product Owner | Grant allocation order, quote behavior, expiry, refund, cancellation, grace and renewal policy |
| Engineering | Schema compatibility, lock strategy, queue semantics, worker leases, Xendit API contract |
| Security | Tenant isolation, callback trust boundary, secrets, abuse controls, data minimization |
| Operations | Retry/replay controls, alerts, runbooks, backup/restore, incident recovery |
| Finance / Legal | Currency precision, accounting treatment, tax invoice, refund/chargeback policy |

### Approval record

| ADR | Product | Engineering | Security/Ops | Finance/Legal |
|---|---|---|---|---|
| ADR-BILL-001 | N/A | Pending | Review | N/A |
| ADR-BILL-002 | N/A | Pending | Review | N/A |
| ADR-BILL-003 | N/A | Pending | Pending | Review |
| ADR-BILL-004 | Pending | Pending | Review | Pending |
| ADR-BILL-005 | Review | Pending | Review | Review |
| ADR-BILL-006 | N/A | Pending | Pending | N/A |

## 12. Explicit non-authorization

This document does not authorize:
- Application code changes.
- Database migrations or production data backfills.
- Queue/provider configuration changes.
- Xendit live-mode activation.
- Customer balance conversion.
- Subscription/PAYG pricing or quota publication.
- Production deployment or release.

Implementation requires approved ADRs, an updated implementation plan, a verified schema/source baseline, and the release gates in MA-BILL-002.
