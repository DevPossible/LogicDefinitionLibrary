# Author LDL in Text Object Notation

LDL uses [TON](https://tonspec.com/) for the documents people and agents edit.
An authored document is one UTF-8 object. Use `=` for assignment, commas
between fields and quoted names for keys containing punctuation. Use `//` or
`/* ... */` for rationale. Triple quotes let a rule span several lines.

For lossless transport or a new editable library, see
[combining documents](composition.md).

## Filenames

Save LDL documents with the `.ldl` extension and UTF-8 TON content.
Examples include `discount.ldl`, `checks.requirements.ldl` and
`sales.governance.ldl`. Use `.workspace.ldl` for a workspace manifest
and `.bundle.ldl` for a portable bundle. The CLI's built-in TON schemas
remain `.ton` files. Generated feature files, locks and reports keep
their own extensions.

Older `.ldl.ton` and `.ton` documents still work. A rename alone leaves
the file digest unchanged. Update exact source paths, workspace filters
and any author schema that checks filenames. Review changed bytes before
refreshing pins in downstream consumers. Keep published bundles intact.
For a gradual migration, include both `*.ldl` and `*.ton` in folder filters
and avoid loading two copies of one identity.

## Specification versions

Put `specVersion` first inside the root object of every LDL file. Comments
may precede the header. Use a quoted string so a decimal parser cannot turn
`"1.0"` into `1`.

| First property | When to use it |
| --- | --- |
| `specVersion = "1.0"` | The document has no `entityKeys` registry. |
| `specVersion = "1.1"` | The document carries an `entityKeys` registry. |

The `format` selects a profile such as `ldl-draft/1`. The publisher's
`version` identifies a specific library release. The CLI release and the
TON module version have separate lifecycles. Each document declares its own
specification, including an inline governance library. A 1.0 manifest can
pin both 1.0 and 1.1 libraries.

**Migration from unversioned drafts is a breaking change.** Work on a copy.
Add the matching header to each document and run `ldl read FILE`. Missing,
misplaced, unsupported or mismatched headers fail validation. To introduce
keys into a 1.0 document, [preview a reissue](editing.md#reissue-keys).
The first allocation updates the header and registry together. Changing
the header alone cannot migrate the file. Review updated hashes before
refreshing pins and regenerating outputs.

## Requirement wording

**LDL authoring tenet.** Authors SHOULD write each behavioral requirement
as a basic Gherkin scenario so a tool can generate a `.feature` file
mechanically. This is a strong recommendation. Authors MAY use plain
language or another form when it communicates the requirement better.
Tools MUST accept otherwise valid requirements regardless of wording.

Use the rule ID as the scenario identity. Write the steps in the existing
rule string, one per line. Start with `Given` for context, `When` for
the action and `Then` for the observable outcome. Continue a group with
`And` or `But`. Keep values, errors and source links in the concrete cases.

```ton
rules = {
  D3 = """
    Given a valid price in cents
    When the discount rate is zero percent
    Then the amount saved is zero cents
    And the original price is unchanged
    """
}
```

The [exporter](cli.md#export-requirement-scenarios) copies the steps in order.
The scenario starts with `Scenario: D3` and the feature heading carries the
library ID and version. Authors write only the steps in the rule string.
Treat their content as contract data. Preserve the reviewed status of each
requirement.

Plain prose, incomplete steps and mixed styles in one library remain
valid. Wording alone MUST NOT block validation, editing, resolution,
translation, verification or adoption. Keep all linked cases regardless
of wording. The same guidance applies to both specification versions.
It introduces no new profile, key or version requirement.

## A complete function

Save this as `qualifies.ldl`. The last case deliberately passes an
invalid value to exercise the error contract.

```ton
{
  specVersion = "1.0",
  format = "ldl-draft/1",
  id = "example/eligibility",
  version = "1.0.0",
  license = "illustrative-only",
  dependencies = [], requires = [], access = [], calls = [],
  operation = "qualifies(points) -> boolean | error",
  rules = {
    Q1 = """
      Given a nonnegative integer points balance
      When eligibility is checked
      Then the result is true at 100 points or more
      And the result is false below 100 points
      """,
    Q2 = "Return RANGE for a negative or non-integer balance."
  },
  cases = [
    // The first two cases catch a change from >= to > at the threshold.
    { id = "below", rule = "Q1", args = [99], result = false },
    { id = "boundary", rule = "Q1", args = [100], result = true },
    { id = "negative", rule = "Q2", args = [-1], error = "RANGE" }
  ]
}

#! {
  /cases/*/args = array(count(1)),
  /cases/*/args/* = number(required)
}
```

Run `ldl read qualifies.ldl`. The command checks the structure and
prints the data as JSON for an adapter. Change `[99]` to `[]` to see an
error at `/cases/0/args`. Restore the original file. A minimum of zero in
the schema would exclude the negative test, so the business limit belongs
in Q2. Keep the timing and consequences of application checks in
[behavioral constraints and validations](behavioral-contracts.md).

## Three layers of checking

1. **TON syntax and shape.** The CLI uses the [DevPossible Go reader v1.1.0](https://github.com/DevPossible/devpossible-ton/tree/src/Go/v1.1.0/src/Go)
   in strict mode, with a nesting limit of 64. It rejects duplicate names,
   including case variants. The `format` field selects a bundled schema.
   Author [schema blocks](https://tonspec.com/schema-definition) and inline
   types can add checks. They cannot disable the built-in rules. No external
   schema is fetched. Write values explicitly. Defaults that change the document
   fail validation.
2. **LDL semantics.** For local pure functions run `ldl validate` against a
   manifest. This also checks unknown fields, hashes, identities, cycles,
   aliases, argument counts, case IDs, rule coverage and exactly one result
   or error. `ldl read` alone does not perform these graph checks.
3. **Observed behavior.** Run the actual cases in each implementation.
   Schema validation cannot establish that the code handles a one-cent tie
   correctly. See the [.NET and JavaScript exercise](portability.md).

| Authored document | Format | Example |
| --- | --- | --- |
| Project manifest | `ldl-consumer-draft/1` | [Pricing](examples/discount.consumer.ldl) |
| Workspace | `ldl-workspace-draft/1` | [Scoped queries](editing.md#workspace-queries) |
| Ordered changes | `ldl-changes-draft/1` | [Batch edits](editing.md#rename-and-batch-edits) |
| Pure function | `ldl-draft/1` | [Rounding](examples/round.ldl) |
| Domain library | `ldl-draft/3` | [Checkout](examples/checkout.ldl) |
| Pilot bindings | `ldl-bindings-draft/1` | [Review permissions](examples/consumer.ldl) |
| Application and UX | `ldl-application-draft/1` | [Review dashboard](examples/dashboard.application.ldl) |
| Acceptance and evidence | `ldl-acceptance-draft/1` | [Task list](examples/tasks.acceptance.ldl) |
| [Feature requirements](requirements.md) | `ldl-requirements-draft/1` | [Project bootstrap](examples/bootstrap.requirements.ldl) |
| Governance | `ldl-governance-draft/1` | [Sales policies](examples/governance.ldl) |
| Consumer governance | `ldl-governance-consumer-draft/1` | [Review edits](examples/reviews.governance.ldl) |
| Exception review | `ldl-governance-exceptions-draft/1` | [Consumer approval](#consumer-governance) |

The source CLI supports `read` for every profile. Domain, bindings, application
and acceptance drafts have structural checks. The sales pilot adds PowerShell checks.
Only the first two participate in the Go function dependency resolver.

## Governance records

Policies, decisions and guidance may include a `source`, `rationale` and a
list of `links`. The scoped report carries these values for reviewers.
Use `always` in `appliesTo` for an unconditional record. An unrelated
target label or exclusion cannot remove that obligation.

Use a standalone library with `id`, exact `version`, `license` and `status`
(`Draft`, `Approved` or `Retired`). Supply all six named collections. Use
empty objects for collections you do not need. IDs start with a letter or
underscore and continue with letters, digits, underscores or hyphens. They
must be unique across collections even if case differs. References match exactly.

| Collection | Contents |
| --- | --- |
| `tenets` | Principles, each keyed by ID |
| `doctrines` | Product commitments, each keyed by ID |
| `decisions` | Title, status, context, alternatives, decision, consequences and optional history fields |
| `policies` | A mandatory `requirement`, `appliesTo` labels and optional `requires` resource names and `decisions` IDs |
| `guidance` | A `recommendation` and its `appliesTo` labels |
| `guidanceSets` | Lists of policy, guidance or nested set IDs |

The [governance profile](traceability.md) accepts a string or a structured
record for each tenet and doctrine. A record requires `statement`, `rationale`
and `status` (Draft, Approved or Retired). Optional `evidence` and `decisions`
hold lists of references. Retired entries require `reason` and `retiredOn`
(YYYY-MM-DD) and may name a same-kind `replacement`. A policy may record
`alternatives` and a `reviewQuestion` alongside its rationale.

Record a revised decision under a new ID. A `proposed` successor leaves
the original in effect. For full `supersedes`, update policy references
when the successor becomes `accepted`. A targeted `amends` or `clarifies`
needs `scope` and preserves references to the original. Use `dependsOn`
for a list of prerequisite decisions. Accepted partial changes and dependent
decisions require `number`, `date` and `ticket`. See [the timing amendment](examples/checkpoints.governance.ldl).
The reader rejects competing accepted successors,
missing references, repeated set members and cycles. It checks one file at a
time. It cannot establish who authorized a decision or compare revision history.

## Consumer governance

An [adoption manifest](examples/adoption/edit.ldl) uses
`ldl-adoption-draft/1` and pins the domain library, consumer assignments,
bindings and optionally an application. The [walkthrough](adoption.md)
describes label inference, the exception review hash and the generated
lock, fingerprint and observation formats. Use `reviewQuestion` on a
policy to flag unresolved prose for its owner.

The [review example](examples/reviews.governance.ldl) describes one target.
Pin each local library in `sources` by ID, version, relative path and SHA-256.
An optional `inline` library uses the same schema and is covered by the
consumer file's hash. Attach sets as `owner/library@version#set` to ordered
`scopes` from organization through application, library, domain, module and
definition. Levels may be skipped. The last ID must equal `target`.

List applicable action, surface and resource labels in `labels` and known
absences in `excluded`. A match on any label selects a record. An undecided
mandatory label with no match blocks validation. All selected policies apply
together. Compare `requires` and `forbids` with the consumer's `resources`.
Names never confer permissions. Review conflicting prose separately.

Each evidence entry names the qualified policy and a case. Use `declared`
until execution or review. For `executed` or `manual`, supply an `observation`
reference and a `result` of `pass` or `fail`. The CLI checks declarations and
reported outcomes. It cannot authenticate the author or run the cited tests.

Only the consumer can supply a [separate exception file](cli.md#review-inherited-obligations)
with `format = "ldl-governance-exceptions-draft/1"`, the exact `target`,
`manifestSha256` from the plan and an `exceptions` array. Each entry needs a
qualified `policy`, `reason` and `approvedBy`. A waiver covers just that policy
on that target, stays visible in the report and expires on any manifest change.
Treat this file as a trusted review input. A name alone cannot prove approval.

## Preserve comments and evidence

The `read` command leaves source files unchanged. Use the original text
for [editing and key reissue](editing.md). The JSON returned by `read` and the generated `resolved.json`
carry data only. They omit comments, type annotations and schema declarations.
Use ordinary named objects and arrays. Avoid class tags and anonymous child
objects. LDL rejects those and `undefined` to prevent ambiguous projections.
Use `null` for a deliberate null value. Quote exact decimal strings and
identifiers when numeric conversion would lose information.

Hashes cover the **original bytes**, including comments, schemas and line
endings. A comment-only edit preserves the projected data but changes its
source hash. Keep published snapshots immutable. Review changed sources,
refresh pins intentionally, and translate into a new directory. Never replace
authored TON with JSON from an adapter.

## Move a v0.7.0 project

1. Work on a copy of the reviewed source set. Put `specVersion = "1.0"`
   first inside each document's root object. If the document already has
   `entityKeys`, use `"1.1"` instead. Comments may precede the root.
2. Check each document with `ldl read FILE`. A function case with a valid
   existing `rule` already names a source. Link any remaining tests to an
   appropriate source for their profile. See [test sources](editing.md#test-sources).
3. To issue keys for an eligible draft, preview `ldl reissue-keys FILE` and
   apply the reviewed result. An unkeyed source can stay on 1.0. Gherkin
   wording is optional in both versions.
4. Review byte changes before refreshing the SHA-256 source pins. Plan
   and translate to a fresh directory, then verify offline and rerun the
   native cases. Keep the previous tool and the corresponding reviewed
   inputs and outputs together. See [release notes](releases/0.8.0.md).

## Move a v0.6.0 project

1. Work on a copy. Rename `ldl.json` to `project.ldl` and function documents
   to `*.ldl`. The parser accepts JSON-style assignments, so source files
   can be converted incrementally. The previous pilot's `consumer.json` also
   needs `format = "ldl-bindings-draft/1"`. Add the
   [specification header](#specification-versions) first in each document's
   root object.
2. Update relative paths. Add comments and schema checks. Run `ldl read FILE`
   on each source. Compare the projected data with the previous contract.
3. Compute SHA-256 over the final LF-encoded files. In PowerShell use
   `(Get-FileHash ./qualifies.ldl).Hash.ToLowerInvariant()`. Update only
   reviewed manifest entries.
4. Run `ldl validate`, `ldl plan` and `ldl translate --out candidate`. Review
   the new `ldl.lock.json`, `resolved.json`, brief and scenarios. Run
   `ldl verify --out candidate --locked --offline` and the native tests.
   Commit the adopted sources, pins and translation together.
