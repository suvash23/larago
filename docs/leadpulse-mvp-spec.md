# LeadPulse MVP Specification

**Status:** Draft for product and technical review
**Related plan:** [LeadPulse Product Plan](./leadpulse-product-plan.md)
**Implementation sequence:** [LeadPulse Development Task List](./leadpulse-development-tasks.md)

## 1. MVP objective

Help a small business safely import and organize leads, send a basic email campaign, understand meaningful engagement, and identify prospects for personal follow-up.

The MVP must answer:

1. Which leads are eligible to contact?
2. What happened after a campaign was sent?
3. Which leads show meaningful interest?
4. Why were those leads identified, and what can the user do next?

## Confirmed MVP decisions

- Initial audience: small B2B teams. Launch jurisdiction remains undecided and blocks production campaign sending until the Product Owner selects a market and compliance requirements are reviewed.
- Public marketing page: `/`. Authenticated application: `/app`.
- Initial workspace roles: Owner and Member. Defer Sales-specific permissions.
- Active workspace selection is browser-session scoped; single-workspace accounts select automatically, and multi-workspace users choose explicitly.
- Owners can manage workspace membership; Owners and Members can access workspace data, including lead imports. Adding an existing account takes effect immediately and does not send an invitation.
- Workspace backfill: create one initial Owner workspace for each existing user and move that user's leads and imports into it. Preserve creator attribution; clear it if a non-owner creator is deleted.
- Workspace lifecycle: do not expose workspace deletion in the MVP. The owner account cannot be deleted while it owns a workspace. Define retention and private-import-file cleanup before enabling workspace deletion.
- Custom fields: text, number, date, and boolean. Start with basic saved-segment filters.
- Scoring: use the suggested weights as configurable defaults; opens are low-confidence and never qualify a lead by themselves.
- Import target: 500,000 rows / approximately 100 MiB within 30 minutes after production-like benchmarking. Treat this as a target, not a guarantee.
- Email provider: defer selection until provider comparison. Reply ingestion is deferred to Phase 2.
- Quotas: configurable usage limits in the MVP; subscription checkout and billing later.
- Provider-specific send limits and jurisdiction-specific consent/retention policy remain pre-launch decisions owned by the Product Owner.

## 2. Scope

### Included

- Workspace-aware authentication and basic membership/permissions.
- Manual lead creation and CSV import with field mapping, validation, duplicate policy, progress, and downloadable row errors.
- Standard contact fields, source, consent metadata, and basic workspace-defined custom fields.
- Static lists and saved segments with a deliberately small set of safe filters.
- Campaign and template creation, recipient selection, preview, scheduling, and provider-based delivery.
- Delivery events, tracked link clicks, unsubscribe, bounce suppression, and a lead activity timeline.
- Explainable initial scoring and hot/warm/cold classification.
- Campaign and import summaries with counts, failures, and elapsed time.
- Sending limits and a clear sender-domain configuration process.

### Deferred

- Excel/XLSX import (CSV first).
- Complex visual automation builders and multi-step journeys.
- Advanced CRM pipeline customization, deals, forecasting, and sales-team management.
- Website visitor identification beyond explicitly consented integrations.
- AI scoring or recommendations without a validated, explainable rules baseline.
- Multiple sending providers per workspace, advanced attribution, and enterprise reporting.
- Subscription checkout and billing implementation. Workspace and quota boundaries must support them, but the provider and plans are undecided.

## 3. Actors and access

- **Workspace owner:** Controls workspace settings, membership, sender configuration, and data.
- **Workspace member:** Creates and manages leads, lists, segments, and campaigns according to assigned permissions.
- **Sales user:** Views assigned or sales-ready leads and records follow-up outcomes; exact permission boundaries remain to be decided.
- **System worker:** Processes imports, sends, provider callbacks, and scoring tasks without bypassing workspace ownership.

Every business-owned record and background job must be scoped to a workspace. A user must not access another workspace's leads, imports, campaigns, events, or files by changing an identifier. Keep authorization checks in both request handlers and job/data operations where applicable.

## 4. Functional requirements

### 4.1 Workspace and account foundation

- A new account has an explicit workspace boundary, even if it initially has one member.
- Each pre-existing user receives one initial Owner workspace; their existing leads and imports are assigned to it.
- Membership and role checks are enforced server-side.
- Workspace-level data, sender settings, suppression state, and usage counters are isolated.
- Record creation and background jobs preserve the workspace ID.
- Workspace deletion is unavailable until retention requirements and private import-file cleanup are defined. Deleting a non-owner member preserves workspace records and clears their creator attribution; deleting the owner account is restricted until ownership can be transferred or the workspace is removed safely.

### 4.2 Lead management

- Users can create, view, update, archive, and search leads.
- Initial standard fields: first name, last name, email, phone, company, job title, source, and timestamps.
- Custom fields are defined at workspace scope and have explicit text, number, date, or boolean types.
- Normalize email for comparison while retaining the user's original display value.
- Default duplicate matching is case-insensitive normalized email within the workspace.
- Keep the normalized-email index non-unique because the importer supports an explicit duplicate-allow mode.
- Leads without an email may be stored, but are not automatically deduplicated by email.
- Duplicate handling supports skip, update, or allow, with clear per-import results.
- Lifecycle stages are New, Engaged, Qualified, Sales Ready, Converted, and Disqualified. Consent or suppression events do not change a lead's lifecycle stage automatically.
- Engagement score is an integer from 0 to 100 and is independent of lifecycle stage.
- Campaign eligibility is a separate, workspace-controlled gate that defaults to false. It never substitutes for recorded, current consent or the absence of an active suppression; delivery must check all of these conditions.
- Custom-field definitions are workspace-scoped and limited initially to text, number, date, and boolean values. Values are stored separately from lead attributes.

### 4.3 CSV import

- Upload privately; show a bounded preview and allow users to map source columns to supported fields.
- Map first name, last name, email, phone, company, job title, source, and workspace-defined typed custom fields. Do not import lifecycle stage, engagement score, campaign eligibility, consent, or suppression state.
- In duplicate-update mode, update only mapped fields; a blank mapped custom-field value clears that value, while unmapped custom fields remain unchanged.
- Process asynchronously from private shared storage. Do not load the complete file or all leads into memory.
- Validate rows independently where possible and report row number plus actionable error.
- Persist bounded checkpoints so a retry or worker restart resumes without duplicating already committed rows.
- Make insert/update/skip/failure counts and elapsed processing time visible.
- Allow cancellation and prevent further writes once cancellation is observed at a chunk boundary.
- Initial operational target: 500,000 rows and approximately 100 MiB within 30 minutes, subject to a production-like benchmark and database capacity test. The upload cap, row-size cap, chunk limits, queue timeout, storage, and worker settings must be considered together.
- Current implementation baseline accepts CSV uploads up to 512 MiB and processes bounded 20,000-row job slices. A local 100,000-row skip-mode test took 309.047 seconds; direct linear extrapolation to 500,000 rows is about 25 minutes 45 seconds, not a guaranteed service-level objective. The test uses an isolated database and local fake storage, so production-like storage and worker overhead are not represented.
- Imports use the configured `FILESYSTEM_DISK`; `local` is private but host-local. Multi-host deployments must configure a private shared disk (such as a private S3-compatible bucket or shared persistent volume) as the default so web and worker processes read the same source file. Do not use the public disk for imports.

### 4.4 Lists and segments

- Static lists contain explicit lead memberships.
- Saved segments are evaluated from a constrained set of workspace-scoped filters (for example source, company, stage, score range, campaign event, and event date).
- Segment rules must be allow-listed and parameterized; never construct SQL directly from user-provided field names or values.
- Campaign audience previews report eligible, suppressed, and otherwise excluded counts before sending.
- The exact filter builder and whether segments are evaluated live or materialized are open design decisions.

### 4.5 Campaigns and delivery

- Users can create a campaign from a reusable template, select an audience, preview it, and send immediately or schedule it.
- Campaign delivery is asynchronous and rate-limited according to provider and workspace quotas.
- Each recipient has an idempotent delivery record so retries do not intentionally send duplicates.
- Recheck workspace status, consent/eligibility, and suppression immediately before delivery.
- Track delivery state and provider message identifiers where available.
- Require sender verification and provide SPF, DKIM, and DMARC setup instructions before production sending.
- Provider selection is open. Evaluate sending, bounce and complaint webhooks, unsubscribe support, inbound replies, regional availability, and pricing.

### 4.6 Consent and suppression

- Record how and when a contact was obtained, the source, consent/status metadata, and any relevant evidence available to the user.
- Store consent grants/withdrawals and suppression/release changes as append-only, timestamped events, with source and optional evidence.
- Resolve current consent from the latest event for the lead and channel; resolve each suppression reason independently from its latest event, ordered by occurrence time and then event ID.
- Provide an unsubscribe mechanism that is easy to find and works without requiring login.
- Maintain suppression for unsubscribes, hard bounces, complaints, and other prohibited recipients.
- Apply suppression to every campaign and import/update path; an import must not silently re-enable a suppressed address.
- Process provider callbacks idempotently and retain enough audit history to explain eligibility changes.
- Confirm launch-market legal requirements and required retention behavior with qualified counsel.

### 4.7 Engagement and lead scoring

- Record events with workspace, lead, campaign, event type, source/provider, timestamp, and idempotency key when available.
- Initial tracked events: sent/delivered, click, unsubscribe, hard bounce, and optionally open. Reply ingestion depends on provider capability and may follow the first campaign release.
- Treat opens as low-confidence and do not let opens alone qualify a lead.
- Initial suggested scoring defaults: open +2 (low confidence), click +10, multiple clicks +5, reply +25, tracked website visit +10, demo request +30. Bounce and unsubscribe disqualify and suppress rather than merely subtracting points.
- Display the events and rule contributions that explain a score.
- Keep score thresholds, repeated-event behavior, decay window, and cap configurable or explicitly marked as defaults.
- Scoring and event ingestion must tolerate retries and duplicate webhooks without double-counting.

### 4.8 Lead lifecycle and next action

- Initial stages: New, Engaged, Qualified, Sales Ready, Converted.
- A rule may move a lead to Engaged or Qualified when configured signals are met.
- A user may assign a Sales Ready lead and record a follow-up outcome.
- Stage transitions include a reason and timestamp in the activity history.
- Suppression state is separate from stage and always takes precedence for delivery.
- Initial recommendations can be rule-based and explanatory, for example “Follow up: clicked the pricing link and replied.”

### 4.9 Analytics and operational insight

- Import result: total processed, inserted, updated, skipped, failed, start/finish time, duration, and current status.
- Campaign result: attempted, delivered, bounced, unsubscribed, clicked, replied when available, and eligible-recipient denominator.
- Lead view: current score/category, stage, suppression/eligibility, recent events, and score explanation.
- Distinguish provider-reported events from inferred or low-confidence signals.
- Avoid presenting opens as a definitive measure of interest.

## 5. Conceptual data model

This is a domain outline, not a final schema:

- `workspaces`, `workspace_memberships`
- `leads`, `custom_field_definitions`, `lead_custom_values`
- `lead_lists`, `lead_list_memberships`, `segments`
- `campaigns`, `email_templates`, `campaign_recipients`, `deliveries`
- `engagement_events`, `lead_suppression_events`, `lead_consent_events`
- `sender_domains`, `provider_accounts`, `usage_counters`
- `automation_rules` (later phase), `audit_events`

All workspace-owned records need a workspace key and tenant-scoped indexes/constraints. Store provider secrets using an approved secret-handling mechanism, never in ordinary event or campaign logs.

## 6. Non-functional requirements

- **Tenant isolation:** Test cross-workspace read/write denial for every resource and background job.
- **Reliability:** Use durable queues, bounded work, retries with backoff, checkpoints, and idempotency for import, delivery, and webhooks.
- **Large-file memory use:** Stream parsing and writes in bounded chunks; cap file size, record size, and column count.
- **Availability and recovery:** Define database and private-file backups, queue recovery, and file retention before production launch.
- **Security:** Validate uploads, use private storage, protect tracking/unsubscribe tokens, rate-limit public endpoints, and redact secrets and personal data from logs.
- **Deliverability:** Provide rate limiting, sender verification, suppression, provider failure handling, and visibility into bounces/complaints.
- **Observability:** Track queue age, import duration, per-chunk failures, provider response rates, webhook errors, and suppression counts.
- **Accessibility and usability:** Make audience eligibility, consent/suppression, and score explanations understandable before users send or act.

## 7. MVP acceptance criteria

1. A workspace member can create a lead or import a CSV, map columns, choose duplicate handling, and see an accurate final summary.
2. A large import can resume from committed progress after a worker interruption without duplicating previously committed work.
3. A user cannot read or modify another workspace's leads, import results, campaigns, events, or files.
4. A user can create a static list or basic saved segment and preview its eligible recipients.
5. A user can configure and schedule a small campaign through the selected provider.
6. Unsubscribed, hard-bounced, or otherwise suppressed addresses are excluded at send time, even if they appear in a later import.
7. Provider callbacks and retries do not double-count delivery or engagement events.
8. A lead's score and category show the events and rules that contributed to them; opens alone cannot qualify a lead.
9. A user can see a concise next action for a qualified lead and inspect the evidence behind it.
10. Operational dashboards expose enough queue, import, and delivery information to diagnose stuck or failing work.

## 8. Decisions to resolve before implementation

1. Which launch jurisdiction will be supported first? The Product Owner owns this decision; campaigns must remain disabled until compliance requirements are reviewed.
2. Which email provider will be selected, and what delivery, complaint, unsubscribe, and inbound-reply webhooks does it support?
3. What consent evidence, retention period, export, and deletion guarantees are required for the selected jurisdiction?
4. Which exact segment filters/operators ship first, and are segments live or materialized?
5. What provider-specific sending limits and usage-limit behavior should be enforced?
6. What event repetition rules, decay window, and hot/warm/cold thresholds should ship as configurable defaults? The score scale is 0–100.
7. Which additional roles, if any, are needed after Owner and Member?
8. Which billing provider and subscription tiers should be adopted after usage is validated?

## 9. Explicit non-goals

- Replacing Salesforce, HubSpot, or a full CRM.
- Building an email delivery network or bypassing provider sending limits.
- Treating opens as reliable proof of intent.
- Shipping opaque AI scores before a transparent rules-based baseline is validated.
- Starting with microservices or requiring Redis/Horizon solely because the product handles large imports.
