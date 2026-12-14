# Extraction output

Write UTF-8 TON with `=` assignments. Keep rationale in comments and actual
requirements in rules, cases or validations. Preserve existing comments in place.
Write `specVersion` first. Use `"1.0"` without entity keys or `"1.1"`
with `entityKeys`. Check a complete draft with `ldl read FILE` before review.
Keep source paths, revision, ownership and private evidence in a separate local ledger.
Remove secrets and identifying records from all samples.

Preserve assigned keys through reordering. In keyed drafts use a leading
`#` for references in prose. Link each test to an existing source entry,
such as a requirement (`#RQ1`) or operation (`#OP1`). Verify that the
entry exists in this file. Keep the source ledger separate from portable
IDs. Preserve the original implementation's observed outcome when proposing
a different policy and record the reason for the change.

## Requirement wording

Prefer a Gherkin step block in each rule value. Use a TON multiline
string so the scenario can be generated without interpreting prose.

```ton
rules = {
  R1 = """
    Given a task list with two entries named "Review"
    When the user removes the second entry
    Then the first entry remains in its original position
    """
}
```

Keep explicit examples and their source links. Prose remains valid.
The choice of wording has no effect on the specification version.

## Application draft

Use an application profile with identity, version, status, library pins,
targets, interfaces, surfaces, journeys, constraints and coverage. Each
target lists its own roots and required bindings. Each interface names its
caller, provider, operation and contract. Each journey links a surface to a
precondition, expected state, effects and applicable library cases. Link
private evidence by stable ID. Keep unresolved and excluded items explicit.
Use separate draft documents for the reusable behavior below.

For a user-facing surface, an optional `uxIntent` records `actors`, `purpose`,
`information` and `actions`. Give each action an ID, its available state, the
intended outcome and a journey reference. For example, `retry` in `unavailable`
lets a reviewer request the same review again while keeping stale notes hidden.
Link to the offline journey and its recovery outcomes. Leave the presentation
and choice of controls to the destination agent.

## Draft document

```ton
{
  specVersion = "1.0",
  format = "ldl-draft/3",
  id = "example/eligibility",
  version = "0.1.0",
  license = "illustrative-only",
  status = "Draft",
  dependencies = [],
  // Keep this boundary case when changing the minimum.
  domain = {
    name = "eligibility",
    definitions = {
      qualifies = {
        kind = "function",
        operation = "qualifies(points) -> boolean",
        calls = [],
        access = [],
        rules = {Q1 = "A balance of at least 100 points qualifies."},
        cases = [
          {id = "boundary",scenario = "Qualify at exactly 100 points",rule = "Q1",args = [100],result = true}
        ]
      }
    }
  }
}
```

This small example illustrates shape only. Replace its values with evidence. Use
`access = null` with an unresolved ledger entry for opaque access, and `access = []`
only for confirmed absence of direct use. Example direct access to a table follows.

```ton
{resource = "loyaltyDb",schema = "rewards",table = "Balance",action = "select",columns = ["tenantId","accountId","points"],scope = "currentTenant"}
```

## Derived scenario

```gherkin
@ldl @draft
Feature: Reward eligibility

  @eligibility.qualifies.boundary @rule.Q1
  Scenario: Qualify at exactly 100 points
    Given a balance of 100 points
    When eligibility is evaluated
    Then the account qualifies
```

## Evidence ledger

Write the ledger directly from the source and link it to portable cases.
For example, suppose a test passes a padded string to a helper. Reading the
helper shows that it compares the returned text exactly and checks that
the store received no writes. Preserve both assertions.

```ton
{
  revision = "illustrative-revision",
  test = "review.preview_preserves_note",
  row = "padded",
  origin = "sourceTest",
  execution = "unverified",
  assertions = [
    {id = "note-text",expect = {result = "  Call  "},case = "preview.padded",rule = "R1",disposition = "mapped"},
    {id = "read-only",expect = {writes = []},case = "preview.padded",rule = "R2",disposition = "mapped"}
  ]
}
```

If the helper is unavailable, mark its assertion unresolved and explain
what evidence is missing. If a policy suggests another boundary, label the
new case `proposed` and cite the policy separately. Never treat static
interpretation as a runtime observation.

Record the revision, test symbol, fixture or row key and assertion identity.
Map each source assertion to a stable case and rule or condition. Label each
row mapped, disputed, unresolved or excluded. Require a reason for every
unmapped row. Keep generated probes separate from source expectations.
Report duplicate or missing rows and reverse gaps from requirements to cases.
Do not claim complete coverage while in-scope gaps remain.

Give each behavioral constraint an ID and subject. A validation references
the condition and specifies phase, order, error, stopping behavior and effects.
Distinguish preconditions, successful postconditions and invariants. Record
typed values without coercing date-like strings, nulls or missing fields.

For a journey, name the initial state, actor, ordered step IDs, action inputs,
created aliases, targets and expected observations. Describe rejected writes,
state after errors and required lifecycle events. Keep expected results outside
the implementation. Report the boundary actually exercised by each adapter.

For every rule and case identify the source revision and symbol, test or requirement,
evidence class, observed outcome, unresolved questions and verification result. Separate
the behavior currently observed from the behavior proposed for approval. For example,
if a requirement says “at least 100” but the implementation uses a strict comparison,
record both results at 100 and leave the intended result disputed. Do not publish
contradictory cases as conformance tests.
