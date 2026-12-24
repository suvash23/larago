# LeadPulse Development Task List

**Status:** In progress
**Product plan:** [LeadPulse Product Plan](./leadpulse-product-plan.md)
**MVP requirements:** [LeadPulse MVP Specification](./leadpulse-mvp-spec.md)

This list turns the product plan into implementation work. Complete tasks in dependency order, keep scope aligned with the MVP, and update this document when a decision changes.

## Progress tracking

- This document is the source of truth for development progress.
- Leave a task as `[ ]` until all of its done criteria pass; then change it to `[x]`.
- For work that has started but is incomplete, add `**Status:** In progress` under its heading.
- For blocked work, add `**Status:** Blocked — <reason>` and keep its checkbox unchecked.
- Record important validation results or follow-up work under the affected task.
- **Next task:** LP-07 — Adapt and verify large CSV imports for workspaces.

## Home page scope

“Home page” can mean two different product surfaces:

- `/` is the public LeadPulse marketing homepage in [`Welcome.tsx`](../resources/js/pages/Welcome.tsx).
- `/app` is the authenticated application and temporarily retains the task dashboard in [`Tasks/Index.tsx`](../resources/js/pages/Tasks/Index.tsx).

The route split and public homepage are implemented. Keep these as separate product surfaces:

1. The **public marketing homepage** explains LeadPulse and guides visitors to sign up or log in (LP-01, LP-02).
2. The **authenticated product dashboard** should answer “who is interested, why, and what should happen next?” (LP-15).

Do not replace the authenticated dashboard with marketing content or expose private workspace data on the public page.

## Working rules

- Each task has a completion gate. Do not mark a task done until its acceptance checks pass.
- Keep unfinished items as `[ ]`; change them to `[x]` only after the task's done criteria pass.
- Build workspace boundaries before adding more workspace-owned product data.
- For any page or endpoint, include authorization, validation, empty/error states, and focused tests.
- Keep queues durable and bounded. Start with the configured database queue; add Redis only if measurements show queue contention or throughput needs it.
- Never treat opens as reliable proof of buying intent. Make consent and suppression affect recipient eligibility at send time.
- Do not advertise functionality on the public homepage as available until it exists; mark roadmap items as planned or omit them.

## Phase 0 — Product and architecture decisions

### LP-00 — Resolve MVP decisions

**Depends on:** None
**Status:** Complete

- [x] Confirm the initial audience as small B2B teams; record the launch jurisdiction as undecided and a campaign-launch blocker.
- [x] Set the public marketing homepage at `/` and the signed-in app at `/app`.
- [x] Defer email-provider selection until a provider comparison; reply ingestion is Phase 2.
- [x] Start with Owner and Member roles; defer a Sales-specific role.
- [x] Choose text, number, date, and boolean custom fields with basic segments.
- [x] Use the suggested scoring weights as configurable defaults; opens are low confidence and cannot qualify a lead alone.
- [x] Set a 30-minute target for 500,000 rows / approximately 100 MiB, subject to a production-like benchmark.
- [x] Include configurable usage limits in the MVP and defer subscription billing.
- [x] Record provider-specific sending quotas and jurisdiction-specific consent/retention policy as pre-launch decisions owned by the Product Owner.

**Done when:** Decisions and deferrals are recorded in the product specification, with an owner for any unresolved launch blocker. The Product Owner owns the launch-jurisdiction, provider, sending-quota, and retention decisions.

## Phase 1 — Brand surface and multi-tenant foundation

### LP-01 — Establish public and authenticated route behavior

**Depends on:** LP-00
**Status:** Complete

- [x] Define guest behavior for `/`, `/login`, and `/register`.
- [x] Define the post-login destination and route for the authenticated dashboard.
- [x] Keep the existing task dashboard at `/app` temporarily; LP-15 will replace it with the product dashboard.
- [x] Ensure the public homepage does not receive workspace-private props.

**Done when:** Route behavior is documented and covered for guest, authenticated, and unauthenticated visitors.

**Validation:** Focused auth and task route feature tests pass.

### LP-02 — Build the public LeadPulse homepage

**Depends on:** LP-01
**Status:** Complete

- [x] Replace or retire the starter Welcome page with LeadPulse branding and the approved product positioning: “Find interest. Identify opportunities. Convert leads.”
- [x] Explain the Collect → Engage → Qualify workflow and the “who is interested, why, what next?” value proposition.
- [x] Present only capabilities that are implemented; distinguish planned features from available ones.
- [x] Include trust-focused messaging about consent, suppression, unsubscribe handling, and the limitations of open tracking.
- [x] Add clear sign-up and login calls to action, responsive navigation, page title/description, and accessible keyboard/focus behavior.
- [x] Review mobile, tablet, and desktop layouts in the browser.

**Done when:** The public page represents the approved product without unsupported claims; all links and responsive/accessibility checks pass.

**Validation:** Browser review covered mobile, tablet, and desktop layouts, the registration link, page title/description, and keyboard focus. `npm run types:check`, `npm run build`, and focused `Welcome.tsx` lint/format checks pass.

### LP-03 — Add workspace tenancy

**Depends on:** LP-00
**Status:** Complete

- [x] Add workspace and membership models, migrations, factories, and authorization abilities.
- [x] Decide how existing user-owned leads and imports are backfilled into an initial workspace.
- [x] Add tenant-scoped uniqueness and indexes where required.
- [x] Ensure every workspace-owned query and background job carries the workspace identity.
- [x] Define workspace lifecycle, deletion, and data-retention behavior.

**Done when:** Existing data is migrated safely and feature tests prove cross-workspace reads and writes are denied.

**Validation:** Focused workspace/auth/import feature tests, action tests, `go vet ./...`, and `git diff --check` pass. The 100,000-row import regression passes in 327.6 seconds. Migration tests use isolated databases; the migration has not been applied to the local development database.

**Follow-up resolved in LP-04:** Active workspace selection is session-scoped, and workspace-owned import routes redirect users to choose when multiple memberships exist.

### LP-04 — Implement workspace membership and permissions

**Depends on:** LP-03
**Status:** Complete

- [x] Implement workspace creation/selection and membership management for the agreed initial roles.
- [x] Enforce permissions server-side for workspace and import actions; require workspace scoping and policy checks as lead, list, campaign, and sender resources are added.
- [x] Add tests for Owner/Member permissions and cross-tenant access; keep the Sales-specific role deferred per LP-00.
- [x] Keep invitation flows out of scope unless confirmed in LP-00.

**Done when:** Role behavior is documented and tested, handlers enforce membership/owner-only actions, and jobs preserve and verify workspace identity.

**Decision:** Active workspace selection is stored per browser session. Users with one membership get it automatically; users with multiple memberships must choose. Membership management adds existing accounts only; invitations remain out of scope.

**Validation:** Focused workspace/auth/import feature tests, action tests, `go vet ./...`, TypeScript typecheck, targeted frontend checks, and production frontend build pass. The full `npm run check` also reports pre-existing formatting issues in `Auth/Login.tsx` and `Auth/Register.tsx`.

## Phase 2 — Lead collection and organization

### LP-05 — Define the workspace-scoped lead and compliance model

**Depends on:** LP-03

**Status:** Complete

- [x] Model standard lead attributes, source, lifecycle stage, score, and campaign eligibility separately.
- [x] Define workspace custom-field schemas and supported value types.
- [x] Store consent/source evidence and suppression state without conflating them with lifecycle stage.
- [x] Normalize email for workspace-scoped duplicate matching while preserving display value.
- [x] Add indexes and constraints for common tenant-scoped lookups.

**Done when:** Schema and domain rules are reviewed; model and migration tests cover duplicate, null-email, consent, and suppression cases.

**Validation:** Focused LP-05 model/migration and import-duplicate feature tests, `go vet ./...`, and `git diff --check` pass. Tests ran against isolated databases; the local development database has not been migrated.

### LP-06 — Build manual lead management

**Depends on:** LP-04, LP-05

**Status:** Complete

- [x] Add lead list, detail, create, edit, archive, and search pages/actions.
- [x] Add typed validation and authorization for each action.
- [x] Display source, custom fields, lifecycle stage, score explanation, and eligibility state as they become available.
- [x] Provide empty, loading, validation-error, and not-found states.

**Done when:** Feature tests cover happy paths, invalid input, and cross-workspace denial; frontend typecheck and build pass.

**Validation:** Focused lead CRUD, validation, custom-field, archive, import-duplicate, workspace-selection, and cross-workspace feature tests pass. `go vet ./...`, `npm run types:check`, `npm run build`, and targeted frontend checks pass. Full `npm run check` reports only the pre-existing formatting issues in `Auth/Login.tsx` and `Auth/Register.tsx`. Tests use isolated databases; the local development database has not been migrated.

### LP-07 — Adapt and verify large CSV imports for workspaces

**Depends on:** LP-04, LP-05
**Status:** In progress

- [x] Scope imports, error rows, stored files, and jobs to a workspace.
- [x] Map standard and workspace-defined custom fields; preserve row-level validation and duplicate policies.
- [x] Keep streaming, bounded chunks, checkpointing, cancellation, and idempotent retry behavior.
- [x] Ensure each chunk rechecks import state and commits lead changes with its checkpoint.
- [ ] Keep files private and configure shared storage for separate web and worker hosts.
- [x] Add import limits and usage accounting without loading the complete file into memory.
- [ ] Benchmark 500,000 rows / approximately 100 MiB against the agreed completion target; record database, storage, worker, and queue configuration.
- [x] Verify owner-visible progress, counts, elapsed time, failure details, and error download.

**Done when:** Workspace isolation and recovery tests pass, and a production-like 500k benchmark meets the agreed target or results in a revised target/design.

### LP-08 — Implement lists and basic segments

**Depends on:** LP-05, LP-06

- [ ] Add static lists and workspace-scoped membership operations.
- [ ] Add a constrained segment filter model for approved lead and engagement fields.
- [ ] Allow-list filter fields/operators and bind all values; never build raw SQL from user input.
- [ ] Add audience previews with total, eligible, suppressed, and excluded counts.
- [ ] Decide and document whether segment membership is calculated live or materialized.

**Done when:** Tests cover tenant isolation, supported filters, audience counts, and suppression exclusion.

## Phase 3 — Safe campaign delivery

### LP-09 — Implement consent, suppression, and sender readiness

**Depends on:** LP-00, LP-03, LP-05

- [ ] Implement consent/source records and auditable suppression changes.
- [ ] Add public unsubscribe handling with an unguessable, revocable token and no login requirement.
- [ ] Ensure imports and updates cannot silently unsuppress a contact.
- [ ] Add sender identity/domain verification state and setup guidance for SPF, DKIM, and DMARC.
- [ ] Add workspace/provider sending limits and administrative visibility.

**Done when:** A suppressed or ineligible lead cannot enter delivery, even after re-import; unsubscribe and webhook behaviors are tested.

### LP-10 — Integrate the initial email provider

**Depends on:** LP-00, LP-09

- [ ] Implement provider configuration via application services, keeping credentials out of models, page props, and logs.
- [ ] Add provider-specific sending and webhook adapters behind narrow domain interfaces only where provider differences require them.
- [ ] Verify provider signature/authenticity for callbacks.
- [ ] Add idempotency for provider events and explicit retry/failure handling.
- [ ] Test provider failures using the framework's subsystem fakes or a local test endpoint.

**Done when:** A test campaign can be delivered through the chosen provider and verified callbacks update delivery and suppression state exactly once.

### LP-11 — Build templates and campaign composition

**Depends on:** LP-08, LP-09, LP-10

- [ ] Add reusable templates and campaign content editing.
- [ ] Add recipient selection from lists/segments and show a recipient eligibility preview.
- [ ] Support preview and test send before scheduling or delivery.
- [ ] Validate sender, subject, content, audience, and unsubscribe footer requirements.
- [ ] Persist an immutable or versioned campaign snapshot for each send.

**Done when:** Users can compose and preview a compliant campaign without sending it to suppressed recipients.

### LP-12 — Add scheduled, bounded campaign delivery

**Depends on:** LP-11

- [ ] Queue one idempotent delivery job per bounded batch/recipient set.
- [ ] Recheck workspace status, consent, suppression, and provider limits immediately before sending.
- [ ] Support immediate and scheduled sends, pause/cancel behavior, retries, and provider rate limits.
- [ ] Record attempted, accepted, delivered, bounced, and failed states distinctly.
- [ ] Keep campaign sends isolated from import workloads using queue names/concurrency settings.

**Done when:** Retries do not intentionally duplicate sends, canceled campaigns stop at a safe boundary, and load tests demonstrate provider limits are respected.

### LP-13 — Ingest engagement events and show activity history

**Depends on:** LP-10, LP-12

- [ ] Record delivery, click, unsubscribe, bounce, complaint, and open events where available.
- [ ] Add click redirect tracking with abuse protection and safe destination validation.
- [ ] Add reply ingestion only if the selected provider and LP-00 scope support it.
- [ ] Display lead and campaign activity with event source and confidence.
- [ ] Ensure webhook retries and duplicate callbacks do not duplicate events or effects.

**Done when:** Event history is accurate, tenant-scoped, deduplicated, and distinguishes low-confidence opens from stronger intent.

## Phase 4 — Qualification and product home

### LP-14 — Implement explainable scoring and lifecycle transitions

**Depends on:** LP-13

- [ ] Implement the agreed scoring rules as explicit, testable domain logic.
- [ ] Prevent duplicate events from double-counting and define repeated-event behavior.
- [ ] Add score history/contributions sufficient to explain current qualification.
- [ ] Calculate hot/warm/cold using approved thresholds and configured decay/window.
- [ ] Move leads through New, Engaged, Qualified, Sales Ready, and Converted only through explicit user actions or auditable rules.
- [ ] Keep bounce/unsubscribe suppression independent from the lifecycle stage.

**Done when:** Focused tests cover each signal, duplicate events, score bounds/decay, stage transitions, and suppression precedence.

### LP-15 — Replace the authenticated task home with a LeadPulse dashboard

**Data dependencies:** LP-06, LP-12, LP-13, LP-14. The navigation and tab shell may be built ahead of these; populate the dashboard feed and metrics only when their real data sources are available.

- **Status:** In progress — the dashboard shell is in place; data-backed activity and metrics remain deferred.
- [x] Replace or repurpose the current authenticated task dashboard as the signed-in LeadPulse home.
- [x] Add Activity and My tasks tabs, preserving the existing task-management behavior.
- [x] Keep the Activity tab free of sample events and placeholder metrics until real feed data is available.
- [x] Keep the persistent app sidebar visible across existing authenticated dashboard, lead, import, and workspace pages.
- [ ] Show workspace-scoped hot/warm/qualified counts with clear definitions.
- [ ] Surface high-intent leads with score explanations and an obvious next action.
- [ ] Show recent campaign activity, import status, and actionable setup warnings.
- [ ] Add first-use empty states that guide users to import leads, configure a sender, or create a campaign.
- [ ] Keep counts efficient and deterministic; avoid loading full lead histories or issuing per-row queries.
- [ ] Preserve clear navigation to Leads, Lists, Campaigns, and Settings.

**Done when:** Dashboard data is tenant-scoped, fast on realistic datasets, tested for empty and populated workspaces, and visually reviewed at common viewport sizes.

## Phase 5 — Release readiness and iteration

### LP-16 — Add usage quotas and subscription-ready boundaries

**Depends on:** LP-03, LP-07, LP-12

- [ ] Track workspace limits for contacts, imports, and campaign sends.
- [ ] Enforce quotas before expensive or irreversible work starts, with clear user-facing errors.
- [ ] Keep plan/limit configuration independent of provider-specific billing.
- [ ] Defer checkout and subscription lifecycle integration until the provider and tiers are selected.

**Done when:** Quotas are tenant-scoped, race-aware, visible to users, and covered by tests.

### LP-17 — Security, performance, and operations review

**Depends on:** LP-07, LP-09, LP-12, LP-13, LP-15

- [ ] Verify tenant isolation, upload validation, storage privacy, token handling, webhook verification, and log redaction.
- [ ] Run realistic import and campaign tests with production-like PostgreSQL, storage, and worker settings.
- [ ] Define backup/restore, retention, workspace deletion, queue recovery, and incident procedures.
- [ ] Add operational metrics for queue age, import progress/duration, delivery outcomes, provider errors, and suppression.
- [ ] Review accessible navigation, keyboard interaction, focus states, and responsive layouts.

**Done when:** No release-blocking tenant/security issues remain, benchmarks and recovery procedures are documented, and deployment configuration is repeatable.

### LP-18 — Pilot and revise

**Depends on:** LP-17

- [ ] Pilot with a small set of target users and consent-compliant data.
- [ ] Measure activation, import outcomes, campaign deliverability, meaningful engagement, and follow-up behavior.
- [ ] Record confusing terminology, weak scoring signals, and workflow friction.
- [ ] Adjust the product plan and this task list from observed evidence before starting advanced automation or AI work.

**Done when:** Pilot findings and a prioritized follow-up list are reviewed; no success threshold is assumed before baseline data exists.
