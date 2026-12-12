---
name: ldl-extract
description: Extract reusable business behavior from an existing library or application into draft Logic Definition Library contracts, evidence and Gherkin scenarios. Use for porting, consolidation or characterizing legacy rules. Excludes installing a published LDL or rewriting the source application.
---

# Extract existing logic into an LDL draft

Start from the requested public operation, feature or business outcome. Preserve the
original source. Work in a separate draft directory in the project. If the request
covers a large codebase, inventory its entry points first, group by domain and module,
then work through bounded groups with a coverage ledger. Identify missing or inaccessible
sources explicitly. Never assume permission to copy third-party code or publish output.

## Extract a whole application

When the scope is an application, emit a proposed release-level application
profile alongside the library drafts. Inventory supported variants, roles,
screens, routes, commands, APIs, jobs, schedules, events and recovery paths.
Give each surface a stable ID. Record every item as in scope, unresolved or
explicitly excluded with a reason. Include inaccessible paths in the ledger.

For each user-facing surface, write a short UX brief as you would for a
designer. Identify the audience, purpose, information priorities, related
facts, inputs and actions. Explain what context people retain when navigating
or recovering from errors. Link actions to journeys. Keep screenshots and
widget details in private evidence. Flag inferred intent for owner review.

Map each journey to observable states, actions, effects and failures. Declare
roots per deployment target. Stop at remote interfaces and describe both
sides, including authorization and error mapping. Keep privileged operations
on their owning target. Capture storage ownership, migration, accessibility,
deployment constraints and rollback requirements where relevant.

Derive cross-target Gherkin cases as well as individual operation cases.
Report specified and verified coverage separately per variant. Unknown
behavior, missing bindings or unverified journeys prevent a full parity claim.
See [the application draft](references/draft.md) for the handoff fields.

## Trace before proposing rules

For both libraries and applications, inventory the original tests before
generating probes. Expand fixtures and parameter rows. Account for every
assertion, including skipped, indirect and negative checks. Preserve a stable
source identity, expected result, actual observation and evidence for each.
Follow the [coverage ledger](references/draft.md) even when a harness is easier
to run than the original tests.

For an assertion without a rule, propose a draft requirement or constraint.
Test the boundary and counterexamples. Separate conditions from validation
timing, precedence and failure effects. Never infer an exclusive limit from
a single accepted value. For stateful cases use ordered steps, fixture aliases,
intermediate observations and explicit restart or resume boundaries.

1. Record the input revision, selected roots and configuration variant. Read the public
   interface, representative callers, tests and relevant requirements. Trace branches,
   imports, injected services, generated mappings and handlers. Follow data access into
   mappings and migrations where available. Report unresolved dynamic dispatch.
2. Characterize the original through its existing tests or a small isolated harness.
   Use synthetic inputs and doubles for time, randomness, network, data and external
   writes. Do not use production data, contact live providers or invoke unknown hooks.
   Label evidence as specified, tested, observed, inferred or disputed. Record commands
   and results. Static inspection alone cannot establish runtime equivalence.
3. Write the behavioral contract using [the draft format](references/draft.md).
   Separate business policy from application plumbing. Include supported inputs, outputs,
   units, nulls, error precedence, effects and prohibited calls. Keep behavior independent
   of implementation language unless a specific technology is genuinely required.
4. Use an inert domain and optional module for shared resource names. A function answers
   one focused question. A process owns one invocation through completion, even when
   async. A workflow exposes individual commands and resumable state. Map actual
   transitions, failure handling, command IDs, event contracts and version assumptions.
   Distinguish a state transition loop from a recursive dependency.
5. For each function, process and workflow step record direct resource access separately
   from calls. Resolve applicable database schemas, tables, views, columns including
   predicates and joins, reads versus writes, and procedure parameters and results.
   Record provider effects separately from caller privileges. Include operations and
   fields for non-database resources. Unknown access is a blocker for adoption. Never
   replace missing evidence with an empty list or a wildcard.
6. Give each rule and case a stable ID. Capture ordinary, edge, invalid, permission,
   failure and retry paths as applicable. Render draft Gherkin from those cases. Preserve
   observed anomalies as disputed examples until a business owner resolves them.
   Never make code behavior the intended policy merely because a test passes.
7. Replay the original against the selected cases when safe. Compare results, errors,
   interaction order, absent effects and state changes. Disclose skipped probes and
   branches lacking evidence. If a target implementation exists, run the same cases
   against it independently. Never change an expected outcome to fit either side.

## Hand off for review

Deliver the draft document, derived features and evidence ledger together. Summarize
unmapped assertions, untested requirements and missing validation branches. Report
coverage, unresolved dependencies, conflicts, compatibility limitations and the decisions
needed for promotion. Re-extraction must preserve stable IDs and reviewed edits. Show a
diff and retire removed cases explicitly. Leave incomplete work marked Draft. Publishing,
creating credentials and replacing the original implementation are outside extraction.
