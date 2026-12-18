# Billing Remediation Specification — ModulAjar

| Field | Value |
|---|---|
| Document ID | MA-BILL-002 |
| Version | 1.0-draft |
| Status | Engineering review required; not implementation authorization |
| Owner | Product / Engineering |
| Related specification | [MA-BILL-001 — Monetization & Entitlement Specification](https://github.com/itswork-app/modulajar/blob/docs/product-definition-requirements-baseline/docs/product/MONETIZATION_ENTITLEMENT_SPECIFICATION.md) (separate Draft PR #115; dependency not merged into `main`) |
| Technical decisions | [MA-ADR-BILL-001 — Billing Architecture Decision Records](./BILLING_ARCHITECTURE_DECISIONS.md) (proposed; review pending) |
| Source traceability | [MA-BILL-003 — Billing Source-to-Requirement Traceability Matrix](./BILLING_SOURCE_REQUIREMENT_TRACEABILITY.md) (source inspection baseline; not test evidence) |
| Readiness audit | [MA-BILL-004 — Billing Implementation Readiness Audit](./BILLING_IMPLEMENTATION_READINESS_AUDIT.md) (**NOT READY FOR IMPLEMENTATION**) |
| Writer inventory | [MA-BILL-005 — Billing Writer Inventory and Schema Reconciliation](./BILLING_WRITER_INVENTORY_SCHEMA_RECONCILIATION.md) (staging schema not yet verified) |
| Supersedes | None; identifies legacy contract conflicts requiring controlled updates |
| Classification | Internal engineering specification |

## 1. Purpose

This specification converts the read-only billing implementation audit into testable remediation requirements for the approved **Hybrid Subscription + PAYG** business model.

It defines safety properties, target transaction boundaries, recovery behavior, verification scenarios, release gates, and traceability. It is not a database migration plan, a production activation approval, or evidence that any requirement has already been implemented.

### 1.1 Scope

In scope:

- Workspace wallet / legacy credit ledger concurrency and idempotency.
- Subscription feature entitlements and periodic included usage grants.
- Separately purchased PAYG usage grants.
- Usage quote, authorization, reservation, execution, settlement, release, and reconciliation.
- Generation job creation and queue delivery.
- Xendit invoice, webhook authentication, payment verification, and payment reconciliation.
- AI provider-attempt usage/cost evidence, including fallback and retries.
- Refund, expiry, cancellation, and operational recovery semantics.
- Automated verification and auditable release gates.

Out of scope for this specification:

- Final subscription prices, quota quantities, PAYG pack sizes, and monetary conversion rates.
- School / institution seat pricing and multi-seat policy.
- A complete tax, invoicing, or accounting compliance design.
- Provider selection or model routing policy beyond capturing actual provider attempts.
- Immediate removal of the legacy wallet or historical ledger entries.
- Production payment activation.

## 2. Normative language and design principles

The terms **MUST**, **MUST NOT**, **SHOULD**, and **MAY** express requirement strength.

1. Evidence over claims: a behavior is accepted only when source, database constraints, automated tests, and operational evidence support it.
2. PostgreSQL remains the billing system of record.
3. Financial and usage records are append-only; corrections use compensating records, not destructive edits.
4. Feature entitlements, included subscription usage, and purchased PAYG usage are separate concepts and balances.
5. Money and normalized AI usage units MUST never be conflated.
6. Every externally triggered side effect MUST be idempotent and recoverable.
7. Authorization MUST be workspace-scoped and deny by default.
8. No billing implementation is production-ready solely because unit tests pass.

## 3. Audit baseline and known discrepancies

The following observations were made from source inspection on the repository `main` branch. They are audit findings, not a claim that every runtime deployment uses this exact revision.

| ID | Observed area | Evidence | Risk |
|---|---|---|---|
| AUD-01 | Wallet debit | `apps/api-ts/src/lib/wallet.ts`; debit balance check does not establish an explicit per-workspace serialization guarantee in the inspected implementation | Concurrent distinct debits may overspend |
| AUD-02 | Generation transaction | `apps/api-ts/src/routes/generate.ts`; debit and generation job insert are separate operations | Debit without a durable job |
| AUD-03 | Xendit webhook | `apps/api-ts/src/routes/billing.ts`; event insert precedes business transaction; duplicate event short-circuits | Event can remain processing while retries are acknowledged |
| AUD-04 | Payment validation | Xendit callback path reads invoice ID, external ID, and status; inspected path does not compare paid amount/currency with expected receipt | Wrong or mismatched payment may be credited |
| AUD-05 | Subscription upgrade | Upgrade receipt path credits wallet and derives plan lookup from `base_credits` | Subscription and purchased usage are conflated |
| AUD-06 | AI usage evidence | `apps/core-go/adapters/ai/*.go`, `apps/core-go/worker/worker.go` | Successful response usage is recorded, but every provider attempt and its cost are not independently reconciled |
| AUD-07 | Worker retry | `apps/core-go/worker/handler.go` | Terminal failure compensation/refund lifecycle is not demonstrated by inspected code |
| AUD-08 | Legacy canonical contract | `docs/canon/04-billing-contract.md` describes older wallet-only semantics and a different generation route | Documentation can mislead implementation and reviewers |

The audit did not execute the full test suite or inspect live production database state. Each finding MUST be revalidated against the target commit and current schema before implementation.

## 4. Target logical model

These are logical records and responsibilities, not prescribed physical table names or approved migrations.

### 4.1 Subscription and entitlement

- **Subscription**: workspace, plan, provider/customer references, lifecycle state, billing period, renewal and cancellation timestamps.
- **EntitlementGrant**: immutable grant of a feature or capability, with source subscription, validity interval, policy version, and revocation/expiry reason.
- Subscription payment MUST activate the subscription and its entitlements only after verified payment or a separately approved trial/grace policy.
- Subscription payment MUST NOT automatically create PAYG balance unless the commercial plan explicitly includes a distinct usage allowance grant.

### 4.2 Included usage and PAYG

- **UsageGrant**: a grant of normalized usage units, tagged as `subscription_included` or `payg_purchased`, with workspace, amount, remaining amount (derived or safely materialized), validity window, source reference, and policy version.
- Subscription-included grants MUST be period-scoped and expire according to an approved policy.
- PAYG grants MUST follow a separately approved expiry/refund policy. Do not silently expire paid usage.
- Each grant MUST be consumed through immutable reservation and settlement records.
- The consumption order is **not yet approved**. The proposed policy “subscription included first, then PAYG” remains pending Product Owner approval and must be represented as a versioned policy rather than hard-coded behavior.

### 4.3 Usage lifecycle

A generation request MUST follow:

`quote → authorize → reserve → enqueue → execute → settle | release → reconcile`

- **Quote**: resolve task cost profile, model/provider policy, estimated usage units, and price-policy version.
- **Authorize**: verify workspace access, feature entitlement, grant availability, limits, and policy.
- **Reserve**: hold units so concurrent jobs cannot spend the same available balance.
- **Enqueue**: persist the job and an outbox event in the same database transaction as reservation.
- **Execute**: worker claims the job with a lease/fencing token and records each provider attempt.
- **Settle**: consume the authorized amount or the measured amount under the approved settlement rule; record any adjustment.
- **Release**: release unused reservation after cancellation, definitive failure, or no-execution outcome.
- **Reconcile**: verify reservation, actual usage, grant consumption, and provider cost agree.

A job MUST NOT execute without a valid reservation. A retry of the same logical job MUST NOT create a second charge unless the user explicitly creates a new billable attempt under a disclosed policy.

### 4.4 AI provider attempt and cost evidence

Each provider call attempt MUST persist an immutable record containing, where available:

- Workspace, job, task, and attempt identifiers.
- Provider, exact model identifier, model/API version when available.
- Started/completed timestamps and outcome.
- Input, output, cached, reasoning, and other billable token dimensions when returned by the provider.
- Provider request/response identifiers and finish/stop reason where available.
- Prompt and output hashes; do not store raw sensitive prompts by default.
- Pricing catalog version, currency, rate dimensions, calculated cost, and calculation timestamp.
- Whether the attempt was primary, fallback, retry, timeout, or partial/unknown outcome.

If a request times out after provider acceptance is possible, its cost state MUST be `unknown_pending_reconciliation`, not assumed zero. Provider fallback MUST preserve the cost evidence of all attempts, including failed/partial calls.

Provider price data MUST be versioned and time-effective. Historical cost MUST be reproducible from the recorded pricing version. Usage units (MUU working name) are an internal normalized product unit, not a claim about provider tokens or fixed currency value.

### 4.5 Payment and ledger records

- **PaymentReceipt**: immutable expected amount, currency, external reference, workspace, purpose, provider invoice reference, and lifecycle state.
- **PaymentEvent**: provider-scoped event identity, payload hash, receipt/invoice reference, processing state, attempts, timestamps, and last error.
- **LedgerEntry**: append-only monetary or legacy-credit movement with a unique idempotency reference and source record.
- **PaymentReconciliation**: evidence matching invoice, verified provider payment, receipt, and resulting entitlement/usage grant.
- Subscription revenue MUST be recorded as subscription payment and grant entitlement; PAYG purchases MUST create PAYG usage grants. They MUST NOT share ambiguous `amount` fields whose units change by payment method.

All monetary amounts MUST use integer minor units with explicit ISO currency code. For IDR, the currency scale must be explicitly defined in the payment contract; do not assume a wallet credit count is an IDR amount.

## 5. Transaction and concurrency requirements

### BILL-TRX-001 — Atomic authorization and reservation

The system MUST prevent concurrent requests from reserving or consuming more units than a workspace has available.

Engineering MUST select and document one concurrency-control strategy, such as row-level locking on a workspace billing account/grant set or a carefully proven serializable/advisory-lock strategy. A CTE alone MUST NOT be treated as proof of concurrency safety without isolation analysis and a stress test.

**Acceptance:** With available balance N and concurrent requests whose total reservation exceeds N, committed reservations MUST NOT exceed N; all rejected requests MUST leave no partial reservation.

### BILL-TRX-002 — Atomic job creation

Reservation, generation job creation, and outbox event creation MUST commit or roll back together.

**Acceptance:** Injected failures at each write step MUST result in either all durable records existing or none; no user usage is consumed for a job that was not durably accepted.

### BILL-TRX-003 — Idempotency scope

Idempotency keys MUST be scoped to workspace and operation type, bound to a canonical request hash, and retained for the documented replay window. Reuse of a key with a different request body MUST return a conflict and create a security/audit event.

### BILL-TRX-004 — Worker lease and retries

Worker claims MUST be atomic and include lease expiry plus fencing/attempt identity. A stale worker MUST NOT settle a job after a newer worker has acquired it. Terminal failure MUST trigger exactly one release/compensation transition.

### BILL-TRX-005 — Append-only corrections

No settled ledger, grant, usage event, or provider-attempt record may be overwritten to conceal a previous state. Corrections MUST be represented as compensating entries linked to the original record.

## 6. Xendit payment requirements

### BILL-PAY-001 — Invoice intent

Before calling Xendit, persist a pending payment intent with:
- Unique external reference generated by ModulAjar.
- Workspace and purpose (`subscription` or `payg_purchase`).
- Expected amount in integer minor units and currency.
- Immutable product/plan/pack and pricing-policy version.
- Request idempotency key.

Persist provider invoice ID and invoice URL only after a successful provider response. Failed invoice creation MUST leave a recoverable intent state and MUST NOT grant entitlements or usage.

### BILL-PAY-002 — Callback authentication

Webhook callback authentication MUST use the provider-supported secret mechanism and constant-time comparison. Missing or invalid credentials MUST be rejected and logged without exposing secrets.

### BILL-PAY-003 — Provider-side verification

Before crediting or activating anything, the backend MUST verify the payment against authoritative provider data using the provider invoice/payment identifier and documented Xendit API semantics. It MUST validate:
- Provider invoice/payment identity maps to the expected pending receipt.
- External reference matches exactly.
- Paid status is a supported final-success state.
- Amount and currency match expected values.
- Payment is not already refunded, voided, expired, or otherwise invalid for fulfillment.
- Workspace and purchase purpose match the persisted intent.

If the provider API returns fields with different semantics for invoice amount versus paid amount, document and test the exact mapping. Never infer a match from status alone.

### BILL-PAY-004 — Durable event processing

Webhook event receipt and fulfillment MUST support crash recovery. A duplicate callback for an already fulfilled receipt may return success. A duplicate callback for an event still processing or failed MUST NOT be discarded as successfully fulfilled.

Event states MUST include at minimum `received`, `processing`, `processed`, `retryable_failed`, and `terminal_failed`, with attempt count, timestamps, and error classification. Use a transactional inbox pattern or equivalent. A recovery worker/operator action MUST be able to reprocess retryable events safely.

### BILL-PAY-005 — Exactly-once business effect

The system MUST provide at-least-once event delivery handling with exactly-once business effects through database transactions and idempotency constraints. Receipt fulfillment, grant creation, ledger entry (where applicable), reconciliation record, and event completion MUST be atomic.

### BILL-PAY-006 — Mismatched or late payment

Amount/currency mismatch MUST quarantine the payment for manual reconciliation and MUST NOT fulfill the purchase. Late payment after cancellation/expiry MUST follow a documented refund or manual-review policy; it MUST NOT silently create unexpected usage grants.

### BILL-PAY-007 — Secret and payload handling

Secrets MUST be stored only in managed secret configuration, never committed or logged. Store a cryptographic payload hash and only the minimum callback metadata needed for audit. Define retention and access controls for payment data.

## 7. Subscription lifecycle requirements

### BILL-SUB-001

Subscription state transitions MUST be explicit and validated: pending, trialing (if approved), active, past_due, grace_period (if approved), canceled, expired, and suspended where applicable.

### BILL-SUB-002

Subscription entitlements MUST be derived from the active plan/version and effective period, with immutable grant records. Updating a plan MUST not rewrite historical entitlements.

### BILL-SUB-003

Renewal MUST create a distinct billing period and grant reference. Duplicate renewal callbacks MUST NOT create duplicate grants.

### BILL-SUB-004

Cancellation and non-payment behavior MUST be defined before implementation: feature access, remaining included usage, grace period, renewal retry, and customer notification. No default policy is approved by this document.

### BILL-SUB-005

A subscription upgrade MUST reference a stable plan/version and payment intent ID. It MUST NOT discover a plan by matching a credit amount or infer subscription identity from wallet credits.

## 8. PAYG requirements

### BILL-PAYG-001

A PAYG purchase MUST create a distinct usage grant after verified payment. It MUST NOT activate subscription-only features.

### BILL-PAYG-002

The grant MUST identify purchased pack, normalized units, expiry policy, source receipt, and pricing-policy version.

### BILL-PAYG-003

Partial usage MUST be settled from reservations. Unused reserved units MUST be released on completion or definitive failure.

### BILL-PAYG-004

A refund or chargeback MUST create an auditable compensating event. If purchased units have already been consumed, the system MUST apply a documented negative-balance, collection, or manual-review policy; it MUST NOT silently delete consumption history.

## 9. Security, tenancy, and privacy

- Every API, worker, database query, outbox event, usage reservation, grant, receipt, and reconciliation operation MUST be scoped to the authenticated workspace.
- Client-supplied workspace IDs, prices, grant amounts, plan IDs, and usage costs MUST NOT be trusted without server-side authorization and catalog resolution.
- Provider callbacks MUST never select workspace or purchase purpose solely from untrusted callback fields; resolve them through the persisted external reference.
- All state-changing operations MUST enforce authorization server-side.
- Secrets and payment credentials MUST be redacted from logs and error responses.
- Rate limits and abuse controls MUST cover invoice creation, voucher redemption, generation authorization, and webhook endpoints.
- Audit logs MUST record actor/service identity, workspace, action, correlation ID, source record, result, and timestamp without storing unnecessary personal data.
- Retention, deletion, and access policies for billing metadata and AI prompt hashes MUST be documented.

## 10. API and user experience contract

The API MUST expose distinct concepts rather than a single ambiguous wallet balance:

- Subscription plan and entitlement status.
- Included usage remaining for the current period.
- PAYG usage remaining and applicable expiry.
- Pending reservations / in-progress usage where relevant.
- Recent usage and payment history.
- A clear insufficient-entitlement versus insufficient-usage response.

Before starting a billable operation, the user interface SHOULD show the estimated usage charge and whether it will draw from included subscription usage or PAYG, once the consumption order is approved.

The API MUST return stable error codes for:
- `FEATURE_NOT_ENTITLED`
- `INSUFFICIENT_USAGE`
- `QUOTE_EXPIRED`
- `IDEMPOTENCY_CONFLICT`
- `PAYMENT_PENDING`
- `PAYMENT_REQUIRES_REVIEW`
- `USAGE_RESERVATION_CONFLICT`

Do not expose provider secrets, raw callback payloads, internal cost rates, or cross-workspace identifiers.

## 11. Verification plan

All tests below are required before production billing activation. Test names are proposed identifiers, not claims of existing tests.

| Test ID | Scenario | Required result |
|---|---|---|
| BILL-T-001 | Two concurrent distinct reservations compete for insufficient balance | No overspend; one or more rejected atomically |
| BILL-T-002 | Same idempotency key and same request submitted repeatedly | One logical job and one reservation |
| BILL-T-003 | Same idempotency key reused with different request hash | Conflict; no additional reservation |
| BILL-T-004 | Fail after reservation write but before job insert | Transaction rolls back all writes |
| BILL-T-005 | Fail after job insert but before outbox insert | Transaction rolls back all writes |
| BILL-T-006 | Outbox delivery repeated | Worker receives one logical job effect |
| BILL-T-007 | Worker lease expires and stale worker returns late | Stale worker cannot settle |
| BILL-T-008 | Retryable worker failure | Reservation remains/reopens only under bounded retry policy |
| BILL-T-009 | Terminal worker failure | Exactly one release/compensation |
| BILL-T-010 | Xendit callback invalid token | 401/403; no event fulfillment |
| BILL-T-011 | Correct token, wrong external reference | No grant; quarantined/rejected event |
| BILL-T-012 | Correct invoice ID, wrong amount or currency | No grant; reconciliation required |
| BILL-T-013 | Duplicate callback after successful fulfillment | 2xx idempotent response; no duplicate grant |
| BILL-T-014 | Crash after event receipt before fulfillment | Recovery processes event safely |
| BILL-T-015 | Crash during fulfillment transaction | All fulfillment writes commit or roll back together |
| BILL-T-016 | Late payment after cancellation/expiry | Documented review/refund path; no silent grant |
| BILL-T-017 | Duplicate subscription renewal event | One period grant and one entitlement effect |
| BILL-T-018 | PAYG payment success | PAYG grant only; no subscription feature activation |
| BILL-T-019 | Subscription payment success | Entitlement and included grant only as defined by plan |
| BILL-T-020 | Included quota exhausted | Approved policy determines PAYG fallback or rejection |
| BILL-T-021 | AI primary provider fails after billable acceptance, fallback succeeds | Both attempts retained and costs reconciled |
| BILL-T-022 | AI request times out with unknown provider outcome | Marked unknown pending reconciliation; not assumed free |
| BILL-T-023 | AI retry succeeds after previous billable attempt | Every attempt cost retained; user settlement follows policy |
| BILL-T-024 | Pricing catalog changes after historical usage | Historical cost reproducible with original policy version |
| BILL-T-025 | Cross-workspace receipt, grant, or job access | Denied; no data leakage or mutation |
| BILL-T-026 | Duplicate refund/chargeback event | One compensating effect |
| BILL-T-027 | Database deadlock/serialization retry | Bounded retry; no duplicate business effect |
| BILL-T-028 | Reconciliation finds provider/ledger mismatch | Alert and actionable discrepancy; no silent auto-correction |

### 11.1 Test evidence

For each test, retain:
- Test source and deterministic fixture.
- Database isolation/constraint assumptions.
- CI run URL and commit SHA.
- Expected and actual results.
- Relevant logs/trace IDs with secrets and personal data redacted.

Unit tests alone are insufficient for concurrency, webhook crash recovery, and database transaction guarantees. Those scenarios require integration tests against PostgreSQL with controlled parallelism and fault injection.

## 12. Observability and operations

Required metrics (names are illustrative and MUST use bounded-cardinality labels):

- Reservation attempts, successes, conflicts, and failures.
- Reserved, settled, and released usage units by grant type.
- Webhook received, duplicate, retryable failure, terminal failure, and processing latency.
- Payment-to-fulfillment latency and reconciliation discrepancy count/value.
- Generation jobs accepted, retried, terminally failed, and compensated.
- AI provider attempts, latency, token dimensions, unknown outcomes, and calculated cost.
- Billing transaction deadlocks/serialization retries.

Required operational controls:
- Dashboard for pending/failed webhook events and stale reservations.
- Runbook for payment reconciliation and manual review.
- Safe replay command/workflow with audit trail.
- Alert thresholds and ownership for unprocessed events, stale reservations, unexplained ledger imbalance, and provider cost spikes.
- Backup/restore test that demonstrates billing ledger and event consistency.
- No manual database edits as a normal recovery mechanism.

## 13. Migration and rollout strategy

Migration MUST be additive and backward-compatible until reconciliation proves parity.

1. **Phase 0 — Revalidation:** pin target commit, inspect complete wallet/Xendit/generation code and schema, run existing tests, map all writers/readers and production data dependencies.
2. **Phase 1 — Safety foundation:** implement and test transaction serialization, atomic job/outbox creation, worker lease fencing, and recoverable webhook inbox before changing customer-facing billing.
3. **Phase 2 — Shadow accounting:** record new usage attempts, cost events, and proposed grants in shadow mode; do not debit or grant customer balances from the new system yet.
4. **Phase 3 — Reconciliation:** compare legacy wallet balances and transactions with new records; resolve discrepancies and obtain signed-off migration evidence.
5. **Phase 4 — Controlled staging:** enable subscription and PAYG in staging with Xendit sandbox, fault injection, and end-to-end tests.
6. **Phase 5 — Limited production pilot:** only after all release gates are approved, enable for a restricted cohort with rollback and customer support runbooks.
7. **Phase 6 — Legacy retirement:** only after measured parity and a separately approved deprecation plan.

Do not drop, rewrite, or reinterpret legacy ledger records. No migration, production configuration change, or billing activation is authorized by this document.

## 14. Architecture decision dependency

The proposed transaction, outbox, webhook inbox, usage reservation, provider-attempt, and worker-fencing decisions are documented in [MA-ADR-BILL-001](./BILLING_ARCHITECTURE_DECISIONS.md). Those ADRs remain proposed and require the reviews listed in that document. Implementation MUST NOT begin by treating proposed ADRs as approved decisions.

## 16. Release gates

| Gate | Requirement | Evidence required |
|---|---|---|
| G-BILL-01 | Product policy complete | Approved prices, quotas, grant expiry, consumption order, renewal/grace/cancellation/refund policies |
| G-BILL-02 | Architecture reviewed | ADR for transaction strategy, inbox/outbox, reservation/settlement, and legacy coexistence |
| G-BILL-03 | Security reviewed | Threat model, tenancy tests, webhook verification, secret/log review |
| G-BILL-04 | Accounting reviewed | Unit definitions, currency handling, immutable records, reconciliation and compensation |
| G-BILL-05 | Engineering verified | All required tests pass on identified commit; concurrency and failure-injection evidence |
| G-BILL-06 | Operations ready | Dashboards, alerts, runbooks, recovery rehearsal, backup/restore evidence |
| G-BILL-07 | Staging accepted | Xendit sandbox end-to-end and operational acceptance |
| G-BILL-08 | Production authorized | Explicit Product Owner and Engineering/Security/Ops approval; rollback plan approved |

**Production billing remains NO-GO until every applicable gate is closed.**

## 17. Standards and control traceability

This is an engineering control mapping, not a certification claim or a substitute for licensed standards text and formal conformity assessment.

| Requirement area | Reference framework | Intended evidence |
|---|---|---|
| Requirements, architecture, implementation, verification, release lifecycle | ISO/IEC/IEEE 12207 | Approved requirements, architecture decisions, verification records, change control, release evidence |
| Functional suitability, reliability, security, maintainability | ISO/IEC 25010 | Acceptance tests, reliability tests, security tests, maintainability review |
| Access control, secure operations, logging, supplier/provider dependencies, incident recovery | ISO/IEC 27001 and applicable Annex A controls | Risk treatment, access review, secret handling, event logs, incident and continuity runbooks |
| Application security verification | OWASP ASVS | Traceable verification requirements and test evidence for authentication, authorization, validation, logging, and data protection |
| Secure development practices | NIST SSDF | Threat modeling, code review, dependency/security checks, protected build/release evidence |
| Software supply-chain integrity | SLSA | Provenance and integrity evidence for build artifacts where applicable |
| Operational observability | OpenTelemetry | Correlated traces, metrics, and structured logs across API, worker, provider, and webhook flows |

The project MUST maintain a versioned standards register identifying the adopted edition, applicable controls, applicability rationale, and evidence owner. Exact clause/control identifiers MUST be verified against the adopted official editions before claiming traceability closure.

## 18. Open product and engineering decisions

| Decision ID | Question | Status |
|---|---|---|
| OD-BILL-14 | Consume included subscription quota before PAYG, or let users choose? | Pending Product Owner |
| OD-BILL-15 | Expiry policy for subscription included usage | Pending Product Owner |
| OD-BILL-16 | Expiry/refund policy for purchased PAYG usage | Pending Product Owner + Finance/Legal |
| OD-BILL-17 | Subscription renewal, grace, retry, cancellation, and suspension rules | Pending Product Owner |
| OD-BILL-18 | Refund/chargeback handling after some PAYG usage is consumed | Pending Product Owner + Finance/Legal |
| OD-BILL-19 | Whether unused reservation is released on user cancellation and the cutoff semantics | Pending Product Owner + Engineering |
| OD-BILL-20 | Usage quote validity and price/policy version lock duration | Pending Product Owner + Engineering |
| OD-BILL-21 | Exact Xendit invoice/payment API verification and callback field semantics | Engineering verification required |
| OD-BILL-22 | Workspace billing concurrency strategy and expected load | Engineering ADR required |
| OD-BILL-23 | Legacy credit-to-MUU coexistence or conversion policy | Pending; no conversion authorized |
| OD-BILL-24 | Accounting treatment, tax invoice, and refund requirements | Finance/Legal review required |

## 19. Approval record

| Role | Decision | Date |
|---|---|---|
| Product Owner | Approves this document as the remediation baseline only | Pending |
| Engineering | Architecture and implementation review | Pending |
| Security / Operations | Threat model and operational review | Pending |
| Finance / Legal | Payment, refund, tax, and accounting review | Pending |

The previously approved business model remains **Hybrid Subscription + PAYG**. Approval of that business model does not approve the technical design, prices, quotas, migrations, implementation, or production activation described here.
