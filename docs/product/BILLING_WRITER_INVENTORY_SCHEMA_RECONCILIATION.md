# Billing Writer Inventory and Schema Reconciliation

| Field | Value |
|---|---|
| Document ID | MA-BILL-005 |
| Version | 1.0-draft |
| Status | **STAGING SCHEMA INSPECTED — GOOSE CLI PARITY AND RUNTIME ROLE VALIDATION OPEN** |
| Audit type | Read-only writer inventory and repository migration reconciliation |
| Source baseline | `main`, source blob SHAs listed below |
| Date | 2026-12-18 |
| Related | MA-BILL-002, MA-BILL-003, MA-BILL-004 |

## 1. Purpose and decision

This document inventories the application paths that create or mutate billing-related state and reconciles those paths against the repository's migration chain.

**Decision:** no billing implementation or migration should begin until the live staging schema and migration ledger are compared with this repository baseline and every writer in this inventory is accounted for.

This is repository-source evidence only. It does not establish which commit is deployed, which migrations have run in staging/production, or whether any external provider configuration is active.

## 2. Audit scope and evidence rules

Reviewed:
- API route and library files under `apps/api-ts/src/routes` and `apps/api-ts/src/lib` that reference wallet, receipt, payment event, voucher, subscription, pricing plan, or generation-job state.
- Go worker persistence paths for job acquisition/completion/failure and referral reward credit.
- Relevant migrations 001–006, 012, 019, 020, 022–024, plus migration inventory 001–024.

Not reviewed as part of this focused pass:
- Every unrelated route and every migration line-by-line.
- Deployed application commit, live database schema, Goose migration ledger, database roles/permissions, provider dashboard, or runtime logs.
- Test execution. Existing test source was inspected in MA-BILL-004, but no tests were run.

Evidence labels:
- **Confirmed writer:** inspected source executes an INSERT/UPDATE affecting the named state.
- **Read path:** inspected source reads state but does not mutate it.
- **Not evidenced:** no writer found in the inspected source set; not proof that no writer exists elsewhere or in an external service.

## 3. Writer inventory

### 3.1 Wallet ledger writers

| Writer | File / operation | State effect | Transaction boundary | Finding |
|---|---|---|---|---|
| Shared credit helper | `apps/api-ts/src/lib/wallet.ts::credit` | Inserts positive credit; unique key `(workspace_id, reference_id, type)` | Uses caller-provided DB client; no transaction of its own | All credit callers must supply a transaction when atomic coupling is required |
| Shared debit helper | `apps/api-ts/src/lib/wallet.ts::debit` | Sums balance then inserts debit | One SQL CTE, but no workspace serialization lock | Distinct concurrent references can race; see MA-BILL-004 F-001 |
| Generate route | `apps/api-ts/src/routes/generate.ts` | Calls debit with `JOB:<jobId>` | Debit is separate from job insert | Debit-before-job gap; F-002 |
| Bundle route | `apps/api-ts/src/routes/bundle.ts` | Calls debit with `BUNDLE:<bundleId>` | Debit is separate from bundle/package/multiple job inserts | **Additional P0:** partial bundle persistence can leave a full debit with incomplete work |
| Voucher route | `apps/api-ts/src/routes/voucher.ts` | Calls credit after voucher redemption | Redemption transaction has already committed; receipt/credit are separate calls | **Additional P0:** voucher can become redeemed without corresponding credit |
| Billing webhook routes | `apps/api-ts/src/routes/billing.ts` | Credit for legacy callback and Xendit callback | Legacy path has no encompassing transaction visible; Xendit path groups receipt/ledger/event in one transaction | Legacy and Xendit fulfillment semantics differ |
| Go worker referral reward | `apps/core-go/db/db.go::MarkJobDone` | CTE inserts `ReferralReward` credit directly into `wallet_ledger` | Same SQL statement as job/referral update, but not the TypeScript wallet helper | Must be included in wallet concurrency, idempotency, and audit design |

Read-only wallet routes include `apps/api-ts/src/routes/wallet.ts` and balance/report queries in workspace/platform routes.

**Required invariant:** all credit and debit writers must share one serialization and idempotency contract. A TypeScript-only fix is insufficient while the Go worker can write directly to the ledger.

### 3.2 Receipt writers

| Writer | File / operation | State effect | Finding |
|---|---|---|---|
| Legacy top-up intent | `billing.ts` | Inserts pending receipt with credit amount; no Xendit invoice created in this route | Legacy/manual confirmation path remains distinct |
| Xendit top-up intent | `billing.ts` | Calls Xendit invoice API, then inserts pending receipt | Provider invoice can exist if local receipt insert fails; invoice ID is returned but not persisted on receipt |
| Subscription upgrade intent | `billing.ts` | Calls Xendit invoice API, then inserts receipt with `payment_method='xendit_upgrade'` and `amount=plan.base_credits` | IDR invoice amount and stored credit amount are different units; plan ID/version is not persisted |
| Standard payment webhook | `billing.ts` | Updates receipt status | Not the same transaction model as Xendit route; must be separately migrated or retired |
| Xendit webhook | `billing.ts` | Updates receipt to confirmed and later ledger ID | Receipt/ledger/event changes are in one DB transaction after inbox insert |
| Voucher redemption | `voucher.ts` | Inserts already-confirmed receipt after voucher status commits | Failure between voucher commit and receipt insert is unrecoverable by the current flow |
| Platform console | `platform.ts` | Reads receipts for dashboards and reports | Read path in inspected code; one report filters status='paid' while Xendit fulfillment writes 'confirmed' — status vocabulary is inconsistent |

**Required invariant:** receipt is a durable immutable purchase intent before calling the provider; it stores both the exact payable amount/currency and the purchased entitlement/credit/grant target. Receipt status transitions are atomic with the corresponding business effect.

### 3.3 Payment event writers

| Writer | File / operation | State effect | Finding |
|---|---|---|---|
| Standard callback | `billing.ts` | Inserts event as processing; updates to processed/failed variants | Uses custom signature flow; no durable lease/recovery contract |
| Xendit callback | `billing.ts` | Inserts event as processing; later updates processed/failed_no_receipt | Inbox insert precedes fulfillment transaction; crash window exists |
| Other writers | Inspected API route/lib set | None identified | Reconfirm across all services before schema design |

### 3.4 Generation job and billing coupling writers

| Writer | File / operation | State effect | Finding |
|---|---|---|---|
| Single generate | `generate.ts` | Inserts one queued job after wallet debit | No shared transaction with debit |
| Bundle generation | `bundle.ts` | Inserts bundle, package, then several jobs after debit | Multiple independently committed inserts; partial batch possible |
| Go acquire | `apps/core-go/db/db.go::AcquireJob` | Claims queued job using `FOR UPDATE SKIP LOCKED`, sets running/locked_at, increments attempt_count | Atomic acquisition exists; no lease reclaim was found in inspected worker path |
| Go complete | `MarkJobDone` | Validates current state, updates job, may insert referral reward | State validation read and update are not a single compare-and-set |
| Go fail/retry | `MarkJobFailed` | Moves job to queued or failed, sets backoff and clears locked_at | Handler can subsequently mark package failed even when job was requeued |
| Platform admin | `apps/api-ts/src/routes/platform.ts` | Administrative generation-job state update | Must be included in state transition authorization and fencing model |
| Jobs/workspace/platform routes | Various | Status and reporting reads | Read paths are not authoritative billing writers |

**Required invariant:** accepted work, usage reservation, and durable dispatch intent commit together. Worker state transitions must use expected-state and fencing-token conditions; abandoned leases must be recoverable without allowing stale workers to settle.

### 3.5 Subscription and pricing writers

| Writer | File / operation | State effect | Finding |
|---|---|---|---|
| Free plan upgrade | `billing.ts` | Directly updates `workspaces.plan_id` and `subscription_status` | No subscription period, immutable subscription record, or entitlement grant |
| Paid upgrade fulfillment | `billing.ts` | Selects plan by `base_credits = receipt.amount`, then updates workspace | Plan identity inferred from credits; historical intent is not immutable |
| Platform pricing management | `platform.ts` | Updates `pricing_plans.base_price_idr` and `base_credits` | Mutating price/credits can change the meaning of historical receipts if they are not snapshotted |
| Other subscription writers | Inspected route/lib set | None identified beyond above | Reconfirm across services and admin scripts |

**Required invariant:** payment intent references immutable plan ID/version and price snapshot. Subscription lifecycle and feature entitlements must not be represented by mutable wallet credit totals.

### 3.6 Voucher writers

- `voucherService.redeem` uses a transaction and `SELECT ... FOR UPDATE` to prevent concurrent redemption of the same code.
- It commits the voucher status update before the route creates the receipt and ledger credit.
- Voucher generation inserts codes in a loop; the inspected route does not wrap the batch in a single transaction.
- Voucher expiry is checked in application code and status may remain `active` even when `expires_at` is in the past.

**Required invariant:** voucher redemption, receipt creation, usage grant/ledger posting, and voucher state transition are one atomic business transaction, with expiry evaluated using database time.

## 4. Migration-to-code reconciliation

### 4.1 Core billing schema

| Migration | Repository definition | Code dependency / mismatch |
|---|---|---|
| 001 | `wallet_ledger.reference`, `amount INT`; `receipts.amount INT`; initial `generation_jobs.idempotency_key` | Historical starting schema only |
| 003 | Renames ledger `reference` to `reference_id`; adds metadata; checks positive amount and credit/debit type; unique workspace/reference/type | Matches current wallet helper's idempotency index expectation |
| 004 | Renames job `idempotency_key` to `generation_id`; adds attempt_count, locked_at, next_run_at, last_error, metadata; status check; unique workspace/generation_id | Does not define lease expiry, heartbeat, fencing token, reservation link, or outbox |
| 006 | Creates `payment_events` with globally unique `provider_event_id`, payload_hash, received_at, free-text status, metadata | No provider namespace, event lease, attempts, retry schedule, processed timestamp, or recoverable inbox contract |
| 020 | Adds receipt payment_method and ledger_id; creates voucher_codes with credits/status/expires_at | Does not add expected IDR amount, currency, provider invoice ID, purchase type, plan reference/version, or immutable grant target |
| 022 | Creates pricing_plans; adds workspaces.plan_id and subscription_status; seeds Personal/Institution plans | Pricing plan has mutable base price/credits and features JSON; no plan version or subscription period/history |
| 024 | Creates platform_keys with key_value TEXT, platform config, outbound webhooks | Raw key storage requires separate security review; no conclusion about actual use or exposure |

### 4.2 Migration ordering and version assumptions

The repository tree on `main` contains migrations 001 through 024. The migration filenames and selected SQL files were inspected. This does not prove the live database applied all 24 migrations in order.

Notable ordering:
- The `pricing_plans` table is created late in migration 022, while billing routes query it.
- The current job schema depends on the rename in migration 004.
- The current receipt payment method/ledger ID fields depend on migration 020.
- The current payment webhook depends on migration 006.

Before implementation, collect:
1. `goose status` output from the target staging DB.
2. Actual database schema for all tables in this document.
3. Exact deployed API and worker commit SHAs.
4. Database role grants, triggers, and indexes affecting these tables.
5. Any manual SQL or provider reconciliation scripts outside this repository migration chain.

## 4.3 Live staging evidence collected 2026-12-18

A read-only inspection was performed against the isolated Neon staging project after the migration bootstrap described in the PR evidence package.

| Item | Observed result | Qualification |
|---|---|---|
| Project | `modulajar-staging` / `cool-base-76323279` | Isolated staging project |
| Branch | `staging` / `br-divine-morning-bi3uofkg` | PostgreSQL 17.12 |
| Database | `modulajar` | No production data copied |
| Migration ledger | Baseline 0 plus versions 1–24, all `is_applied=true` | Ledger is Goose-compatible; exact SQL was applied transactionally through Neon, not by Goose CLI |
| Public base tables | 30 | Catalog inspection |
| RLS | 0/30 tables enabled; 0 forced | Confirmed by `pg_class.relrowsecurity/relforcerowsecurity` |
| Postgres roles | `modulajar_owner`, `modulajar_runtime` exist | Role existence does not prove application connectivity |
| Runtime table grants | Direct ACL inspection (`aclexplode`) shows `modulajar_runtime` has SELECT, INSERT, UPDATE, DELETE on all 30 public tables and USAGE/SELECT on `goose_db_version_id_seq` | Excessive write/delete authority; wallet_ledger is not append-only at the database privilege boundary |

**Updated P0-1B assessment:** the staging catalog and migration ledger have now been inspected and versions 001–024 are present. This closes the initial unknown migration-head question for this isolated staging branch only. It does **not** close Goose CLI parity, full schema-vs-migration diff, effective runtime-role permissions, or deployed-service SHA reconciliation.

**Critical operational blocker:** `modulajar_runtime` already has broad direct DML grants on all 30 public tables, including UPDATE and DELETE on `wallet_ledger`, `platform_audit_logs`, `payment_events`, `receipts`, and `platform_keys`. It also has sequence USAGE/SELECT. This violates the intended append-only ledger/audit boundary and least-privilege principle. The runtime role is not a safe production role as currently granted. A reviewed privilege matrix must distinguish API, worker, and migration duties; remove UPDATE/DELETE from append-only evidence tables; restrict platform/configuration tables; and validate all actual writers before changing grants. No grants were changed during this read-only audit.

**RLS remains open:** the live catalog confirms no RLS is enabled. This is not permission to enable RLS ad hoc; the complete API/worker/admin writer inventory and tenant context propagation must be reconciled first.

## 5. Cross-cutting contract gaps

| Contract | Current repository evidence | Required target |
|---|---|---|
| Money vs usage units | `receipts.amount` reused for credits and IDR-related purchase logic | Explicit `amount_minor`, `currency`, and separate usage units |
| Payment intent identity | Receipt has external_ref; provider invoice ID not persisted | Immutable purchase intent + provider invoice identity |
| Event deduplication | Globally unique provider_event_id | Unique `(provider, provider_event_id)` |
| Event recovery | Status text only | Inbox state machine, lease, attempts, retry time, terminal reason |
| Wallet concurrency | SUM CTE + unique idempotency index | Workspace-scoped serialization for every writer |
| Usage reservation | Debit before job insert | Reserve/authorize, commit job + outbox, settle/release |
| Bundle atomicity | Debit then sequential independent inserts | One transaction for bundle, package, jobs, reservations, outbox |
| Voucher atomicity | Voucher transaction commits before credit | One transaction across voucher, receipt, grant/ledger |
| Worker recovery | locked_at and stuck counter | Lease expiry, heartbeat, fencing, recovery worker |
| Subscription entitlement | Workspace plan pointer + credit inference | Immutable subscription and entitlement grant records |
| Auditability | Metadata JSONB and platform logs | Append-only business event evidence with actor/correlation and state transitions |

## 6. Required source-of-truth ownership

| Domain | Authoritative owner | Must not be authoritative |
|---|---|---|
| Money received | Verified provider payment + immutable local payment intent | Browser redirect or client callback payload alone |
| Payment event processing | Durable payment inbox and fulfillment transaction | HTTP 200 response alone |
| Subscription state | Subscription lifecycle record | Receipt amount or wallet credit balance |
| Feature access | Entitlement grants derived from subscription/policy | PAYG balance |
| AI usage allowance | Usage grants/reservations/events | Mutable plan base_credits |
| PAYG usage | Purchased usage grant + append-only usage accounting | Subscription-only feature flags |
| Job execution | Generation job state with lease/fencing | Package status alone |
| Wallet legacy balance | Append-only ledger, pending migration strategy | Cached balance without reconciliation |

## 7. P0 remediation work packages

| ID | Work package | Required closure evidence |
|---|---|---|
| P0-1A | Pin target branch/commit and deployed service SHAs | Signed-off source baseline |
| P0-1B | Reconcile staging Goose ledger and schema | Schema diff for all tables/indexes/constraints |
| P0-1C | Complete writer inventory across API, Go worker, admin jobs, scripts, and scheduled tasks | Owner-approved writer register |
| P0-1D | Decide one transaction/serialization boundary for every wallet writer | PostgreSQL concurrency proof, including referral credit |
| P0-1E | Define atomic bundle and single-generation acceptance | Rollback/fault-injection evidence |
| P0-1F | Define atomic voucher redemption | Failure injection after each SQL operation |
| P0-1G | Define payment intent/inbox schema and recovery | Xendit sandbox amount/currency, replay, crash-recovery evidence |
| P0-1H | Define worker lease and fencing protocol | Stale worker cannot complete/release after lease loss |

## 8. Open blockers

- **OD-005-01:** Which exact commit is deployed to staging and production?
- **OD-005-02:** What is the current staging Goose migration ledger and schema diff?
- **OD-005-03:** Are there billing writers in scheduled jobs, scripts, SQL functions, triggers, or other services not in the inspected TypeScript/Go paths?
- **OD-005-04:** Should the legacy standard callback and legacy top-up route be retired, or migrated to the same payment inbox contract?
- **OD-005-05:** What is the canonical monetary representation (IDR minor unit) and credit/usage conversion policy?
- **OD-005-06:** Should referral rewards remain in wallet ledger, and what is their relationship to subscription/PAYG grants?
- **OD-005-07:** What is the approved bundle partial-failure/refund policy?
- **OD-005-08:** What is the approved voucher expiry and redemption recovery policy?
- **OD-005-09:** Is `platform_keys` actively used for provider secrets, and if so what protects the values?
- **OD-005-10:** Are there external operators or manual admin procedures that mutate receipts, wallet ledger, subscriptions, or jobs?

## 9. Source baseline — exact inspected blob SHAs

| File | Blob SHA |
|---|---|
| `apps/api-ts/src/lib/wallet.ts` | `8d22b5e6b39b240bc857df3b3c9857d820bc0c5b` |
| `apps/api-ts/src/lib/voucher.ts` | `5dec7d7f84badaa59ed1f973003658d0d9db511c` |
| `apps/api-ts/src/routes/billing.ts` | `3391908011ee7725fbf67c63d4aa0a8a61e94c3c` |
| `apps/api-ts/src/routes/bundle.ts` | `2218dd99e187eb1dbefdec4af833f5e30054bd92` |
| `apps/api-ts/src/routes/generate.ts` | `41decee6ae91d2802cfd85ffd80d8bef669a0e5d` |
| `apps/api-ts/src/routes/platform.ts` | `2b6626cb0b71c47f45c035b0c312cb8aa4937169` |
| `apps/api-ts/src/routes/voucher.ts` | `5f7bd5e8628277d8febca4071bfebe02152ce1d3` |
| `apps/api-ts/src/routes/wallet.ts` | `8ea2ebdbb3d351c9b38ec3b7f90317a9dc956320` |
| `apps/core-go/db/db.go` | `60f8115a296f4350853c9318fc3dd997ef8b2337` |
| `apps/core-go/worker/handler.go` | `ef116dec9c0ceb467b1b349114de27063449a401` |
| `migrations/001_initial_schema.sql` | `f22ed427b2cde6cc15f663b058bb3163ee546538` |
| `migrations/003_wallet_ledger_hardening.sql` | `b295e304b4b0679969b652b8ad16ac3895afcfea` |
| `migrations/004_queue_hardening.sql` | `b4b500ff7da079ae0b2f36f6224cbdab0007df66` |
| `migrations/006_payment_events.sql` | `83e7a26c6476b8ed2026b2ff29f87bca1df1efbc` |
| `migrations/020_payment_rail_vouchers.sql` | `ae3ce90432b3655f9b47d08e5807e213ab82d63b` |
| `migrations/022_platform_admin_infrastructure.sql` | `a8d70d58eeae74ea5bf8c874109cea0a39976df3` |
| `migrations/024_platform_advanced_infrastructure.sql` | `b13b01c48f29b3bb99fd9b0b7546ab70ef4172a2` |

## 10. Repository-wide deployment and operational scan

### 10.1 Actual worker build entrypoint

The repository contains two Go worker entrypoints:

- `apps/core-go/cmd/worker/main.go`
- `apps/worker-go/main.go`

The deployment definitions inspected build **`apps/worker-go/Dockerfile`**, whose Go build runs from `apps/worker-go` and compiles that module's main package. Both worker entrypoints import shared `apps/core-go/db` and `apps/core-go/worker` packages, but the Cloud Build and manual GitHub Actions worker deployment definitions point to the `apps/worker-go/Dockerfile` image.

Consequences:
- For deployed-worker source review, prioritize `apps/worker-go/main.go` and shared `apps/core-go` packages.
- `apps/core-go/cmd/worker/main.go` is a second executable path and should not be treated as the deployed binary without deployment evidence.
- This source observation does not establish which image or commit is currently running in any environment.

### 10.2 Worker completion and referral reward transaction

The Go `MarkJobDone` SQL statement performs job status update, referral reward flag update, and reward ledger insert through one CTE statement. This is a positive atomicity property for that SQL execution.

However:
- Status is read and validated in a separate query before the CTE.
- The CTE update predicate is job ID and workspace ID; it does not require the previously observed status or a worker lease/fencing token.
- The handler ignores errors returned by `MarkJobDone`, `MarkJobFailed`, and package status updates.
- A stale worker can race with a retry/reacquisition and attempt a terminal transition without proving current ownership.
- The referral reward update has a `reward_granted = false` predicate, which limits duplicate reward grants from this CTE, but does not solve stale job ownership.

This confirms the need for compare-and-set transitions plus lease/fencing, and for the handler to propagate persistence failures.

### 10.3 Platform manual retry audit atomicity

The platform retry route updates a failed job to queued, then inserts a platform audit log in a separate database operation. If the audit insert fails after the state update commits, the job may be requeued without its corresponding audit record.

Required target: state change and audit event should commit in one transaction, or a durable transactional outbox must guarantee audit delivery. The route is platform-guarded in the inspected source.

### 10.4 Test database isolation risk

The Go DB test setup reads `DATABASE_URL` directly and performs cleanup DELETE statements against generation-job rows with test-like identifiers/workspace IDs. The test source does not demonstrate a hard guard that rejects production database targets.

Required operational gate:
- Run database integration tests only against ephemeral/Testcontainers or a dedicated disposable test database.
- Add an explicit environment/connection safety guard before any cleanup statement.
- Never supply production `DATABASE_URL` to test commands.
- Include test isolation evidence in the implementation verification plan.

No tests were run during this audit.

### 10.5 Deployment source files inspected

| File | Blob SHA | Evidence |
|---|---|---|
| `.github/workflows/deploy-worker-go.yaml` | `d338aa2165b11a2d3b2ec060b1932937fdd24512` | Manual worker deploy builds `apps/worker-go/Dockerfile` |
| `cloudbuild.yaml` | `fe3dea01a63488786798181a186c3f028c063fd5` | Cloud Build builds API and worker images from the same `$COMMIT_SHA` and deploys Cloud Run services |
| `apps/worker-go/Dockerfile` | `5ef978aac37881b2a308f303126cc87858a836c6` | Compiles `apps/worker-go` module |
| `apps/worker-go/main.go` | `a8fafa7f7e182f69a5686c86064eb50e515b3bea` | Worker HTTP service entrypoint |
| `apps/core-go/cmd/worker/main.go` | `5f9afec2ae5a1b198ca98dc6a74851250d19a88c` | Alternate worker entrypoint |
| `apps/api-ts/src/routes/platform.ts` | `2b6626cb0b71c47f45c035b0c312cb8aa4937169` | Platform retry state update followed by separate audit insert |
| `apps/core-go/db/db_test.go` | `52e5d1941e3916bae3d2b4145a3fe0e5c8fe2db7` | Test setup cleanup statements using `DATABASE_URL` |
| `apps/core-go/db/db.go` | `60f8115a296f4350853c9318fc3dd997ef8b2337` | Job acquire/complete/fail and referral reward SQL |
| `apps/core-go/worker/handler.go` | `ef116dec9c0ceb467b1b349114de27063449a401` | Worker handler ignores several persistence errors |

### 10.6 Updated P0/P1 implications

| Priority | Item | Required closure |
|---|---|---|
| P0 | Worker lease/fencing and stale-worker protection | Lease expiry, ownership token, compare-and-set SQL, stale-worker tests |
| P0 | Generation/bundle atomic acceptance | Reservation + job(s) + outbox in one transaction |
| P0 | Voucher redemption atomicity | Voucher state + receipt + grant/ledger in one transaction |
| P1 | Worker persistence error handling | No silent success when job/package state writes fail |
| P1 | Platform retry audit atomicity | Retry and audit event commit together |
| P1 | Integration test DB safety | Production-target rejection and disposable DB evidence |
| P1 | Deployment baseline | Pin actual deployed API/worker SHA from Cloud Run metadata |


### 10.7 Full migration-file scan for database-side writers and policies

All 24 numbered SQL migration files currently present in `main` (001–024) were scanned for database-side mutation mechanisms and audited billing table references.

Observed in the migration files:
- No `CREATE FUNCTION`, `CREATE TRIGGER`, `CREATE POLICY`, `CREATE RULE`, `ENABLE ROW LEVEL SECURITY`, or `FORCE ROW LEVEL SECURITY` statements were found by the static scan.
- The audited billing tables are defined/altered through table DDL, constraints, and indexes in the migration files; the referral reward write is implemented in application-issued SQL in the Go DB package.
- This is evidence about the checked-in migration files only. It does not establish that staging has no manually created functions, triggers, policies, RLS settings, or objects introduced by out-of-band SQL.

Migration inventory includes every numbered file from `001_initial_schema.sql` through `024_platform_advanced_infrastructure.sql`; the presence of these files does not prove they are applied in staging.

### 10.8 CI migration validation evidence

GitHub Actions run **50240293136** for candidate commit `a50590f051711339a9ec25c70a3783e62030d6cc` completed successfully on 2026-12-18. All seven jobs completed with success: `core-go`, `api-ts`, `migration-test`, `ops-web`, `console-web`, `worker-go`, and `web`.

The CI workflow uses an ephemeral PostgreSQL 16 service. The migration-test job ran Goose `up`, `down`, then `up` again. The core-go job ran migrations and Go tests against its ephemeral PostgreSQL service. This is repository CI evidence only, not a staging migration ledger or live-schema comparison.

Run: https://github.com/itswork-app/modulajar/actions/runs/50240293136

## 11. Staging evidence collection

The read-only procedure for collecting deployed commit SHAs, Goose migration status, and live staging schema metadata is defined in [MA-BILL-006 — Staging Billing Evidence Collection Protocol](./BILLING_STAGING_EVIDENCE_COLLECTION.md). No connection string, credential, or production data should be shared.

## 12. Explicit non-authorization

This document authorizes no code changes, schema migrations, data repair, provider configuration, secrets changes, or deployment. It is an audit and design input only.

**Readiness remains NOT READY** until MA-BILL-004 gates and the P0 closures in this document are evidenced.


## 13. Live isolated staging schema verification (2026-12-18)

Target: Neon project `modulajar-staging` (`cool-base-76323279`), branch `staging` (`br-divine-morning-bi3uofkg`), database `modulajar`, PostgreSQL `17.12`.

Migration source is pinned to repository `main` commit `c0954896310493d247c3b803a916082a91a4b4f7`. The exact Up SQL from all 24 numbered migration files was replayed in order, one database transaction per migration, with a Goose-compatible `goose_db_version` ledger initialized at version 0 and each successful version recorded in the same transaction. This was executed through the Neon transactional SQL interface, **not** by invoking the Goose CLI; it is not a substitute for a future CI/CLI parity check.

Verified results:
- 30 public base tables; no missing migration versions 1–24.
- Goose ledger contains 25 applied rows: baseline 0 plus 1–24.
- 0 non-internal triggers; 0 public tables with RLS enabled; 0 RLS policies found.
- Business data tables remain empty: workspaces, workspace_members, teachers, wallet_ledger, receipts, payment_events, generation_jobs, platform_keys, platform_roles, platform_webhooks, voucher_codes all contain 0 rows.
- Expected static seeds: 4 `schools_reference`, 2 `pricing_plans`, 4 `platform_config` rows.
- Schema inspection confirms expected wallet ledger constraints and indexes. It also reveals `generation_jobs_idempotency_key_key` (global UNIQUE on `generation_id`) remains alongside `uniq_generation_workspace`; migration 004 drops the named non-unique index but does not remove the inline UNIQUE constraint created in migration 001. Confirm whether global uniqueness is intended before treating the workspace-scoped index as the sole idempotency boundary.
- Migration 024 seeds a hidden `global_banner` with text `Production environment active`; `visible=false`, but the staging copy should be reviewed before enabling that banner.

No production rows were copied and no runtime services have connected to this database.


## 14. Deployment topology correction — approved target is Railway, not GCP

The approved architecture direction is Railway for API and worker, Vercel for frontend applications, and Neon PostgreSQL as SSOT. Inspection of the checked-in `main` branch nevertheless finds only the legacy GCP backend deployment path: `cloudbuild.yaml`, `docs/deployment/CLOUD_BUILD.md`, `.github/workflows/deploy-api-ts.yaml`, and `.github/workflows/deploy-worker-go.yaml`. No Railway project configuration or Railway deployment workflow was found in the inspected tree.

This is a source-control configuration drift finding (F-BILL-016), not proof of the live hosting provider. The live Railway project/service inventory, environment variables, deploy SHA, domains, health checks, and staging isolation remain unverified. No GCP or Railway deployment was invoked.
