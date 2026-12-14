# Author LDL in Text Object Notation

LDL uses [TON](https://tonspec.com/) for the documents people and agents edit.
An authored document is one UTF-8 object. Use `=` for assignment, commas
between fields and quoted names for keys containing punctuation. Use `//` or
`/* ... */` for rationale. Triple quotes let a rule span several lines.

## A complete function

Save this as `qualifies.ldl.ton`. The last case deliberately passes an
invalid value to exercise the error contract.

```ton
{
  format = "ldl-draft/1",
  id = "example/eligibility",
  version = "1.0.0",
  license = "illustrative-only",
  dependencies = [], requires = [], access = [], calls = [],
  operation = "qualifies(points) -> boolean | error",
  rules = {
    Q1 = """
      For a nonnegative integer balance, return true at 100 points or more.
      Return false below that threshold.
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

Run `ldl read qualifies.ldl.ton`. The command checks the structure and
prints the data as JSON for an adapter. Change `[99]` to `[]` to see an
error at `/cases/0/args`. Restore the original file. A minimum of zero in
the schema would exclude the negative test, so the business limit belongs
in Q2. Keep the timing and consequences of application checks in
[behavioral constraints and validations](behavioral-contracts.md).

## Three layers of checking

1. **TON syntax and shape.** The CLI uses the [DevPossible Go reader](https://github.com/DevPossible/devpossible-ton/tree/3f636bc43cf03f6e727abcd2466793e634da8a82/src/Go)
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
| Project manifest | `ldl-consumer-draft/1` | [Pricing](examples/discount.consumer.ton) |
| Pure function | `ldl-draft/1` | [Rounding](examples/round.ldl.ton) |
| Domain library | `ldl-draft/3` | [Checkout](examples/checkout.ldl.ton) |
| Pilot bindings | `ldl-bindings-draft/1` | [Review permissions](examples/consumer.ton) |
| Application and UX | `ldl-application-draft/1` | [Review dashboard](examples/dashboard.application.ton) |
| Acceptance and evidence | `ldl-acceptance-draft/1` | [Task list](examples/tasks.acceptance.ton) |
| Governance | `ldl-governance-draft/1` | [Sales policies](examples/governance.ldl.ton) |

The source CLI supports `read` for every profile. Domain, bindings, application
and acceptance drafts have structural checks. The sales pilot adds PowerShell checks.
Only the first two participate in the Go dependency resolver.

## Governance records

Use a standalone library with `id`, exact `version`, `license` and `status`
(`Draft`, `Approved` or `Retired`). Supply all six named collections. Use
empty objects for collections you do not need. IDs start with a letter or
underscore and continue with letters, digits, underscores or hyphens. They
must be unique across collections even if case differs. References match exactly.

| Collection | Contents |
| --- | --- |
| `tenets` | Principles, each keyed by ID |
| `doctrines` | Product commitments, each keyed by ID |
| `decisions` | Title, status, context, alternatives, decision, consequences and optional `supersedes` |
| `policies` | A mandatory `requirement`, `appliesTo` labels and optional `requires` resource names and `decisions` IDs |
| `guidance` | A `recommendation` and its `appliesTo` labels |
| `guidanceSets` | Lists of policy, guidance or nested set IDs |

Record a revised decision under a new ID. A `proposed` successor leaves
the original in effect. When a successor becomes `accepted`, update policy
references to the successor. The reader rejects competing accepted successors,
missing references, repeated set members and cycles. It checks one file at a
time. It cannot establish who authorized a decision or compare revision history.

Try [the scoped report](cli.md#inspect-a-governance-set). Scope labels and
resource names are explicit declarations. Application inheritance, trusted
exceptions, cross-library pins and runtime evidence remain on the
[implementation checklist](workspace-plan.md).

## Preserve comments and evidence

The CLI reads source files without rewriting them. Keep the original text
for editing. The JSON returned by `read` and the generated `resolved.json`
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

## Move a v0.6.0 project

1. Work on a copy. Rename `ldl.json` to `ldl.ton` and function documents
   to `*.ldl.ton`. The parser accepts JSON-style assignments, so source files
   can be converted incrementally. The previous pilot's `consumer.json` also
   needs `format = "ldl-bindings-draft/1"`.
2. Update relative paths. Add comments and schema checks. Run `ldl read FILE`
   on each source. Compare the projected data with the previous contract.
3. Compute SHA-256 over the final LF-encoded files. In PowerShell use
   `(Get-FileHash ./qualifies.ldl.ton).Hash.ToLowerInvariant()`. Update only
   reviewed manifest entries.
4. Run `ldl validate`, `ldl plan` and `ldl translate --out candidate`. Review
   the new `ldl.lock.json`, `resolved.json`, brief and scenarios. Run
   `ldl verify --out candidate --locked --offline` and the native tests.
   Commit the adopted sources, pins and translation together.
