# Describe and extract a whole application

**Proposed application profile · 2026-12-12** · [Design](design.md) · [Decision 0011](decisions/0011-application.md)

A team can extract a whole application into an LDL release. It can also use the
result to rebuild one client, keep the existing server or port one operation.
Completeness is a claim about a named revision, configuration and set of observable
behaviors. A successful build alone cannot establish that claim.

## Apply policy at the application boundary

The [dashboard consumer](examples/adoption/summary.ldl) pins an application
and a library. Its surface reaches `sales.reviews.summary` through an
interface. The [adoption plan](adoption.md) derives UI scope from that
path and storage scope from database reads. The dashboard receives no
writer or audit binding. Check which behavior is mandatory at each scope,
including organization-wide policies, before granting access.

If two policies conflict, preserve both origins for review. Record
exceptions against the exact consumer manifest and target. Changing
the application pin requires a new review. Test the client journeys
separately from operation observations.

## What the application adds

The application profile composes the [eight definition kinds](definitions.md).
It has no callable body. A domain organizes names, a module shares aliases and a
workflow advances an instance. An application explains how people and systems
reach those definitions across deployment boundaries. Two applications can use
the same sales module and expose entirely different behavior.

The publisher owns the observable application contract. The consumer manifest
selects a profile or a subset, chooses the technology for each target, maps interfaces,
grants access and specifies managed paths. A profile never grants privileges.
Selecting a plain function never imports an enclosing application.

| Area | Capture when applicable |
| --- | --- |
| Scope | Identity, release, source revision, deployment variants, flags, ownership and explicitly excluded behavior |
| Surfaces | Screens, routes, APIs, CLI commands, background workers, schedules, startup, shutdown and recovery |
| UX intent | Audience, purpose, information priorities, relationships and actions linked to journeys |
| Journeys | Actors, actions, visible states, accessibility, validation, timing, errors and expected effects |
| Boundaries | Per-target roots, versioned interfaces, payloads, identity, authorization, failure mapping and retry policy |
| State | Ownership, storage, lifecycle, retention, migrations, compatibility with old clients and in-flight workflows |
| Operations | Required providers, offline behavior, capacity and latency thresholds, telemetry, rollout and rollback |
| Evidence | Stable scenario IDs, linked module cases, provenance and gaps per surface, actor, target and variant |

Write [a brief for the implementing agent](ux-intent.md) on user-facing surfaces.
Explain what people need to understand and accomplish. The consumer supplies
the design system and chooses layouts, controls and navigation for its platform.
Keep screenshots, source evidence, secrets and production records private.

## Follow one request across two targets

The [dashboard profile](examples/dashboard.application.ldl) describes a small
read-only app. The browser opens a review, announces loading, then presents a
result or an actionable failure. It binds the review API. The server checks the
session, role and tenant before it calls `sales.reviews.summary` with the
[read-only binding](examples/consumer.ldl). Its operation plan contains only
summary, status and note. An approved review with a null note displays “No note”.

Resolve each target independently. Stop at a remote interface, importing its
contract into the caller and resolving the implementation on the provider target.
Never flatten a privileged server call into client code. Check compatibility
across the boundary, including error semantics and versions. A browser-only port
requires a compatible deployed API. A full rebuild requires both target plans.
A missing provider, forbidden data use or unsupported target blocks that plan.

The UI and API journeys complement the four [operation cases](examples/generated/reviews.feature).
A failed login must prevent all database access, even if summary would return the
right error. Cross-tenant reads must look like missing records. A disconnected
browser must clear stale content. Exercise each through the public surface.

```gherkin
@application @dashboard @denied
Scenario: Deny a review before reading the database
  Given a signed-in user without the reviewer role
  When the user opens review Q1
  Then the review API returns 403
  And the application shows access denied
  And no database calls occur
```

## Extract and verify

For a multi-step journey, share [ordered acceptance cases](behavioral-contracts.md)
across adapters. Name fixture entities independently of labels. Compare each
intermediate state and report which recovery boundaries were actually crossed.

Install the [extraction skill](../skills/ldl-extract/SKILL.md) in the source project.
Ask the agent to map a named application and identify gaps in its coverage. See
the [migration walkthrough](https://ldlspec.com/#migration).

1. Freeze a revision and list supported variants. Inventory all entry points,
   including deep links, jobs, events, administrative paths and feature flags.
   Include every discovered item in a private coverage ledger before selection.
2. Trace one journey at a time through the [extraction skill](../skills/ldl-extract/SKILL.md).
   Deduplicate shared rules by qualified identity. Capture denied actions, timeouts,
   recovery and data boundaries. Compare configuration and runtime evidence to code.
3. Characterize the original with synthetic fixtures. Distinguish specified,
   observed, inferred, disputed and unknown results. Preserve conflicts for review.
   Turn reviewed expectations into module cases and cross-target Gherkin scenarios.
   For extraction alone, stop with the draft profile, cases and coverage ledger.
4. For a migration, review and publish the profile and libraries through the
   [publisher workflow](workflows.md#publisher). Install the consumer skill in the
   destination project. Resolve each target and generate briefs separately. Check
   interface compatibility and keep host-specific wiring and access policy explicit.
5. Replay the same cases on the original and replacement independently. Compare
   visible results, state, events, side effects and prohibited calls. Record deliberate
   differences and migration decisions. Validate data migration and rollback separately.
6. Report coverage against the inventory. Require every in-scope case to pass on
   every claimed variant, every interface to be bound and every material gap resolved
   before claiming parity. Exclusions narrow the claim. An unknown path stays unknown.
7. With release approval, roll out in stages. Monitor the agreed acceptance
   criteria and restore the previous version if any critical check fails.

This is an illustrative design. No legacy dashboard was executed. All seven
journeys are specified, none verified. Session expiry and provider configuration
remain unresolved. The current planner checks only the server operation selection.
It cannot reconstruct a UI, migrate data or certify application equivalence.
