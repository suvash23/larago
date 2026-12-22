# LeadPulse Product Plan

**Status:** Draft
**Product:** LeadPulse
**Positioning:** Find interest. Identify opportunities. Convert leads.
**Implementation sequence:** [LeadPulse Development Task List](./leadpulse-development-tasks.md)

## Product vision

LeadPulse is a lightweight lead engagement and qualification platform that helps businesses identify which prospects are genuinely interested. It turns campaign activity into clear, actionable sales opportunities without trying to replace a full CRM or email-marketing suite.

The central product question is:

> Out of all the leads we have, who is actually interested in our product or service?

## Product principles

1. **Prioritize intent over CRM breadth.** Help users identify and act on interested prospects instead of recreating a general-purpose CRM.
2. **Explain every qualification.** Show the activity behind a score and recommend a useful next action.
3. **Treat signals according to their reliability.** Opens are weak evidence because privacy protections and automated image loading make them unreliable. Give stronger weight to clicks, replies, form submissions, and other explicit intent.
4. **Make safe sending the default.** Consent records, suppression, unsubscribe handling, bounce management, and sending-domain authentication are foundational requirements.
5. **Keep the architecture understandable.** Start with a modular monolith and durable background work. Add infrastructure such as Redis only when measured needs justify it.
6. **Keep users in control.** Scoring and automatic movement should be transparent and configurable, not unexplained black-box decisions.

## Initial customer hypothesis

The first audience is small businesses and lean marketing or sales teams that have contact lists and need to find the people worth following up with. This audience and its most important use cases should be validated before expanding into advanced automation or integrations.

## Confirmed MVP decisions

- Start with small B2B teams. The launch jurisdiction is undecided; campaign sending remains blocked until the Product Owner selects a jurisdiction and obtains the required compliance review.
- Use `/` for the public marketing homepage and `/app` for the authenticated application.
- Start with Owner and Member workspace roles. Defer a Sales-specific role until its permission needs are validated.
- Give each existing account its own initial Owner workspace and migrate its leads/imports there. Preserve the workspace data if a non-owner creator is removed; don't enable workspace deletion until retention and private-file cleanup are specified.
- Let Owners manage workspace membership; Owners and Members may access workspace data. Add only existing accounts as Members until invitation flows are designed.
- Support text, number, date, and boolean custom fields with basic segments.
- Use the proposed scoring weights as configurable defaults. Opens are low-confidence and cannot qualify a lead on their own.
- Target 500,000 rows / approximately 100 MiB in 30 minutes, subject to a production-like benchmark; this is a target, not a current guarantee.
- Include configurable usage limits in the MVP and defer subscription billing.
- Defer email-provider selection until a comparison. Reply ingestion is planned for Phase 2; provider-specific sending quotas and retention policy remain pre-launch decisions.

## Core workflow

1. **Collect:** Import leads from CSV or add them manually. Capture contact details, source, consent information, and supported custom fields.
2. **Organize:** Put leads into static lists or rule-based segments.
3. **Engage:** Create, schedule, and send campaigns through a supported email provider.
4. **Observe:** Record delivery, clicks, replies, bounces, unsubscribes, and other meaningful events. Treat opens as a low-confidence signal.
5. **Qualify:** Calculate an explainable engagement score and classify leads as hot, warm, or cold.
6. **Act:** Assign a sales-ready lead, export it, notify a teammate, or send it to an existing CRM.

## Product modules

| Module | Purpose |
| --- | --- |
| Lead management | Manual entry, CSV import, deduplication, source, consent, and custom fields |
| Lists and segments | Static groups and saved filters for targeting or analysis |
| Campaigns | Email content, recipients, scheduling, delivery, and campaign status |
| Engagement | Activity timeline for delivery and prospect interactions |
| Lead scoring | Configurable, explainable qualification and hot/warm/cold classification |
| Lead pipeline | Lightweight stages that communicate progress without becoming a full CRM |
| Analytics | Campaign results, engagement trends, and qualified-lead insights |
| Integrations | Email delivery, webhooks, and later CRM or website integrations |
| Workspace settings | Team membership, permissions, sending configuration, and usage limits |

## Lead qualification model

These are starter suggestions for validation, not universal buying-intent benchmarks:

| Activity | Suggested score | Notes |
| --- | ---: | --- |
| Email opened | +2 | Low confidence; optionally exclude from qualification |
| Link clicked | +10 | A stronger signal than an open |
| Multiple link clicks | +5 | Define whether this is once per campaign or repeatable |
| Replied to email | +25 | Strong explicit intent |
| Tracked website visit | +10 | Requires consent-aware tracking and reliable identity matching |
| Requested a demo | +30 | Strong high-intent conversion |
| Unsubscribed | Disqualify | Suppress from future campaign delivery |
| Hard bounce | Disqualify | Suppress from future campaign delivery |

Scores should be explainable, configurable, and protected against duplicate event delivery. A lead might see an explanation such as: “High interest because they clicked two product links, revisited pricing, and replied.”

The score range, event decay/window, repeat-event behavior, and default hot/warm/cold thresholds remain product decisions. Unsubscribe and bounce state should be stored as delivery eligibility/suppression state, not treated as ordinary pipeline activity.

## Suggested lifecycle

- **New:** Imported or created, not yet meaningfully engaged.
- **Engaged:** Has a meaningful interaction.
- **Qualified:** Meets a configured scoring threshold or has a qualifying high-intent event.
- **Sales Ready:** Selected or assigned for personal follow-up.
- **Converted:** Became a customer.

Suppression and disqualification are separate from this lifecycle. A suppressed contact must not be sent another campaign merely because its pipeline stage remains unchanged.

Automatic movement should begin with a small set of explicit, auditable rules. Users should be able to understand why a stage changed and reverse a change where appropriate.

## Development roadmap

### Phase 1 — Safe engagement MVP

- Workspace-aware lead management and manual entry.
- Robust CSV import with mapping, duplicate handling, progress, and results.
- Basic custom fields, lists, and simple saved segments.
- Email templates and one-time campaigns with scheduling.
- Provider-based sending, delivery status, click tracking, unsubscribe, and bounce suppression.
- Consent/source records, sending-domain setup guidance, quotas, and audit history.
- Basic campaign and lead activity views.

### Phase 2 — Lead intelligence

- Explainable engagement scores and hot/warm/cold categories.
- Lead activity timeline and engagement dashboard.
- Reply ingestion where the selected provider supports it.
- More expressive segments and score-based filtering.
- Configurable scoring rules and score decay/window behavior.

### Phase 3 — Lightweight automation

- Rules for stage changes, assignments, notifications, and segment membership.
- Stop or suppress campaign follow-ups after replies or other configured events.
- Re-engagement workflows and inactivity rules.
- Rule history, safe retries, and visibility into automation outcomes.

### Phase 4 — Expansion

- CRM and provider integrations.
- Consent-aware website activity.
- Advanced conversion analytics and reporting.
- Optional AI-generated summaries or next-action suggestions, with evidence and user control.

## Technical direction

- **Application:** Modular monolith using Laravel for Go (Go), with the existing Inertia, React, TypeScript, and Tailwind frontend.
- **Database:** PostgreSQL as the system of record.
- **Queue:** Start with the configured database queue and dedicated workers. Redis is optional, not a prerequisite; revisit it if queue throughput or database contention is measured to be a bottleneck.
- **File storage:** Keep uploaded source files private. Use shared object storage or a shared persistent volume when web and worker processes run on different hosts.
- **Email:** Integrate with a delivery provider rather than building an email transport network. Select a provider based on delivery, bounce/unsubscribe webhooks, inbound reply support, regional needs, and cost.
- **Tenancy:** Use a workspace/account boundary for business-owned data before building team, billing, or campaign functionality. Existing user-scoped lead/import data is a foundation to migrate, not the final multi-tenant model.
- **Scale:** Keep imports and campaign delivery asynchronous, bounded, checkpointed, idempotent, and observable. Do not introduce microservices until a concrete operational need exists.

## Success measures to validate

- Time from account creation to first successful import and first campaign.
- Import completion rate, row-level failure rate, and recovery after worker interruption.
- Delivery, bounce, unsubscribe, click, and reply rates by campaign.
- Number of meaningfully engaged and sales-ready leads.
- Time from a high-intent event to a sales follow-up.
- Whether users can explain why a lead was qualified and what action they took.

These measures need product baselines and target values after pilot usage; they are not yet contractual service-level objectives.

## Main risks

- **Deliverability and abuse:** Poor list quality or misconfigured domains can damage sending reputation. Add sending limits, verification, suppression, and monitoring before broad release.
- **Compliance:** Consent and marketing rules differ by jurisdiction and use case. Product behavior requires legal review for launch markets; this plan is not legal advice.
- **Signal quality:** Opens and automated clicks can misrepresent interest. Make confidence and event source visible.
- **Tenant isolation:** A missed workspace scope can expose or mutate another business's data. Test isolation at every resource boundary.
- **Scale and cost:** Large imports and campaigns can create database, provider, or storage pressure. Set limits and measure the real workload before raising them.
- **Scope growth:** Avoid turning the pipeline into a full CRM or the campaign engine into an unrestricted marketing-automation builder.
