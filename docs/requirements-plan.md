# Requirements and governance implementation plan

**12 of 12 LDL items implemented locally.** This covers the LDL work in
the eleven-item handoff against v0.8.1 and the library browser. Shared
items count only the LDL portion. Consumer migration, historical approvals,
runner execution, publication and release remain outside this checklist.
Start with [scenario review](requirements.md) or the [traceability walkthrough](traceability.md).

Keep reviewed TON in Git as the source. Agents propose edits through the
same guarded editor as the CLI. Generate Gherkin and Markdown from validated
snapshots offline. Retain the [spec headers and key registry](decisions/0020-entity-keys.md),
[session boundaries](decisions/0021-workspace.md), optional [rule wording](ton.md#requirement-wording)
and existing case translation. Keep generated files out of the authoring path.

## P0 delivery sequence

- [x] **1 · LDL · Lightweight authoring.** Add a feature profile for human,
  process and agent behavior. Test an empty feature, optional prose rules,
  scenarios and separate concrete cases with mandatory non-test sources.
  Exercise both editors, indexing, preview, rollback and key reissue without
  requiring signatures, validations, operations, tests or historical evidence.
- [x] **2 · LDL · Review lifecycle.** Validate mixed Draft, Approved and Retired
  scenarios in one source. Preserve public IDs through retirement and key changes.
  Record ticket and approval references, reasons and replacement links. Reopen
  before revising approved content. Require a separate approval change.
  Test invalid transitions, stale approvals, editing shared context, missing
  and duplicate selections, and invalid records outside the selected ticket.
- [x] **3 · LDL · Faithful identity.** Preserve titles, descriptions, ordered tags,
  source order and relative paths. Keep public feature and scenario ID tags
  independent of local keys. Add configurable tag groups and test exactly one
  AA executor alongside governance tags without embedding AA policy in LDL.
- [x] **4 · LDL · Gherkin structure.** Share Background and keep each authored
  Given, When, Then, And and But in order, including missing Given or When
  and repeated pairs. Add Scenario Outline and ordered Examples with escaped
  pipes, backslashes and line breaks. Test parsed steps and expanded examples.
- [x] **5 · LDL · Strict export.** Select approved IDs explicitly or export
  all approved scenarios. Compare ordered source, selected, omitted and emitted
  IDs with reasons. Fail before writing on unsupported data, loss, duplicates,
  unapproved choices or empty selection. Verify parser round trips and preserve
  lenient prose behavior and case translation with regression tests.
- [x] **6 · LDL portion · Workspace generation and drift.** After 1–5, LDL
  resolves an explicit file and ticket selection, validates every source and
  rejects duplicate identities, unsafe paths and portable path collisions
  before staging any writes. Record source revision, digests, approval state,
  selection and output hashes in a deterministic ownership manifest. Test
  offline read-only checks for missing, changed, unexpected, stale and newly
  unapproved output. Reconcile obsolete owned files only when their old hashes
  match. Protect unrelated and locally edited files. Test interrupted saves.
  AA owns mapping ticket IDs, tag policy, provenance conventions, CI wiring
  and runner execution. The consumer chooses the managed output root.

## P1 follow-through

- [x] **7 · LDL · Typed relationships.** After identity and workspace scope
  settle, qualify by durable document and public entity identity. Validate
  doctrine constrains requirement, decision establishes policy, policy governs
  scenario, scenario verified by case and case has evidence. Return direct
  incoming and transitive impact paths. Test duplicate local names, ambiguous
  or broken targets, traversal bounds, cycles, rename and key reissue.
- [x] **8 · LDL · Structured tenets and doctrines.** Accept existing strings
  and records with stable ID, statement, rationale, status, evidence, decisions
  and retirement history. Test mixed input, preserved advisory versus mandatory
  semantics and an AA opinion mapped to rationale, alternatives and review
  questions before deciding whether it needs another type.
- [x] **9 · LDL · Decision amendments.** Preserve accepted text, number, date
  and ticket. Distinguish full supersession, targeted amendments, clarification
  and dependency. Test missing successors and cycles. AA decision 0022 changes
  only full-suite timing in 0021. Unaffected obligations must still resolve.
- [x] **10 · LDL · Safe creation.** Build on 1 and existing workspace saves.
  Preview CLI and MCP creation in an allowed empty folder, allocate the header,
  IDs and keys, validate, register in the session and exercise immediate edits.
  Cover read-only scope, escaping paths, collisions, races, no overwrite,
  abandoned previews and first-file bootstrap. Creation is immediate on
  confirmation. Undo applies to subsequent staged edits.
- [x] **11 · LDL portion · Human documentation.** Implement a
  deterministic Markdown renderer. Check anchors,
  status, provenance, decision links, rationale, retirement and amendment
  history. Check cross-links and unchanged second renders. AA owns templates,
  navigation and publication.

## Additional LDL CLI work

- [x] **12 · LDL · LibraryImport.** Browse a local library recursively.
  Show file checkboxes and a selection count and list in a second pane.
  Copy confirmed selections to the current project or `--targetdir`,
  preserve relative paths and original bytes, and prevent overwrites.
  Test cancellation, invalid documents, linked paths and collisions.

The [import browser](cli.md#import-a-library) supports arrow keys, Space,
review and confirmation, and numbered input in noninteractive terminals.
Run `go test ./src/cli -run 'TestImport|TestLibraryImport'`. A Windows
pseudo-terminal check also exercised folder collapse, selection and copy.
The copied file matched its source byte for byte.

## First local slice

- [x] Draft a feature, add a requirement without a case and stage a scenario
  through MCP. Check the saved result and stable keys through the CLI.
- [x] Export an approved scenario with Background and tags alongside an
  excluded draft and retained retirement. Check deterministic bytes, explicit
  selection and failure without writes. Exercise the existing exporter too.
- [x] Document the profile, commands, safety boundaries and verification.

### Local evidence

The [walkthrough](requirements.md) and [tests](../src/cli/requirements_test.go)
cover the first slice in `63efb53`. Run `go test ./src/cli -run TestRequirements`.
Editing tests exercise the shared CLI and MCP handlers on temporary files,
including undo, save, stale revisions and source links. The round-trip test
checks the approval boundary, ordered steps and tag policy. Strict export
tests compare exact bytes and check that rejected inputs leave no output.

For an additional local check, parse the AA feature files with Cucumber
Gherkin 43.1.1. Project each ordinary scenario into temporary TON with
synthetic ticket and approval values, export with `--strict` and the three
executor tags, then parse again. Compare titles, description lines without
indentation, public IDs, ordered tags, shared Background and step sequences.
The first comparison passed for 839 ordinary scenarios across all 94 features,
including the 63 under `@cli`. F-046 showed that a feature description may
start with “When”. The regression test keeps this text as prose.

The [outline tests](../src/cli/requirements_examples_test.go) cover individual
CLI cells, typed MCP tables, escaping, approval safeguards and rejected input.
Run `go test ./src/cli -run 'TestOutline|TestRequirements'`. The second
local comparison included both outlines and all 841 public scenario IDs.
Cucumber expanded the 94 features into 853 instances. Their names, ordered
tags and step text matched. All 12 archived retirement IDs remained in the
source reports and out of the emitted features. This used synthetic approval
references and retirement reasons. It checks generation only. Consumer
execution, historical metadata and migration remain separate.

The [workspace commands](requirements.md#generate-and-check-a-workspace)
implement the LDL portion of item 6. Run `go test ./src/cli -run TestFeatureWorkspace`
for validation, selection, stable output, read-only comparison, guarded
pruning and interrupted-write recovery. The consumer integration remains
outside this repository.

### Additional verification

Run `go test ./src/... -run 'TestScenarioArchive|TestTypedRelationships|TestStructuredPrinciples|TestAmendments|TestInvalidAmendments|TestCreate|TestMCPCreate|TestScopeCreation|TestMarkdown'`.
The [checkpoint example](examples/checkpoints.governance.ton) demonstrates
the 0021/0022 timing change using synthetic references. The walkthrough
exercises all five relationship types and generates linked Markdown.
The compiled stdio server also passed a first-file preview, creation,
staged edit, lookup, validation and save in an empty directory.

## Consumer acceptance outside LDL

Read-only AA snapshot `2c4c073`. Compare `cli/init` (F-006, executor and
Background), `framework/check-currency-before-starting` (F-019, repeated
pairs), `framework/requirements-are-gherkin` (F-037, retired records and
Given/Then), `framework/whatsnext` (F-045, outline) and
`framework/checkpoint-full-suite` (F-094, no Background) with their
knowledge pages. Include F-085 for the second outline and F-034, F-063 and
F-086 for missing Given. Use temporary inputs. Never edit consumer fixtures.

The handoff reports 608 of 841 scenarios preserved by the old exporter,
233 reduced to comments and 828 preserved after normalization. Treat those
as baseline observations. The migration gate is 94 feature identities,
841 approved IDs, 12 retained retirements excluded, 86 Backgrounds covering
759 scenarios, 305 scenarios with extra tags and all 63 CLI scenarios
selected and executed by AA. Verify independently before claiming parity.

Leave historical scenarios in Draft until approval is established. When
the retirement reason is missing, cite the source with `Not recorded`
as the reason. Consumers select executor groups, verify the reviewed
revision behind `--revision` and own the output directory. LDL supplies
the renderer, source digests, drift checks and guarded pruning.
