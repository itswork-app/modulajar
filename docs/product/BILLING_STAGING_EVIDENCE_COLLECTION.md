# Staging Billing Evidence Collection Protocol

| Field | Value |
|---|---|
| Document ID | MA-BILL-006 |
| Version | 1.0-draft |
| Status | **AWAITING READ-ONLY STAGING EVIDENCE** |
| Related | MA-BILL-002 through MA-BILL-005 |
| Date | 2026-12-18 |

## 1. Purpose

MA-BILL-005 reconciles repository source and migration files, but it cannot establish the schema currently deployed in staging. This protocol collects the minimum evidence required to close P0-1 without changing data or exposing credentials.

**This is a read-only procedure.** Do not run migrations, updates, deletes, inserts, schema changes, or repair scripts during evidence collection.

## 2. Safety rules

- Use the staging database only, not production.
- Use a read-only database role where possible.
- Do not paste or upload `DATABASE_URL`, passwords, API keys, webhook secrets, private keys, or full environment dumps.
- Do not run `env`, `printenv`, `set -x`, or commands that print connection strings.
- Commands below read metadata only. They do not query user content, teacher records, student records, or payment PII.
- Store raw output in a restricted internal location. Share only the redacted command output requested below.

## 3. Pin the deployment baseline

Collect these values from the deployment control planes, not from assumptions in Git:

| Service | Required evidence |
|---|---|
| Console web | deployed Git commit SHA and environment name |
| TypeScript API | deployed Git commit SHA, service name, environment |
| Go worker | deployed Git commit SHA, service name, environment |
| Database | staging database name (not host/user/password), PostgreSQL server version |
| CI | latest workflow run commit SHA and result for the deployed candidate |

Do not include secret values or full environment variable listings.

## 4. Confirm migration ledger

Run from the repository checkout with the staging connection already available in the shell environment. Do not print the variable.

```bash
goose -dir migrations postgres "$DATABASE_URL" status
```

If the repository uses a different Goose driver/configuration wrapper, use the exact existing project command and record that command name. Do not guess or initialize a new migration ledger.

Read-only SQL cross-check:

```sql
SELECT version_id, is_applied, tstamp
FROM goose_db_version
ORDER BY version_id;
```

If `goose_db_version` does not exist, record the error and stop. Do not create it.

## 5. Capture schema metadata

Run the following SQL through a read-only session. It returns schema metadata only.

### 5.1 Database identity and version

```sql
SELECT current_database() AS database_name,
       current_user AS database_role,
       current_setting('server_version') AS postgres_version,
       current_schema() AS current_schema;
```

### 5.2 Billing table columns

```sql
SELECT table_schema, table_name, ordinal_position, column_name,
       data_type, udt_name, is_nullable, column_default,
       character_maximum_length, numeric_precision, numeric_scale
FROM information_schema.columns
WHERE table_schema = 'public'
  AND table_name IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'packages', 'bundles',
    'pricing_plans', 'workspaces', 'voucher_codes',
    'referrals'
  )
ORDER BY table_name, ordinal_position;
```

### 5.3 Constraints

```sql
SELECT ns.nspname AS schema_name,
       tbl.relname AS table_name,
       con.conname AS constraint_name,
       con.contype AS constraint_type,
       pg_get_constraintdef(con.oid) AS definition
FROM pg_constraint con
JOIN pg_class tbl ON tbl.oid = con.conrelid
JOIN pg_namespace ns ON ns.oid = tbl.relnamespace
WHERE ns.nspname = 'public'
  AND tbl.relname IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'pricing_plans', 'voucher_codes',
    'workspaces', 'referrals'
  )
ORDER BY tbl.relname, con.conname;
```

### 5.4 Indexes

```sql
SELECT schemaname, tablename, indexname, indexdef
FROM pg_indexes
WHERE schemaname = 'public'
  AND tablename IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'pricing_plans', 'voucher_codes',
    'workspaces', 'referrals'
  )
ORDER BY tablename, indexname;
```

### 5.5 Triggers and row-level security

```sql
SELECT event_object_schema, event_object_table, trigger_name,
       action_timing, event_manipulation, action_statement
FROM information_schema.triggers
WHERE event_object_schema = 'public'
  AND event_object_table IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'pricing_plans', 'voucher_codes',
    'workspaces', 'referrals'
  )
ORDER BY event_object_table, trigger_name;
```

```sql
SELECT schemaname, tablename, rowsecurity, forcerowsecurity
FROM pg_tables
WHERE schemaname = 'public'
  AND tablename IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'pricing_plans', 'voucher_codes',
    'workspaces', 'referrals'
  )
ORDER BY tablename;
```

### 5.6 Schema object existence

```sql
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_name IN (
    'wallet_ledger', 'receipts', 'payment_events',
    'generation_jobs', 'packages', 'bundles',
    'pricing_plans', 'workspaces', 'voucher_codes',
    'referrals'
  )
ORDER BY table_name;
```

## 6. Repository baseline comparison

Compare the collected output against the repository migration baseline:

- `001_initial_schema.sql`
- `003_wallet_ledger_hardening.sql`
- `004_queue_hardening.sql`
- `006_payment_events.sql`
- `020_payment_rail_vouchers.sql`
- `022_platform_admin_infrastructure.sql`
- `024_platform_advanced_infrastructure.sql`

Record:
- Missing or extra columns.
- Type, nullability, default, or precision differences.
- Missing or extra constraints and unique indexes.
- Triggers, RLS policies, and functions that mutate audited tables.
- Migration versions applied, pending, or absent.
- Whether migration history was manually altered or repaired.

Do not automatically repair drift. A schema mismatch must be reviewed and assigned a controlled remediation plan.

## 7. Required evidence package

Provide these redacted outputs:

1. Staging deployment SHAs for API, worker, and web.
2. Goose migration status output.
3. PostgreSQL version and database name (no host/user).
4. Results from sections 5.2–5.6.
5. Any migration errors or schema drift notes.

Do not provide:
- Connection strings or credentials.
- Provider dashboard exports containing personal/payment information.
- Raw production data.
- Full environment dumps.


## 9. Repository CI evidence (not staging evidence)

On 2026-12-18, GitHub Actions run [50240293136](https://github.com/itswork-app/modulajar/actions/runs/50240293136) for commit `a50590f051711339a9ec25c70a3783e62030d6cc` completed with conclusion `success`.

All seven jobs passed: `core-go`, `api-ts`, `migration-test`, `ops-web`, `console-web`, `worker-go`, and `web`.

The CI workflow's PostgreSQL service is ephemeral PostgreSQL 16. The `migration-test` job executes Goose `up`, `down`, and `up` again; `core-go` also migrates its ephemeral database and executes Go tests. This validates the checked-in migration chain in CI, not the staging database's applied migration ledger or live schema.

**P0-1 remains OPEN.** The GitHub connection available for this audit can read repository and Actions metadata, but does not provide Cloud Run control-plane or PostgreSQL staging-session access. No staging database was queried and no deployed service SHA was inferred from source configuration. Continue with sections 3–8 using an approved read-only staging/GCP access path.

## 8. Exit criteria for P0-1

P0-1 can be marked **CLOSED** only when:
- The deployed API and worker commit SHAs are pinned.
- The staging migration ledger is complete and understood.
- The live schema matches an approved baseline or every deviation is recorded.
- All triggers/RLS/functions affecting audited tables are accounted for.
- Every state writer is mapped to a service, commit, and database role.
- The evidence package is reviewed and signed off.

Until then, implementation readiness remains **NOT READY**.


## 10. Newly provisioned isolated staging project and migration result

A new Neon project was provisioned on 2026-12-18; it is not a branch or clone of production.

- Project: `modulajar-staging` — `cool-base-76323279`
- Region: `aws-ap-southeast-1`; PostgreSQL `17.12`
- Branch: `staging` — `br-divine-morning-bi3uofkg`
- Database: `modulajar`; branch state: `ready`
- Migration source: repository `main` at `c0954896310493d247c3b803a916082a91a4b4f7`

The exact Up SQL from migrations 001–024 was replayed in version order, each migration in its own transaction. A Goose-compatible ledger was initialized with version 0 and advanced only after each migration succeeded. Execution used the Neon transactional SQL interface, not the Goose CLI. This distinction is retained as an evidence limitation and must be covered by a Goose CLI/CI parity check.

Live verification: 30 public base tables; 25 applied ledger entries (0–24); no missing versions; PostgreSQL 17.12. No production data was copied. Workspace, membership, teacher, wallet, receipt, payment event, job, platform key/role/webhook, and voucher tables all contain zero rows. Only the expected static reference/plan/config seeds are present (4/2/4 rows respectively).

Schema security findings: 0 of 30 tables have RLS enabled; no RLS policies or non-internal triggers exist. See F-BILL-015 in MA-BILL-004. The global unique constraint on `generation_jobs.generation_id` remains in addition to the workspace-scoped unique index; confirm intended semantics. Migration 024 also seeds a hidden banner whose text says `Production environment active`.

## 11. Staging service deployment blocker — Railway target

The approved backend deployment target is Railway (API and worker), with Vercel for frontend applications and Neon PostgreSQL as SSOT. No API or worker has been deployed to the new staging database in this evidence run. The live Railway project and service configuration has not yet been inspected, so no Railway service names, deployment SHAs, environment variables, domains, or health-check results are claimed.

Repository drift: the inspected `main` branch still contains legacy GCP deployment configuration. `cloudbuild.yaml` and `docs/deployment/CLOUD_BUILD.md` describe Cloud Run, while `.github/workflows/deploy-api-ts.yaml` and `deploy-worker-go.yaml` target production-named Cloud Run services and GCP credentials. No Railway configuration/workflow was found in the inspected tree. This is recorded as F-BILL-016 in MA-BILL-004. These legacy workflows were not invoked; their presence does not establish the current live hosting provider.

Required staging deployment design: separate Railway staging environment/services for API and worker, each explicitly bound to the isolated Neon staging database; staging-only secrets (including database URL and distinct PID signing secret); explicit health checks; restricted service-to-service access; and pinned deployment commit SHAs. Confirm service variables and project/environment mapping in Railway before deployment. Do not reuse production credentials or production database URLs. Legacy GCP workflows should only be disabled/removed after live infrastructure ownership is confirmed and a reviewed repository change is approved.

No Railway project control-plane connection was available in this session, so no Railway deployment or service mutation was attempted. The Railway connection option has been surfaced for the next step.

**P0-1 remains OPEN.** Database bootstrap is complete with the evidence caveats above; Railway service inventory, API/worker staging deployment, deployed SHA pinning, application smoke tests, and billing integration tests remain outstanding.
