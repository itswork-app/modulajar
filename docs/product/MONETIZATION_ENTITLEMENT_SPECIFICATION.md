# ModulAjar — Monetization & Entitlement Specification

| Field | Value |
|---|---|
| Document ID | MA-BILL-001 |
| Version | 1.0-draft |
| Status | Draft — business model approved; commercial parameters pending |
| Product | ModulAjar — AI Teacher OS Indonesia |
| Repository | `itswork-app/modulajar` |
| Owner | Product Owner |
| Effective date | 2026-12-18 |
| Related baseline | `docs/product/PRODUCT_DEFINITION_REQUIREMENTS_BASELINE.md` |
| Classification | Internal product, billing, and engineering specification |

> **Decision boundary:** The Product Owner has approved the Hybrid Subscription + PAYG business model. This approval does not approve any price, plan quota, PAYG rate, credit conversion, tax treatment, expiry period, or institutional package. Those parameters remain TBD until unit economics and customer validation are complete.

## 1. Purpose

This specification defines the intended commercial and technical behavior for subscriptions, included AI usage, additional PAYG usage, entitlements, metering, reservations, settlement, payment, refunds, and reconciliation.

It is the product-level contract for future billing UI, API, database, worker, payment integration, and verification work. It does not assert that current repository code already implements these behaviors.

## 2. Approved business model

### 2.1 Model

**Hybrid Subscription + PAYG**

1. A subscription grants access to a defined set of platform features for a billing period.
2. A subscription includes a defined amount of AI usage for that period.
3. Additional AI usage may be purchased separately through PAYG when the included allowance is insufficient.
4. Subscription feature access and AI usage allowance are separate entitlements.
5. A subscription does not imply unlimited AI usage.
6. PAYG purchases do not automatically grant subscription-only platform features.

### 2.2 Commercial parameters — TBD

| Parameter | Status |
|---|---|
| Plan names and number of paid tiers | TBD |
| Monthly and annual subscription prices | TBD |
| Included AI usage per plan | TBD |
| PAYG pack sizes and prices | TBD |
| Internal usage-unit conversion and task weights | Engineering proposal required; final values TBD |
| Subscription renewal and grace-period policy | TBD |
| Included usage rollover | TBD |
| PAYG purchased-balance expiry | TBD |
| Refund and cancellation policy | TBD |
| Tax/invoice presentation | Legal/finance review required |
| Institutional plan and seat pricing | TBD |
| Free plan limits and trial policy | TBD |

No user-facing price or quota may be inferred from legacy static billing UI or historical credit-package documents.

## 3. Product principles

- **Transparent before execution:** users MUST see the expected usage cost before a billable AI task begins.
- **No double charge:** retries, webhook replays, duplicate requests, and worker redelivery MUST be idempotent.
- **No charge for failed work:** failed or cancelled tasks MUST release their reservation; only successfully completed and accepted billable work may be settled under the published policy.
- **Separate access from consumption:** feature entitlements MUST not be represented as a wallet balance.
- **Audit over mutable balances:** all grants, reservations, settlements, releases, expirations, and adjustments MUST be traceable.
- **No silent plan changes:** price, quota, included features, and PAYG conversion changes MUST be versioned and communicated.
- **Teacher-friendly language:** user-facing UI SHOULD express usage in understandable units, not raw provider tokens or model-specific cost.
- **Cost governance:** usage allowances and task prices MUST be designed with measured AI and infrastructure cost, not guesswork.

## 4. Entitlement model

The platform MUST distinguish at least these concepts:

### 4.1 Feature entitlement

Determines whether a workspace/user can access a product capability, such as:
- document types and template access;
- editor and document history capabilities;
- batch generation;
- advanced AI assistance;
- export options;
- institutional administration features.

Each entitlement MUST have a stable key, value/limit, scope, source, effective period, and policy version.

### 4.2 Included usage allowance

AI usage included with a subscription for a specific billing period. It is granted by a subscription entitlement and MUST be tracked separately from purchased PAYG usage.

### 4.3 PAYG purchased usage

Additional prepaid usage acquired by a successful payment or authorized voucher. It is not subscription access and MUST NOT unlock features by itself.

### 4.4 Usage event

An immutable record of an attempted, reserved, settled, released, or adjusted billable task. It MUST identify:
- workspace and actor;
- operation/document type;
- unique request/idempotency key;
- usage policy and price version;
- estimated and settled usage units;
- status and timestamps;
- related job and document/version identifiers where applicable;
- source allowance or PAYG grant used.

Sensitive prompt/document content MUST NOT be copied into billing metadata unless strictly necessary and approved.

## 5. Usage units and task pricing

### 5.1 Abstraction

The user-facing product SHOULD use an internal normalized unit (working name: **ModulAjar Usage Unit / MUU**) to meter AI work independently of any single provider's token format.

MUU is a product metering abstraction, not a claim that one unit equals a fixed number of tokens or a fixed monetary cost.

### 5.2 Task cost profile

Each billable operation MUST map to a versioned cost profile, including:
- operation identifier and document type;
- estimated MUU before execution;
- maximum allowed MUU or a bounded usage policy;
- actual measured usage inputs where available;
- pricing-policy version;
- provider/model execution metadata for internal cost accounting;
- fallback/retry behavior.

Potential operations include full document generation, batch item generation, section rewrite, AI review, and topic planning. Exact operation list and weights are TBD.

### 5.3 Price presentation

Before a billable task, UI MUST show:
- estimated usage units;
- which allowance will be consumed (included subscription allowance or PAYG);
- remaining balance/allowance after the estimated task;
- whether user confirmation is required.

If actual usage can exceed the estimate, the system MUST enforce a published maximum or request confirmation before exceeding it. Silent unlimited overrun is prohibited.

## 6. Consumption and reservation policy

### 6.1 Proposed consumption priority

The recommended default is:
1. Consume current-period subscription allowance first.
2. Consume PAYG purchased usage for the remainder.
3. If neither source can cover the approved task, block execution and present a purchase/plan option.

This priority is a proposed policy for Product Owner confirmation before implementation. It MUST be applied consistently across single and batch generation.

### 6.2 Reservation lifecycle

A billable task MUST use a reservation/settlement lifecycle:

1. **Quote:** calculate estimated usage from a versioned policy.
2. **Authorize:** verify feature entitlement, sufficient allowance, and task limits.
3. **Reserve:** atomically reserve the maximum/approved estimated amount against the appropriate usage grants.
4. **Execute:** run the asynchronous generation job.
5. **Settle:** on successful completion, settle the actual charge according to the policy and release unused reservation.
6. **Release:** on terminal failure or cancellation before billable completion, release the reservation.
7. **Reconcile:** detect and resolve orphaned reservations and inconsistent job/ledger states.

Reservation MUST be atomic and concurrency-safe. A user must not spend the same allowance twice through parallel requests.

### 6.3 Failure and retry

- A retry of the same logical operation MUST use a stable idempotency identity or an explicitly new user-authorized operation.
- Infrastructure/provider failure MUST NOT create a permanent usage charge.
- If a task succeeds but the response is lost, replay MUST return the recorded result/settlement rather than execute and charge again.
- Partial batch success MUST settle only successful items; failed items MUST release their reservations.
- Regeneration initiated by the teacher is a new operation and may be billable, but the UI MUST disclose the cost before confirmation.

## 7. Subscription lifecycle

The subscription state model MUST distinguish at least:
- pending activation;
- active;
- renewal pending/processing;
- past due or payment issue;
- grace period, if adopted;
- cancelled (access through paid-through date, if policy permits);
- expired;
- suspended/refunded, where applicable.

The following business rules are TBD and must be explicitly approved:
- renewal cadence and retry schedule;
- grace-period duration and restricted capabilities;
- whether cancellation takes effect immediately or at period end;
- treatment of included usage after cancellation;
- plan upgrades/downgrades and proration;
- failed renewal behavior;
- refund effects on entitlements and usage already consumed.

The system MUST use server-side subscription state and verified payment events as authority. Client-side success redirects MUST NOT activate entitlements.

## 8. PAYG purchase lifecycle

A PAYG purchase MUST:
1. present a clear pack size, price, applicable tax/fees, and usage expiry policy;
2. create a payment intent/receipt in pending state;
3. redirect to the payment provider when appropriate;
4. verify the provider webhook using the approved authentication mechanism;
5. deduplicate provider events;
6. confirm the receipt and grant purchased usage atomically;
7. show the confirmed purchase in transaction history.

A browser return URL or client callback MUST NOT be treated as proof of payment.

PAYG purchase packs, minimum/maximum purchase, expiry, refund, and voucher equivalence remain TBD.

## 9. Ledger and accounting architecture

### 9.1 Existing repository baseline

Legacy repository documentation describes:
- append-only `wallet_ledger` with credit/debit entries;
- derived balance;
- workspace-scoped idempotency;
- Xendit invoice receipts and webhook events;
- voucher redemption;
- generation debits.

These are useful existing design artifacts but do not yet prove that the system supports subscription grants, expiry, reservations, separate allowance buckets, or the settlement semantics defined here. The current schema and code MUST be audited before deciding whether to extend or replace any component.

### 9.2 Required logical records

The implementation MUST support the equivalent of:
- **Subscription:** plan, workspace, status, billing period, provider references, policy version.
- **EntitlementGrant:** source, entitlement key, granted amount/value, available amount, validity window, scope, and version.
- **UsageReservation:** operation, idempotency key, reserved units, source grants, and state.
- **UsageEvent:** quote, settlement, release, or adjustment record.
- **PaymentReceipt:** provider, amount/currency, status, invoice/checkout reference, and reconciliation state.
- **PaymentEvent:** provider event identity, verification result, payload hash, processing status.
- **LedgerEntry:** immutable monetary or usage accounting entry.
- **PricingPolicy:** versioned task weights, pack conversion, and effective dates.

These are logical requirements, not an instruction to create these exact tables or execute a migration.

### 9.3 Accounting invariants

- No balance or entitlement may be created from an unverified payment.
- Every payment grant MUST reference one confirmed receipt.
- Every settlement MUST reference one reservation and one logical task.
- The same provider event, payment receipt, reservation, or task MUST NOT be applied twice.
- Entitlement balances MUST be explainable from immutable grants, reservations, settlements, expirations, and adjustments.
- Manual adjustments MUST record actor, reason, approval, and reference.
- Monetary accounting and AI usage accounting MUST remain distinguishable even if they share infrastructure.
- Refunds MUST create compensating records; historical entries MUST NOT be deleted or rewritten.

## 10. Workspace and authorization

For the pilot, billing and entitlements SHOULD be workspace-scoped, consistent with the current workspace-oriented product model. The exact personal-versus-institution workspace mapping remains an open dependency.

- A user MUST only view and consume entitlements for an authorized workspace.
- A workspace MUST not transfer subscription or PAYG value to another workspace unless an explicit transfer policy is approved.
- Institutional pooling and per-seat allocation are not approved for launch.
- Admin/support adjustment privileges MUST be restricted and audited.
- Workspace membership changes MUST not expose billing data to unauthorized members.

## 11. API and UX contract

The API design SHOULD expose equivalent operations for:
- reading current plan and feature entitlements;
- reading included usage and PAYG availability separately;
- obtaining a usage quote;
- authorizing/reserving a task;
- settling/releasing a task internally;
- creating a subscription or PAYG checkout intent;
- retrieving payment and usage transaction history;
- processing verified provider events.

Exact routes and schemas belong in the canonical OpenAPI contract and MUST be versioned there.

The UI MUST:
- distinguish subscription access from AI usage allowance;
- display included usage and purchased PAYG usage separately;
- show renewal/paid-through status;
- show estimated task cost before execution;
- explain insufficient allowance without blocking unrelated non-AI features;
- show payment pending, confirmed, failed, and refunded states accurately;
- provide a transaction/usage history with human-readable operation labels.

## 12. Security, reliability, and privacy requirements

- Payment webhooks MUST be authenticated and idempotent.
- All billing endpoints MUST enforce workspace authorization server-side.
- Reservation and settlement operations MUST be transactional and concurrency-safe.
- Billing data MUST be protected from unauthorized modification.
- Provider secrets and webhook credentials MUST never be exposed to the client.
- Logs MUST include correlation identifiers but MUST NOT expose secrets, full prompts, or document contents.
- Reconciliation jobs MUST detect pending receipts, duplicate events, orphaned reservations, negative/overdrawn grants, and job/settlement mismatches.
- Billing correctness MUST be tested under concurrency, retry, timeout, partial batch failure, webhook replay, and process restart.
- Monetary and usage records MUST be retained according to an approved legal/accounting retention policy.

## 13. Minimum verification scenarios

| ID | Scenario | Expected result |
|---|---|---|
| BILL-T-001 | New active subscription | Correct feature grants and included allowance become available once |
| BILL-T-002 | Duplicate subscription webhook | No duplicate subscription grant |
| BILL-T-003 | PAYG payment confirmed | Purchased usage granted once after verified webhook |
| BILL-T-004 | Client return without verified webhook | No entitlement granted |
| BILL-T-005 | Quote with sufficient included allowance | Correct estimate and source are shown |
| BILL-T-006 | Included allowance exhausted, PAYG available | Approved remainder reserved from PAYG |
| BILL-T-007 | Both allowances insufficient | Task blocked before execution |
| BILL-T-008 | Concurrent requests | No overspend or double reservation |
| BILL-T-009 | Successful task | Actual usage settled once; unused reservation released |
| BILL-T-010 | Provider failure | Reservation released; no permanent usage debit |
| BILL-T-011 | Duplicate job delivery | No duplicate execution charge |
| BILL-T-012 | Partial batch failure | Successful items settled; failed items released |
| BILL-T-013 | Subscription renewal failure | State follows approved grace/suspension policy |
| BILL-T-014 | Cancellation | Access and usage follow approved paid-through policy |
| BILL-T-015 | Refund | Compensating entries and entitlement adjustment are traceable |
| BILL-T-016 | Cross-workspace access attempt | Denied and audited |
| BILL-T-017 | Manual adjustment | Actor, reason, approval, and ledger reference required |
| BILL-T-018 | Reconciliation after worker crash | Orphaned reservations and inconsistent states detected/recovered |

## 14. Rollout plan

### Phase 0 — Commercial and technical discovery
- Approve package structure, prices, included allowance, PAYG packs, expiry, renewal, cancellation, and refund policy.
- Calculate cost per operation from observed provider and infrastructure usage.
- Audit current wallet schema, API, Xendit callbacks, voucher flow, generation debit, and UI.
- Produce a gap analysis and migration/no-migration recommendation.

### Phase 1 — Entitlement foundation
- Implement versioned plan/feature entitlement resolution.
- Implement period-based included allowance grants.
- Preserve workspace authorization and auditability.
- Add usage quote and transaction history contracts.

### Phase 2 — Safe metering
- Implement reservation, settlement, release, and reconciliation.
- Integrate generation jobs with idempotent billing lifecycle.
- Verify failure, retry, concurrency, and partial batch behavior.

### Phase 3 — Subscription and PAYG rails
- Integrate subscription checkout/renewal lifecycle with verified payment events.
- Integrate PAYG checkout and grant lifecycle.
- Reconcile refunds, cancellations, and payment disputes.

### Phase 4 — Controlled pilot
- Enable billing for a limited cohort only after financial, security, and reliability acceptance.
- Monitor conversion, cost per successful document, gross margin, failed payment rate, and support issues.
- Do not enable institution-wide pooled billing until its workspace/seat model is approved.

## 15. Unit economics gate

Before publishing prices, the Product Owner and engineering MUST review a cost model including:
- provider input/output cost by task and model;
- retry/fallback cost;
- PDF/rendering and object storage cost;
- database, queue, and worker cost allocation;
- payment gateway fees and tax treatment;
- support/refund/fraud allowance;
- expected usage distribution and margin under heavy users.

Subscription quotas MUST be set so the expected and stress-case cost profile is commercially sustainable. PAYG pricing MUST account for actual variable cost and a defined gross-margin target. The numeric target and prices are TBD; no margin is asserted here.

## 16. Open decisions

| ID | Decision | Status |
|---|---|---|
| OD-BILL-01 | Paid plan count, names, and feature matrix | TBD |
| OD-BILL-02 | Subscription prices and billing cadence | TBD |
| OD-BILL-03 | Included monthly MUU per plan | TBD |
| OD-BILL-04 | PAYG pack sizes and prices | TBD |
| OD-BILL-05 | MUU weights by AI operation/document type | TBD |
| OD-BILL-06 | Included allowance consumption priority versus PAYG | Proposed: included first; approval pending |
| OD-BILL-07 | Subscription renewal, grace, cancellation, and proration | TBD |
| OD-BILL-08 | Rollover and expiry for included and PAYG usage | TBD |
| OD-BILL-09 | Refund and chargeback handling | TBD |
| OD-BILL-10 | Free plan and trial limits | TBD |
| OD-BILL-11 | School plan, seats, and pooled allowance | TBD |
| OD-BILL-12 | Tax, invoice, and accounting requirements | Review required |
| OD-BILL-13 | Cost and gross-margin targets | TBD |

## 17. Approval and change control

| Role | Decision | Date |
|---|---|---|
| Product Owner | Hybrid Subscription + PAYG model approved | 2026-12-18 |
| Product Owner | Numeric commercial parameters | Pending |
| Engineering | Architecture and implementation feasibility | Pending |
| Security/Operations | Billing security and operational controls | Pending |
| Finance/Legal | Tax, refund, and accounting treatment | Pending |

Changes to prices, allowances, task weights, expiry, or subscription lifecycle MUST be versioned and recorded. Existing customers MUST remain associated with the policy version applicable to their purchase/renewal unless a communicated and approved migration policy says otherwise.

**Current status:** Business model approved; detailed commercial parameters and implementation remain pending. No production billing activation is authorized by this document.
