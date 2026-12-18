# Billing Source-to-Requirement Traceability Matrix

| Field | Value |
|---|---|
| Document ID | MA-BILL-003 |
| Version | 1.0-draft |
| Status | Evidence baseline — source inspection only |
| Inspected baseline | `main` at inspection time; source blob SHAs recorded below |
| Related | MA-BILL-002 Remediation Specification; MA-ADR-BILL-001 Architecture Decision Records |
| Scope | Existing billing implementation, database constraints, requirements, tests, gaps, and release evidence |

## 1. Purpose and evidence rules

The deeper worker/payment lifecycle readiness conclusions are consolidated in [MA-BILL-004 — Billing Implementation Readiness Audit](./BILLING_IMPLEMENTATION_READINESS_AUDIT.md). The full billing writer and schema inventory is recorded in [MA-BILL-005](./BILLING_WRITER_INVENTORY_SCHEMA_RECONCILIATION.md).

This matrix connects each remediation requirement to the current source implementation and the evidence needed to close it. It is intended to prevent missed legacy write paths and distinguish documented intent from verified behavior.

**Evidence labels**
- **Observed**: directly present in the inspected source/schema.
- **Partial**: some mechanism exists, but the required invariant is not established.
- **Gap**: required behavior is absent or not evidenced in inspected source.
- **Unknown**: requires runtime, deployment, database, provider, or broader repository inspection.

Inspection is not a test execution. No test suite, production database, deployed runtime, provider dashboard, or live payment was exercised for this matrix.

## 2. Inspected source baseline

| Path | Blob SHA | Inspected purpose |
|---|---|---|
| `apps/api-ts/src/lib/wallet.ts` | `8d22b5e6b39b240bc857df3b3c9857d820bc0c5b` | Wallet balance, credit, debit |
| `apps/api-ts/src/routes/billing.ts` | `3391908011ee7725fbf67c63d4aa0a8a61e94c3c` | Top-up, subscription upgrade, webhook handlers |
| `apps/api-ts/src/routes/generate.ts` | `41decee6ae91d2802cfd85ffd80d8bef669a0e5d` | Generation request, debit, job creation |
| `apps/api-ts/src/lib/xendit.ts` | `b5b32d93752ae288f13d8ed964186c7da0cb9d55` | Xendit invoice creation and callback-token verification |
| `apps/core-go/worker/worker.go` | `f68afd24b0d6ef69d962b52f9b639d40664a1090` | AI execution, retries, worker pipeline |
| `migrations/001_initial_schema.sql` | `f22ed427b2cde6cc15f663b058bb3163ee546538` | Initial wallet, receipt, generation job tables |
| `migrations/003_wallet_ledger_hardening.sql` | `b295e304b4b0679969b652b8ad16ac3895afcfea` | Wallet uniqueness and checks |
| `migrations/006_payment_events.sql` | `83e7a26c6476b8ed2026b2ff29f87bca1df1efbc` | Payment event replay table |

These SHAs pin the inspected file contents, not a verified deployed release.

## 3. Requirement traceability

| Requirement ID | Required invariant / requirement | Current source evidence | Assessment | Target ADR / test |
|---|---|---|---|---|
| BILL-REQ-001 | Concurrent distinct debits cannot overspend one workspace | `wallet.ts::debit` performs SUM balance CTE then INSERT; no explicit serialization anchor or lock is present in that function | **Gap** — distinct concurrent debits may race under common isolation | ADR-BILL-001; concurrency tests |
| BILL-REQ-002 | Same idempotency identity cannot debit twice | `migrations/003_wallet_ledger_hardening.sql` unique index `(workspace_id, reference_id, type)`; wallet debit uses ON CONFLICT DO NOTHING | **Observed / partial** — duplicate identity is constrained; collision semantics and request-hash mismatch still need tests | ADR-BILL-001; BILL-T-001/002 |
| BILL-REQ-003 | Balance is derived from immutable ledger | `wallet.ts::getBalance`; migration 003 adds constraints and uniqueness | **Partial** — append-only is stated in comments/docs; DB-level UPDATE/DELETE prevention was not found in inspected migration | ADR-BILL-001; immutability tests |
| BILL-REQ-004 | Generation job and usage debit commit atomically | `generate.ts` calls `debit()`, then separately inserts `generation_jobs` | **Gap** — separate DB calls; debit can commit while job insert fails | ADR-BILL-002/004; BILL-T-003/004 |
| BILL-REQ-005 | Accepted job has durable dispatch intent | `generate.ts` comments “enqueue Cloud Task (placeholder)” and emits a log; no outbox insert is present in inspected handler | **Gap** — no durable dispatch intent evidenced in this path | ADR-BILL-002; outbox fault tests |
| BILL-REQ-006 | Duplicate generate request is stable and request-bound | `generate.ts::computeIdempotencyKey` hashes workspace, pack, semester, academic year; lookup checks `generation_id` | **Partial** — request hash does not include all body fields (e.g. teacher, school, template); behavior on same key/different payload requires explicit conflict contract | ADR-BILL-002; BILL-T-005 |
| BILL-REQ-007 | Concurrent active-job guard is race-safe | `generate.ts` queries active jobs before creating new job | **Gap** — read-before-write guard has no transaction/unique partial constraint shown in inspected path | ADR-BILL-001/002; BILL-T-006 |
| BILL-REQ-008 | Payment event is recoverable after process crash | `billing.ts` inserts `payment_events.status='processing'` before fulfillment; duplicate event returns 200 | **Gap** — no durable claim/retry/recovery loop was evidenced; an event can remain processing after crash | ADR-BILL-003; BILL-T-010/011 |
| BILL-REQ-009 | Payment event identity is provider-scoped | `migrations/006_payment_events.sql` defines globally unique `provider_event_id` | **Partial** — uniqueness is not scoped by provider; collisions across providers are possible if IDs overlap | ADR-BILL-003; BILL-T-012 |
| BILL-REQ-010 | Callback fulfillment is atomic | `billing.ts` separately updates receipt, calls wallet credit, then updates payment event | **Gap** — no single transaction boundary is evident across those operations | ADR-BILL-003; BILL-T-013 |
| BILL-REQ-011 | Payment amount and currency match local intent | Xendit handler reads `id`, `external_id`, `status`; receipt lookup returns `amount`; inspected handler does not compare paid amount/currency to expected IDR invoice | **Gap** — amount is stored as legacy credits in receipt, while invoice creation uses IDR; mapping is ambiguous | ADR-BILL-003; BILL-T-014 |
| BILL-REQ-012 | Payment provider identity and authoritative payment state are verified | `xendit.ts::verifyCallback` compares callback token; webhook trusts callback body fields for event/status/reference | **Partial** — callback authentication exists; provider-side invoice/payment verification is not evidenced | ADR-BILL-003; BILL-T-015 |
| BILL-REQ-013 | Top-up and subscription purchase are distinct business effects | Top-up and upgrade both create `receipts`; upgrade receipt amount is `plan.base_credits`; webhook fulfillment path credits wallet | **Gap** — purchase purpose/plan identity is not represented in the inspected receipt fulfillment branch | ADR-BILL-003/004; BILL-T-016 |
| BILL-REQ-014 | Subscription entitlement is activated only after verified payment | `subscription/upgrade` creates invoice and receipt; inspected Xendit fulfillment path credits wallet; no plan activation by matching purchase purpose evidenced in that branch | **Gap** — paid subscription activation path is not proven | ADR-BILL-003/004; BILL-T-017 |
| BILL-REQ-015 | Subscription features, included usage, and PAYG are separate grants | Legacy `wallet_ledger` credits/debits represent one fungible balance | **Gap** — no grant/entitlement/reservation model evidenced in inspected files | ADR-BILL-004; BILL-T-018/019 |
| BILL-REQ-016 | Usage is reserved before enqueue and settled/released exactly once | `generate.ts` debits before job insert; no reservation lifecycle in inspected path | **Gap** — immediate debit is not a reservation/settlement lifecycle | ADR-BILL-004; BILL-T-020/021 |
| BILL-REQ-017 | Terminal generation failure has deterministic compensation | Inspected generate route debits before job insert; worker returns success/failure results; no corresponding billing settlement/release was established from inspected worker file | **Unknown / gap to verify** — inspect worker handler/job store and all terminal paths before concluding refund behavior | ADR-BILL-004/006; BILL-T-022 |
| BILL-REQ-018 | Stale worker cannot finalize or settle job | Inspected worker pipeline did not establish a lease generation/fencing token in task payload or finalization contract | **Unknown / likely gap** — inspect worker acquisition and JobStore implementations | ADR-BILL-006; BILL-T-023 |
| BILL-REQ-019 | Every provider invocation has cost evidence | `worker.go` has an AI retry loop (`maxAttempts = 2`) and stores an aggregate `aiReceipt` map in execution flow | **Partial** — retry behavior observed; durable per-provider-attempt cost ledger not established | ADR-BILL-005; BILL-T-024/025 |
| BILL-REQ-020 | Unknown provider outcomes are reconciled, not assumed free | No provider attempt reconciliation record was established in inspected worker path | **Gap / unknown** — requires adapter and receipt persistence inspection | ADR-BILL-005; BILL-T-026 |
| BILL-REQ-021 | Monetary currency, legacy credits, and normalized usage units are distinct | Xendit invoice amount is IDR; receipt amount is populated with credits in top-up/upgrade paths | **Gap** — same integer field represents different dimensions | ADR-BILL-003/004; BILL-T-014/016 |
| BILL-REQ-022 | Every billing operation is tenant-scoped and auditable | Workspace guard on workspace routes; wallet SQL filters workspace; webhook resolves receipt by external reference | **Partial** — workspace scoping exists in common paths; callback mapping, cross-tenant negative tests, and full audit chain need verification | ADR-BILL-001/003; BILL-T-027 |
| BILL-REQ-023 | All legacy balance writers are identified | Inspected wallet service and billing/generate routes; full repository search of all wallet_ledger writers not yet completed | **Unknown** | ADR-BILL-001; writer inventory gate |
| BILL-REQ-024 | Legacy data can be reconciled before cutover | Existing wallet ledger and receipts; no migration/reconciliation evidence in inspected files | **Unknown / not started** | ADR-BILL-004; parity report |

## 4. Source-specific observations

### 4.1 Wallet ledger

- `getBalance` derives balance by summing credit and debit rows.
- `credit` and `debit` rely on unique `(workspace_id, reference_id, type)` conflict handling.
- `debit` performs a balance SUM in a CTE followed by insert. No explicit workspace row lock is acquired in this function.
- A failed insert triggers a follow-up query to distinguish duplicate from insufficient balance. This must be tested under concurrent same-key and distinct-key requests.
- Migration 003 adds amount/type checks and uniqueness. It does not, by itself, prove database-level append-only enforcement.

### 4.2 Generation acceptance

The inspected request path performs an idempotency lookup, active-job lookup, balance read, package resolution/creation, wallet debit, template resolution, and job insert as separate operations. The enqueue step is a placeholder log. This is direct evidence that the current request path does not yet implement the proposed atomic job + reservation + outbox boundary.

### 4.3 Payment callbacks

Two callback paths exist in the inspected billing route:
- A generic HMAC callback using `x-callback-signature`.
- Xendit callback using `x-callback-token`.

The generic callback's signature scheme must not be assumed to be Xendit's contract. The Xendit path persists an event as processing, and the duplicate path acknowledges a duplicate event. The handler's event persistence, receipt status change, ledger credit, and event completion are separate DB operations in the inspected source.

The exact remainder of the Xendit fulfillment handler, including all status branches, must be re-read at the pinned target commit before implementation. Do not infer provider field semantics from comments or a TypeScript `any` payload.

### 4.4 Schema mismatch / migration drift

The initial schema defines generation_jobs with `idempotency_key`; the current route writes `generation_id`, `template_id`, `metadata`, and `next_run_at`. This indicates schema evolution beyond the initial migration. Before implementation, construct a complete ordered migration inventory and compare the live schema to the expected migration head. Do not use the initial schema as the current schema.

### 4.5 Worker evidence boundary

The inspected worker file contains an AI generation retry loop and aggregate AI receipt handling. This does not prove the entire worker claim/lease/finalization path. The worker entrypoint, DB job store, queue consumer, AI adapter implementations, and receipt persistence functions must be traced before implementing ADR-BILL-005/006.

## 5. Test traceability and evidence required

Existing test files identified in repository tree:
- `apps/api-ts/tests/wallet.test.ts`
- `apps/api-ts/tests/billing.test.ts`
- `apps/api-ts/tests/billing-webhook.test.ts`
- `apps/api-ts/tests/xendit.test.ts`
- `apps/api-ts/tests/payment_rail.test.ts`
- `apps/api-ts/tests/generate.test.ts`

The presence of these files is not a pass result. Test execution and assertions must be reviewed. Required new/strengthened test groups:

| Test group | Required scenarios | Required evidence |
|---|---|---|
| Concurrency | 50+ parallel distinct debit/reserve requests, same idempotency key, same key with different payload | PostgreSQL integration output, no negative available units, exactly one logical operation |
| Atomic acceptance | crash/failure after reservation, job insert, outbox insert | Transaction rollback proof and committed-state assertions |
| Outbox | publish failure, publish then dispatcher crash, duplicate delivery, dead-letter recovery | At-least-once delivery with exactly-once business effect |
| Webhook inbox | duplicate callback, crash after inbox commit, expired lease, transient provider failure | Event replay/recovery report |
| Payment verification | amount mismatch, currency mismatch, wrong external ref, wrong invoice, late/expired payment, refund/void | Provider sandbox fixtures and rejection/quarantine evidence |
| Entitlement | subscription activation, renewal, grace, cancellation, expiry, PAYG grant, policy version | Deterministic lifecycle tests |
| Usage lifecycle | reservation, partial completion, release, retry, terminal failure, idempotent settlement | Immutable event history and derived balance assertions |
| Worker fencing | stale worker completion, stale artifact finalize, stale settlement | Rejected stale-token writes |
| AI cost | retries, fallback, partial output, timeout unknown, provider pricing version changes | Attempt ledger and reconciliation report |
| Tenant isolation | cross-workspace receipt lookup, job reference, grant, settlement, webhook reference | Negative security tests |

## 6. Blocking pre-implementation work

1. Pin the exact target branch/commit and re-fetch all source files against that ref.
2. Enumerate every writer and reader of `wallet_ledger`, `receipts`, `payment_events`, `generation_jobs`, and every job status transition.
3. Read migrations 001–024 in order and identify the actual expected schema; compare with live staging schema when authorized.
4. Inspect the full Xendit handler and validate the current Xendit API version/contract before changing webhook behavior.
5. Inspect worker entrypoint, job acquisition, lease renewal, JobStore SQL, terminal failure handling, and AI adapter/provider attempt behavior.
6. Review existing tests and run the baseline suite in CI/local environment; record exact commit, command, environment, and result.
7. Close product policies that determine entitlement allocation, expiry, cancellation, refunds, and renewal.
8. Obtain engineering/security review of MA-ADR-BILL-001 before implementation.

## 7. Release gate mapping

| Gate | Required evidence from this matrix |
|---|---|
| G-BILL-01 | All billing writers and schema objects inventoried; tenant isolation tests |
| G-BILL-02 | Concurrency-safe reservation and exact idempotency tests |
| G-BILL-03 | Atomic job + reservation + outbox and fault-injection report |
| G-BILL-04 | Worker fencing, retry, terminal compensation tests |
| G-BILL-05 | Provider callback verification, inbox recovery, amount/currency match tests |
| G-BILL-06 | Subscription/PAYG lifecycle and policy approvals |
| G-BILL-07 | Per-provider-attempt cost evidence and reconciliation |
| G-BILL-08 | Shadow accounting parity, operations runbook, staging sign-off, release approval |

## 8. Explicit status

This document is a source-inspection traceability baseline, not a test report, production audit certificate, or implementation authorization.

No code, migration, CI configuration, provider configuration, live payment, production data, or deployment was changed or exercised in creating this document.
