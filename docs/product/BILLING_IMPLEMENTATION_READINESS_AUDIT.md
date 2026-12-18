# Billing Implementation Readiness Audit

| Field | Value |
|---|---|
| Document ID | MA-BILL-004 |
| Version | 1.0-draft |
| Status | **NOT READY FOR BILLING IMPLEMENTATION** |
| Audit type | Read-only source, migration, and test inspection |
| Baseline | `main`; source blob SHAs are recorded in MA-BILL-003 and this document |
| Related | MA-BILL-002, MA-ADR-BILL-001, MA-BILL-003 |
| Date | 2026-12-18 |

## 1. Executive result

**Decision: implementation is not authorized by this audit.** The inspected implementation contains material gaps in wallet concurrency, generation acceptance atomicity, payment event recovery, payment amount semantics, and worker lease recovery.

The repository contains migration files 001 through 024. The audit inspected the billing- and worker-relevant migrations and traced the main TypeScript wallet/generation/payment paths plus Go worker acquisition/finalization. This is not a complete line-by-line audit of every unrelated migration or every application billing writer.

No tests were executed. All test conclusions below are based on reading test source only. No live database, deployed service, Xendit sandbox, or production configuration was accessed.

## 2. Scope and source baseline

### 2.1 Relevant source files

| File | SHA | Audit focus |
|---|---|---|
| `apps/api-ts/src/lib/wallet.ts` | `8d22b5e6b39b240bc857df3b3c9857d820bc0c5b` | Balance/debit/credit |
| `apps/api-ts/src/routes/generate.ts` | `41decee6ae91d2802cfd85ffd80d8bef669a0e5d` | Request idempotency, debit, job insert |
| `apps/api-ts/src/routes/billing.ts` | `3391908011ee7725fbf67c63d4aa0a8a61e94c3c` | Invoice creation and webhook fulfillment |
| `apps/api-ts/src/lib/xendit.ts` | `b5b32d93752ae288f13d8ed964186c7da0cb9d55` | Invoice client and callback token |
| `apps/core-go/db/db.go` | `60f8115a296f4350853c9318fc3dd997ef8b2337` | Acquire, retry, complete, stuck-job count |
| `apps/core-go/worker/handler.go` | `ef116dec9c0ceb467b1b349114de27063449a401` | Worker execution outcome handling |
| `apps/core-go/worker/deps.go` | `39b9ef4f606f715c73acc300af9b699635e91df9` | JobStore contract |
| `apps/core-go/worker/real_deps.go` | `9ba4a669a4668be0d863ed72d4454a9f3c1fe8a7` | Real JobStore binding and AI provider setup |

### 2.2 Migration inventory

The repository tree contains exactly these ordered migration files at the inspected baseline:

`001_initial_schema.sql` through `024_platform_advanced_infrastructure.sql`, with the following billing/worker-relevant files examined in detail:

- `001_initial_schema.sql`: initial `wallet_ledger`, `receipts`, `generation_jobs`.
- `003_wallet_ledger_hardening.sql`: amount/type checks and unique index `(workspace_id, reference_id, type)`.
- `004_queue_hardening.sql`: `idempotency_key` renamed to `generation_id`; retry/lock/metadata columns; workspace-scoped generation uniqueness.
- `006_payment_events.sql`: globally unique `provider_event_id`; status is free text, no recovery/lease columns.
- `019_smart_templates.sql`: `template_id` relation on generation jobs.
- `020_payment_rail_vouchers.sql`: voucher table and receipt payment method/ledger ID.
- `023_platform_audit_logs.sql`: general platform audit log.
- `024_platform_advanced_infrastructure.sql`: platform key table and configuration.

Migrations 002, 005, 007–018, and 021–022 were inventoried by filename but not all reviewed line by line in this focused billing audit. The live database migration head and schema were not inspected.

### 2.3 Schema reconciliation warning

Migration 001 defines `generation_jobs.idempotency_key`; migration 004 renames it to `generation_id`. Migration 019 adds `template_id`. This is consistent with the inspected current route, but only if the database has applied the complete ordered migration chain. Confirm the actual staging schema and migration ledger before any implementation.

## 3. Confirmed findings

### F-BILL-001 — Wallet debit race is not prevented by the current function

**Severity: Critical / P0**

`wallet.ts::debit` uses a CTE to SUM the current ledger balance and insert a debit if sufficient. The function does not acquire a workspace-level lock. The unique index prevents duplicate references, not two different concurrent references from spending the same balance.

The current unit test uses an in-memory sequential mock. It does not model PostgreSQL transaction isolation or parallel distinct debits. The Go concurrency test exercises job acquisition, not wallet debit.

**Required closure:** implement a single database serialization strategy for every wallet/grant writer and prove it with real PostgreSQL concurrent distinct-key tests.

### F-BILL-002 — Debit and job acceptance are separate commits

**Severity: Critical / P0**

`generate.ts` performs wallet debit before inserting `generation_jobs`. These operations are separate calls and no enclosing transaction is shown. If the debit commits and the job insert fails, the customer is charged without an accepted job. The dispatch step is a placeholder log, not durable queue intent.

**Required closure:** one transaction for idempotency, reservation, job, and outbox; at-least-once dispatcher and idempotent consumer.

### F-BILL-003 — Webhook inbox can strand a payment event

**Severity: Critical / P0**

The Xendit handler inserts a `payment_events` row with status `processing` before beginning the fulfillment transaction. If the process crashes after that insert but before fulfillment, a retry with the same provider event ID hits the unique constraint and returns `idempotent_replay`. No recovery worker or reclaimable processing lease was evidenced.

The receipt/ledger/subscription/event fulfillment operations are grouped in a DB transaction once processing starts; this is positive evidence. However, inbox receipt and fulfillment are not one recoverable lifecycle.

**Required closure:** durable inbox state machine, lease/retry recovery, provider-scoped event identity, and crash injection at the pre-transaction boundary.

### F-BILL-004 — Paid amount and currency are not matched to the invoice intent

**Severity: Critical / P0**

The Xendit callback path reads `id`, `external_id`, and `status`, then resolves the local receipt by external reference. The inspected code does not compare provider-paid amount or currency with the expected invoice amount/currency. The Xendit invoice is created with IDR amount, while `receipts.amount` is populated with legacy credits (including subscription upgrade credits). This mixes two different units.

The current Xendit webhook success fixture contains no amount or currency. It therefore does not verify amount-mismatch rejection.

**Required closure:** persist immutable payment intent amount in minor IDR units, currency, purchase type, target plan/grant, provider invoice ID; verify authoritative provider state and exact amount/currency/reference before fulfillment.

### F-BILL-005 — Paid subscription is resolved indirectly by credits

**Severity: High / P1**

The upgrade route stores `plan.base_credits` in `receipts.amount`. Fulfillment later selects a plan using `base_credits = receipt.amount` and `slug != 'personal'`. This does not bind the payment intent to an immutable plan identifier/version. Ambiguous credit values can select an unintended plan, and pricing changes can make historical fulfillment non-reproducible.

**Required closure:** payment intent stores exact purchase purpose and immutable plan ID/version; fulfillment activates only that referenced plan after payment verification.

### F-BILL-006 — Running jobs are counted as stuck but no automatic recovery was found

**Severity: Critical / P0**

`AcquireJob` uses `FOR UPDATE SKIP LOCKED` to prevent two workers acquiring the same queued row concurrently. This is a valid acquisition primitive. It sets `status='running'`, `locked_at`, increments `attempt_count`, and changes `next_run_at`.

The DB package exposes `CountStuckJobs`, which only counts old running locks. In the inspected DB package and worker handler, no lease heartbeat, lease expiry reclaim, or stale-running-to-queued recovery was found. A process crash after acquisition can leave the job running and unavailable to future acquisition.

**Required closure:** lease expiry and recovery policy with fencing token, heartbeat/renewal, and real PostgreSQL crash/reclaim tests.

### F-BILL-007 — Worker can overwrite package status after a retry is scheduled

**Severity: High / P1**

In `worker/handler.go`, failure calls `MarkJobFailed` and then unconditionally sets package status to `failed`. But `MarkJobFailed` may have moved the job back to `queued` for retry when attempt count is below max. This creates a package status that can say failed while the generation job is queued for retry.

The handler also ignores errors from `MarkJobFailed`, `MarkJobDone`, and package status updates. It logs terminal failure using an attempt-count comparison rather than reading the persisted resulting state.

**Required closure:** use persisted transition result; update package status consistently with queued/retrying versus terminal failed; propagate or surface persistence failures; add handler tests.

### F-BILL-008 — Job state transition validation is not atomic with update

**Severity: High / P1**

`MarkJobDone` and `MarkJobFailed` read current status, validate in application code, then execute an update without a status predicate or fencing token. Two competing or stale workers may both pass the read before either update. The final write is not protected by compare-and-set semantics.

**Required closure:** conditional transition update with expected current state and lease generation/fencing token in the same SQL statement/transaction.

### F-BILL-009 — Receipt creation follows external invoice creation

**Severity: High / P1**

The top-up and upgrade routes create the Xendit invoice first and then insert the local receipt. If the provider call succeeds but the local insert fails, an external invoice exists without a local intent record. There is no compensating/repair process evidenced.

**Required closure:** create a durable local payment intent first with unique external reference and immutable expected amount/currency/purpose; call provider using that reference; persist provider invoice ID; reconcile ambiguous provider timeouts and orphan invoices.

### F-BILL-010 — Global provider event uniqueness is not provider-scoped

**Severity: Medium / P2**

Migration 006 uses globally unique `provider_event_id`. The architecture supports multiple payment providers; event IDs should be unique under a provider namespace (e.g. provider + event ID) unless the provider contract guarantees global uniqueness across all providers.

**Required closure:** composite unique identity and migration plan that preserves existing event deduplication.

### F-BILL-011 — Worker retry and acquisition backoff are not aligned

**Severity: Medium / P2**

`AcquireJob` sets `next_run_at` based on an exponential expression at claim time, while `MarkJobFailed` sets its own 5 × 2^(attempt-1) retry delay. The acquisition-time future timestamp does not represent a lease expiry and may be confusing operationally. Define separate fields/semantics for `lease_expires_at` and `next_attempt_at` (or use a documented consistent contract).

**Required closure:** one versioned retry/lease policy with deterministic timing tests.

### F-BILL-012 — Platform key table stores raw key material in a text column

**Severity: High / P1 security review**

Migration 024 defines `platform_keys.key_value TEXT NOT NULL` and service/key metadata. This is a potential secret-storage risk if API keys or Xendit secrets are stored there. The migration alone does not prove actual usage or exposure, so this is a conditional risk, not a confirmed leaked secret.

**Required closure:** determine whether the table is used; prohibit raw secret storage unless protected by a reviewed KMS/envelope-encryption design, strict access controls, audit, and rotation. Prefer deployment secret manager for runtime secrets.

## 4. Existing test evidence reviewed (not executed)

| Test file | What source inspection shows | What it does not prove |
|---|---|---|
| `apps/api-ts/tests/wallet.test.ts` | Sequential credit/debit/idempotency/insufficient balance mock | PostgreSQL concurrency, transaction isolation, rollback |
| `apps/api-ts/tests/generate.test.ts` | Route behavior and mocked ledger/job operations | Atomic debit + job + outbox; DB race behavior |
| `apps/api-ts/tests/billing-webhook.test.ts` | Generic callback and Xendit success/replay/unknown receipt/invalid token/non-paid/error/rollback cases | Xendit amount/currency mismatch, provider-side verification, crash after inbox insert, recovery worker, multi-provider identity |
| `apps/api-ts/tests/xendit.test.ts` | Invoice creation client and callback-token verification | Actual sandbox contract, webhook fulfillment correctness |
| `apps/core-go/db/db_concurrency_test.go` | PostgreSQL Testcontainers test for concurrent job acquisition and retry behavior | Wallet debit concurrency, lease reclaim, stale-worker fencing |
| `apps/core-go/db/db_test.go` | Job state, retry, and stuck-job count tests | Automatic stuck-job recovery |
| `apps/core-go/worker/worker_handler_test.go` | Handler success/no-job/invalid-metadata behavior | Persistence errors, retry package-state consistency, stale worker completion |

Tests use Testcontainers PostgreSQL 15 for some Go integration coverage. The production schema/version and CI execution environment have not been verified. No test command was run as part of this audit.

## 5. P0/P1 remediation order

| Priority | Work package | Dependencies | Exit evidence |
|---|---|---|---|
| P0-1 | Pin and reconcile migration head/live schema; enumerate all billing writers | None | Schema diff and complete writer inventory |
| P0-2 | Workspace billing serialization and safe debit/reservation | P0-1 | PostgreSQL parallel distinct-key test; no overspend |
| P0-3 | Atomic generation acceptance with reservation + job + outbox | P0-2 | Transaction rollback and outbox fault injection |
| P0-4 | Recoverable payment inbox and exact amount/currency verification | P0-1; Xendit contract review | Sandbox + crash/replay/mismatch test report |
| P0-5 | Worker lease recovery, fencing, terminal settlement/release | P0-3 | Stale-worker rejection and abandoned-job recovery |
| P1-1 | Immutable payment intent purchase mapping and subscription activation | P0-4; Product policy | Correct plan/grant activation tests |
| P1-2 | Provider attempt and cost evidence | P0-5 | Retry/fallback attempt reconciliation |
| P1-3 | Secret storage review for platform_keys | Security review | Documented usage and approved secret protection |
| P1-4 | Package/job status consistency and persistence error handling | P0-5 | Handler tests across retry/terminal/error paths |

## 6. Required implementation readiness gates

Implementation may start only after:
1. The exact implementation branch and commit are pinned.
2. The complete migration chain and live staging schema are reconciled.
3. All writers to wallet, receipts, payment events, jobs, and plan/entitlement state are inventoried.
4. Product decisions for grant allocation, expiry, refunds, cancellation, renewal, and grace are approved.
5. MA-ADR-BILL-001 has engineering and security review.
6. Baseline tests are executed and recorded, with PostgreSQL integration environment available.
7. The implementation PR is scoped to one P0 objective and contains tests plus rollback/recovery notes.

Production release additionally requires MA-BILL-002 gates, Xendit sandbox evidence, shadow accounting parity, operational runbooks, and explicit release approval.

## 7. Additional repository-wide findings (2026-12-18)

### F-BILL-013 — Platform manual retry can commit without its audit record

**Severity: High / P1**

The platform manual retry route in `apps/api-ts/src/routes/platform.ts` updates a failed job to queued, then performs a separate insert into `platform_audit_logs`. These are separate pool queries, not one transaction. If the audit insert fails after the job update commits, the job is requeued without the corresponding audit record.

The route is nested under the platform guard, so this finding concerns audit atomicity rather than missing route-level platform authorization.

**Required closure:** perform the job state change and audit event insert in one transaction, or use a durable transactional outbox. Add a fault-injection test for audit insert failure.

### F-BILL-014 — Go DB integration test setup does not demonstrate a production-target safety guard

**Severity: High / P1 operational safety**

`apps/core-go/db/db_test.go` reads `DATABASE_URL` and performs cleanup DELETE statements against generation-job rows and test workspace identifiers. The inspected test setup does not demonstrate a hard guard that rejects production database targets before cleanup.

This does not prove the tests were run against production. It is a risk in the test harness if an unsafe connection string is supplied.

**Required closure:** run integration tests only against Testcontainers or a dedicated disposable database; add an explicit environment/connection safety guard before cleanup; prove production-target rejection. Never pass production `DATABASE_URL` to test commands.

### Deployment source clarification

The repository has two Go worker entrypoints, but both `cloudbuild.yaml` and the manual worker deployment workflow build `apps/worker-go/Dockerfile`, which compiles `apps/worker-go/main.go`. The other entrypoint at `apps/core-go/cmd/worker/main.go` must not be assumed to be deployed. Actual Cloud Run image/commit metadata remains unverified.

The expanded writer, deployment, worker, platform retry, and test-isolation evidence is recorded in [MA-BILL-005](./BILLING_WRITER_INVENTORY_SCHEMA_RECONCILIATION.md).


### F-BILL-015 — No row-level security is enabled in the fresh staging schema

**Severity: High / P1 defense-in-depth and tenant isolation**

A live catalog inspection of the newly provisioned isolated staging database after applying migrations 001–024 found 30 public base tables and zero tables with `relrowsecurity=true`; no RLS policies or non-internal triggers were present. The checked-in migrations also contain no RLS enablement or policy DDL. This does not prove an exploitable cross-tenant path by itself because API-level workspace guards exist, but it means tenant isolation is not enforced as a database-level boundary.

**Required closure:** document and approve the intended tenant isolation model; use a least-privilege runtime database role; implement and test RLS policies or document an explicitly accepted compensating-control design; include negative cross-tenant tests for reads and writes. Do not enable RLS ad hoc before verifying every application writer and worker path.


### F-BILL-016 — Checked-in backend deployment configuration conflicts with the approved Railway target

**Severity: High / P1 deployment governance and environment isolation**

The approved deployment direction is Railway for the API and worker, with Vercel for frontend applications and Neon PostgreSQL as the database system of record. However, the inspected `main` branch still documents and configures backend deployment through Google Cloud Build/Cloud Run: `cloudbuild.yaml`, `docs/deployment/CLOUD_BUILD.md`, and manual workflows `deploy-api-ts.yaml` / `deploy-worker-go.yaml`. Those workflows explicitly target production-named Cloud Run services and consume GCP credentials/secrets. No Railway project/service configuration or Railway deployment workflow was found in the inspected repository tree.

This is a repository configuration drift finding, not evidence that production currently runs on GCP or Railway. No deployment was triggered and no Railway service state was inspected.

**Required closure:** reconcile the checked-in deployment documentation and workflows with the approved Railway/Vercel/Neon topology; identify the Railway project, API service, worker service, environments, domains, health checks, and service-specific secrets; prove staging and production isolation; pin deployed commit/image SHAs. Disable or remove obsolete GCP deployment paths only through a reviewed change after confirming they are not used by any live environment.

## 8. Explicit non-authorization

This audit does not authorize application code changes, SQL migrations, live provider configuration, data conversion, production deployment, or live payment processing.

The current decision remains **NOT READY FOR BILLING IMPLEMENTATION** until the blocking gates above are closed.


## 9. Staging evidence addendum — 2026-12-18

A subsequent read-only inspection of the isolated Neon staging database was performed after the original source-only audit above. This addendum updates staging evidence only; it does not change the implementation authorization decision.

| Check | Result | Evidence / limitation |
|---|---|---|
| Staging project | `modulajar-staging` / `cool-base-76323279` | Isolated project; no production data copied |
| Branch/database | `staging` / `br-divine-morning-bi3uofkg`; database `modulajar` | PostgreSQL 17.12 |
| Migration ledger | Baseline 0 and versions 1–24 marked applied | SQL was applied transactionally through Neon; Goose CLI parity is not yet proven |
| Public tables | 30 | Read-only catalog query |
| RLS | 0/30 tables enabled; 0 forced | Confirms F-BILL-015 remains open |
| Roles | `modulajar_owner` and `modulajar_runtime` exist | Role existence alone is insufficient |
| Runtime direct ACLs | `aclexplode(pg_class.relacl)` confirms `modulajar_runtime` has SELECT, INSERT, UPDATE, DELETE on all 30 public tables and USAGE/SELECT on `goose_db_version_id_seq` | This is broad direct DML access, including UPDATE/DELETE on append-only `wallet_ledger` and `platform_audit_logs`; not least privilege |

### Critical runtime-role privilege finding

A second read-only catalog query expanded table ACLs directly with `aclexplode(pg_class.relacl)`. It confirms `modulajar_runtime` has direct SELECT, INSERT, UPDATE, and DELETE grants on all 30 public tables, plus USAGE/SELECT on the Goose ledger sequence. This includes destructive UPDATE/DELETE permissions on `wallet_ledger`, `platform_audit_logs`, `payment_events`, `receipts`, and `platform_keys`.

This is a **critical least-privilege and audit-integrity blocker**. It means append-only intent is not enforced by database privileges for the runtime role. The earlier `information_schema.role_table_grants` result did not surface these grants; direct PostgreSQL ACL expansion is the controlling evidence and this addendum supersedes that earlier interpretation.

Do not connect production services using this role in its current state. Do not revoke privileges ad hoc: first produce separate API, worker, and migration privilege matrices, account for every writer, then prepare a reviewed staging-only grant change and negative privilege tests. No privilege changes were made during this audit.

### Updated gate assessment

- **P0-1B — partially closed for isolated staging:** migration versions 001–024 are present in the compatible ledger and the live catalog reports 30 public tables. Still open: Goose CLI parity, complete schema diff against every migration, and effective runtime-role privilege validation.
- **P0-1A — open:** exact deployed API/worker SHAs have not been established.
- **P0-1C — partial:** source writer inventory exists, but external scripts, scheduled tasks, manual operations, and all runtime writers still require confirmation.
- **P0-2 through P0-5 — open:** wallet serialization, atomic job/outbox acceptance, recoverable payment inbox and amount/currency verification, and worker lease/fencing have not been implemented or proven.
- **F-BILL-015 — open:** RLS remains disabled on all 30 public tables. Do not enable it ad hoc; first reconcile API, worker, and admin writer paths and tenant-context propagation.
- **F-BILL-016 — open:** Railway staging configuration has been staged outside this PR, but service deployment, environment variables, runtime connectivity, and deployed SHAs remain unverified.

**Decision remains: NOT READY FOR BILLING IMPLEMENTATION / NOT READY FOR PRODUCTION.** The staging database bootstrap is useful evidence, but it does not authorize billing code changes, RLS migrations, payment activation, or deployment. Continue with evidence reconciliation and review gates before implementation.


## 10. Source-level billing and worker re-audit — 2026-12-18

This source review was performed against `main` at baseline commit `c0954896310493d247c3b803a916082a91a4b4f7`. It is a static source inspection, not a runtime exploit test. It supplements the staging ACL evidence above and does not authorize billing implementation or activation.

### Critical findings confirmed in the current source

| Finding | Evidence | Risk / required closure |
|---|---|---|
| Wallet debit is not concurrency-serialized | `apps/api-ts/src/lib/wallet.ts`: `debit()` computes SUM(balance) in a CTE and inserts if sufficient, but takes no workspace-scoped lock or serializable transaction. Concurrent debits with different reference IDs can both observe the same balance. | P0 overspend / negative effective balance. Add a proven per-workspace serialization strategy and concurrent race tests. |
| Generic payment callback does not verify paid amount/currency | `apps/api-ts/src/routes/billing.ts`: callback resolves receipt by external reference and credits `receipt.amount`; `paid_amount` is typed but not compared. No currency check is performed in this flow. | P0 unauthorized/mismatched payment credit. Verify provider-authoritative amount, currency, invoice/payment identity, and final state against immutable intent data before credit. |
| Generic callback inbox is not recoverable | The callback inserts `payment_events(status='processing')` before business processing. Duplicate provider event IDs return `idempotent_replay` without checking or resuming an earlier `processing`/failed event. Subsequent business writes are not one transaction. | P0 a crash or transient DB error can strand an event permanently and/or leave receipt, ledger, and event status inconsistent. Implement transactional inbox claim plus retryable processing state and reconciliation. |
| Generic callback logs signature material | Invalid-signature branch logs both `signature` and `computedSignature`. | High secret-derived authentication material disclosure in logs. Remove both values from logs; retain only a safe failure reason/correlation ID. |
| Xendit invoice creation is not durably paired with the receipt | `topup-intent` calls Xendit before inserting the local receipt. A local insert failure can leave a live payable invoice with no durable local intent. | High orphaned payment / reconciliation risk. Persist an immutable intent first, use provider idempotency, then attach provider invoice identity with recoverable state transitions. |
| Xendit webhook does not compare provider amount/currency/invoice identity to the stored intent | `/webhooks/xendit` validates callback token and status, then resolves by `external_id`; it does not compare provider amount or currency with the original intent. | P0 payment integrity. Verify the authoritative provider object and exact amount/currency/invoice ID before settlement. |
| Xendit webhook replay and settlement are race-prone | The event row is inserted before processing; duplicate IDs return immediately even if prior state is still `processing`. Receipt status is read before the transaction, and the transaction updates by receipt ID without a pending-state compare-and-set. Ledger idempotency uses provider event ID rather than the stable receipt ID. | P0 duplicate-credit / stuck-inbox risk under concurrent distinct events or crashes. Use a stable receipt-level ledger reference, atomic receipt claim, and recoverable event processing in one transaction. |
| Xendit intent stores credits in `receipts.amount`, not the payable IDR amount | Top-up intent sends `amount_idr` to Xendit but inserts `tier.credits` into `receipts.amount`; the webhook later credits that column. The payable amount is not durably stored in the shown receipt write. | High accounting and reconciliation gap. Separate `amount_minor`/currency from granted credit units and persist both immutably. |
| Subscription upgrade mapping is ambiguous | Upgrade receipt stores `plan.base_credits`; webhook later selects a plan by `base_credits` with `LIMIT 1`, rather than persisting the exact intended `plan_id` in the payment intent. | High risk of activating the wrong plan when credit quantities overlap/change. Persist exact plan and policy version on the intent. |
| Worker completion/failure is not fenced and persistence errors are ignored | `apps/core-go/db/db.go` validates status in a separate SELECT before unconditional UPDATE; no lease owner/token or fencing generation is checked. `apps/core-go/worker/handler.go` ignores errors from MarkJobDone, MarkJobFailed, and package status updates. | P0 stale-worker overwrite and false-success risk. Add lease expiry, heartbeat, fencing token, compare-and-set transitions, and fail closed on persistence errors. |

### Updated source-level gate decision

- **P0-2 wallet serialization: OPEN / confirmed source defect.**
- **P0-4 payment verification and recoverable inbox: OPEN / confirmed source defects.**
- **P0-5 worker lease/fencing and persistence correctness: OPEN / confirmed source defects.**
- **Append-only ledger/audit enforcement: OPEN**, because the staging runtime role has broad UPDATE/DELETE grants despite source-level append-only intent.
- **Billing readiness: NOT READY.** These findings must be remediated in reviewed, isolated changes with targeted concurrency, fault-injection, webhook replay, amount/currency mismatch, and stale-worker tests before any live payment activation.

The CI runs for PR #116 and PR #117 completed with all seven jobs successful on their respective tested heads. CI success does not close any of the runtime correctness or security findings above. Neither PR has been merged and no deployment or live payment action was performed.


### Additional source findings — usage reservation, bundles, and voucher grants

| Finding | Evidence | Risk / required closure |
|---|---|---|
| Generation debit and job creation are separate commits | `apps/api-ts/src/routes/generate.ts` debits the wallet before inserting `generation_jobs`; package creation may also occur earlier. | P0 a later insert/template lookup failure can charge the workspace without a durable job. Reserve/debit, package/job creation, and outbox enqueue must commit atomically or use a recoverable reservation state. |
| Bundle debit and bundle/job creation are separate commits | `apps/api-ts/src/routes/bundle.ts` debits first, then inserts bundle, package, and multiple generation jobs through separate queries. | P0 partial bundle creation or charge-without-work on any intermediate failure. One transaction must cover reservation, bundle, package, all jobs, and outbox records. |
| Voucher redemption and credit/receipt writes are not one transaction | `apps/api-ts/src/routes/voucher.ts` calls voucher redemption, then separately inserts receipt, credits ledger, and updates receipt ledger ID. | P0 a voucher can be consumed while receipt or ledger credit fails. Redeem-state transition, receipt, and ledger grant must be atomic and idempotent. |
| Generation idempotency lookup omits workspace scope in SQL and key omits teacher/package context | `generate.ts` computes a key from workspace, pack, semester, and school year, then looks up `generation_jobs` by `generation_id` only. | P1 cross-context collision / unintended reuse risk, compounded by the global UNIQUE constraint on `generation_id`. Confirm intended semantics and use an explicit composite key with tenant/context scope. |
| Active-job guard is a check-then-act query | `generate.ts` selects active jobs before creating a job; there is no lock or database constraint shown that serializes concurrent requests. | P1 concurrent requests can both pass the guard. Enforce the invariant transactionally with a partial unique index or serialized workspace reservation, with race tests. |

These additional findings reinforce that current generation and bundle flows do not meet the required atomic acceptance/reservation invariant. No code or database changes were made as part of this source review.
