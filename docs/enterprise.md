# From existing code to an application feature

LDL-1 · F-005 · F-006 · [Decision 0010](decisions/0010-skills.md)

A team asks its development agent to “show the status and latest note on the review
dashboard.” The installed sales skill recognizes the feature. It points the agent to
`sales.reviews.summary`. The agent compares the request with the existing code and
adds that single root to the application manifest. The Resolved LDL includes both
readers and their database access. The agent checks the target, prepares approved
dependencies and verifies the database binding. The translator writes the brief and
four Gherkin scenarios. The agent updates the application and binds the tests.

## When the dashboard starts accepting edits

Compare the two [governed targets](adoption.md) before changing the
dashboard. The reader needs no audit grant. Editing a review introduces
a write and an audit obligation. Inspect the lock, both policy origins
and the permitted effects. Have the consumer decide how to handle audit
outages, retries and confidential values.

In the example, an outage rejects the write and a replay produces no
second audit entry. Verify those outcomes with the separate runner.
The PowerShell pilot below exercises the original sales fixtures.
Keep its pins separate from the audited variant.

## Who does what?

| Stage | Input | Output | Owner |
| --- | --- | --- | --- |
| Extract, if needed | Existing source, callers, tests and requirements | Draft rules, cases and evidence with unresolved questions | Library author with `ldl-extract` |
| Publish | Reviewed Git revision and publisher test evidence | Immutable LDL release, catalog and library-specific skill | Publisher build |
| Discover | Existing code or new requirements, installed skill and project policy | Candidate entry points and rationale | Consumer agent |
| Select | Approved roots, bindings and target | Updated application manifest | Consumer agent and reviewers |
| Resolve | Manifest and pinned releases | Resolved LDL per target and candidate lockfile | Resolver |
| Validate | Selected constraints, access and installed packages | Compatibility report with paths to conflicts | Resolver and consumer agent |
| Prepare | Approved dependency changes and resource mappings | Updated packages and bindings checked against the plan | Consumer agent |
| Translate | Compatible Resolved LDL and target conventions | Implementation brief and generated Gherkin | Deterministic translator |
| Implement | Brief, feature files and existing application conventions | Native code and test adapters | Consumer agent and reviewers |
| Verify | Pinned inputs and reviewed source | Test results and receipt | Application build and CI |

## Extract an existing library

Install the [extraction skill](../skills/ldl-extract/SKILL.md) in the source project.
Ask the agent to [convert a library](https://ldlspec.com/#extraction) at a chosen revision. For example, ask it to extract the quote calculation and approval command,
trace the data they touch and identify behavior the tests leave ambiguous.
The [draft format](../skills/ldl-extract/references/draft.md) shows how to retain
case identities and separate evidence from contractual promises.

The LLM reads each test and its helpers directly. It inventories every
in-scope assertion and parameter row before adding probes. Existing test
runners can supply independent evidence when available. A missing runner
leaves execution unverified and does not block drafting.
The [extraction and coverage example](behavioral-contracts.md) shows how to
account for an assertion that exposes a missing or disputed requirement.

A discrepancy at a boundary is a decision for the rule owner. For a requirement
that says “at least 100” and an implementation that returns false for 100, preserve
the observed outcome, the written rule and the test that distinguishes them. Keep the
case disputed until reviewed. Never silently promote legacy defects. If the source
only reveals a procedure call, list the known parameters and record unknown effects.

## Publish and discover

Run `ldl init --workflow publish` in the library project. Ask the agent to
work from requirements or a reviewed extraction draft. Keep the complete authored
library in publisher-controlled Git. The proposed publisher
build validates rule coverage and resource declarations, runs independent conformance
harnesses, then emits a release and a discoverable skill per library or bounded domain.
The skill contains typical feature phrases, exclusions, a catalog of stable IDs,
the approved Git source and revision, retrieval instructions, integrity information,
tool requirements, manifest conventions and update steps. For a large catalog put
detailed indexes in on-demand references.

Enterprises can bundle reviewed snapshots for offline use or publish a thin skill
that retrieves a pinned artifact. In the latter case, use the existing Git identity,
fetch the exact revision into a separate cache and verify its digest against a trusted
release record. A CLI descriptor can point to an approved GitHub release or internal
mirror and pin version, OS, architecture and digest. Verify before execution. A skill
cannot authorize a download or install by itself. Do not download a moving latest
release during a build. This pilot bundles PowerShell scripts and needs no LDL CLI.

Install the approved skill folder in the consumer repository's agent skill directory.
For Codex the project location is `.agents/skills/<skill-name>/`. Review changes to
the skill and its scripts like other build inputs. Avoid embedding bearer tokens or
personal endpoints. Local snapshots avoid any Git access during translation.

Discovery is advisory. For required rules the enterprise also needs a machine-checkable
policy, such as a mapping from a tagged application feature to required root IDs.
Check the manifest and bindings against that mapping in CI. A manifest check alone
cannot prove that newly written code uses a rule correctly. Keep application-level
tests that exercise the actual route and prevent silent bypass.

## Translate into the consumer project

A production manifest identifies sources and pins, targets, public roots, consumer
bindings, managed paths and the translator version. The [example](examples/consumer.ldl)
uses a bundled source and one target. The [selection algorithm](selection.md)
determines exactly what the agent sees. The brief records each operation, calls,
rules, resource scope and test IDs. Gherkin is the default acceptance artifact.
Translation may use data-driven renderers for known case forms. Reject unsupported
forms explicitly. Never invent an expected outcome during translation.

| Artifact | Editable source | Review rule |
| --- | --- | --- |
| Publisher rule and case | Versioned LDL | Correct the publisher input and issue a new version |
| Application manifest | Application repository | Review changes to roots and approved bindings |
| Generated brief and features | Pinned release plus manifest | Regenerate together and check for drift offline |
| Native step bindings | Application tests | Compare real results, failures and interactions against the locked expectations |
| Application-specific scenarios | Application's own requirements | Keep separate from generated library conformance |

Keep generated LDL cases in a dedicated location such as `ldl/generated/sales/`.
AA-SDLC's Confluence-owned `features/` tree and its provenance checks continue
unchanged. Configure the host runner to include both locations. An adoption story
can link a business scenario to the stable LDL tags. A publisher case remains the
source of truth for its expected result.

Carry the qualified library identity, release digest and stable operation/case tags
through the report. A runner must fail on missing, duplicate, ambiguous, skipped or
unbound cases. Run each scenario independently with fresh doubles, including duplicate
delivery and replay cases. Never implement a step by returning the example's expected
answer. A successful parse checks syntax. Only execution through the host adapter
checks implementation behavior.

## Run the example

From the project root using PowerShell 7, run the following commands.

```powershell
$reader = if ($IsWindows) { '.build/ldl.exe' } else { '.build/ldl' }
go build -o $reader .
$env:LDL_CLI = (Resolve-Path $reader).Path
./build.ps1 -Lint
$bundle = './.build/ldl-skills/ldl-sales-reviews/bundle'
& "$bundle/Convert-ReviewLibrary.ps1" -Manifest ./docs/examples/consumer.ldl -OutputDirectory ./.build/dashboard
& "$bundle/Convert-ReviewLibrary.ps1" -Manifest ./docs/examples/consumer.ldl -OutputDirectory ./.build/dashboard -Check
./test.ps1
```

Review [the generated brief](examples/generated/implementation.md) and
[the feature file](examples/generated/reviews.feature). To refresh the tracked example
after a deliberate change, use the translator with `-OutputDirectory docs/examples/generated`
and review the diff. The normal build only checks these tracked files.

The [publisher script](../scripts/Export-ReviewSkill.ps1) builds an offline example
from an [instruction template](../scripts/reviews.skill.in). The [translator](examples/Convert-ReviewLibrary.ps1)
understands the review fixtures only. There is no general code generator, autonomous
installer, live database integration or production policy engine in this demonstration.

## Trace

F-005-01 covers discovery and manifest adoption. F-005-02 and F-005-03 cover deterministic
translation and read-only verification. F-005-04 needs independent native runners.
F-006-01 and F-006-02 cover conflicting extraction evidence and opaque dependencies.
