# LDL workspace implementation plan and checklist

**55 of 55 complete · 13 December 2026 · [LDL-7](https://devpossible.atlassian.net/browse/LDL-7)**

An author asks an agent to audit every user edit. The agent finds the affected
operations, explains which policies apply, edits only the relevant definitions
and cases, and shows one diff. The author can save or discard the changes.
A consumer can then adopt the reviewed policy version and check the result offline.

**First demonstration** — On a disposable copy of the [discount library](examples/discount.ldl.ton),
add a rule and its case together, preview the change and save. Verify the comment
above the tie cases, the author schema and all unrelated bytes survive. Attempt
to remove the referenced rule and show why the file stays unchanged.

The [0.8.0 release](https://github.com/DevPossible/LogicDefinitionLibrary/releases/tag/v0.8.0)
introduced the workspace. The [0.8.1 patch](https://github.com/DevPossible/LogicDefinitionLibrary/releases/tag/v0.8.1)
pins the stable TON reader. Use the [CLI guide](cli.md) for the shipped syntax.
The owner accepted the tooling. Scenarios and sample product policies remain drafts.

### Verification record

- The release at `cfe10ce` passed the protected build and tag pipelines.
  The original six GitHub downloads and npm archive matched the signed digest.
  The Go suites covered 85.4% of CLI statements and 95.8% of workspace statements.
  Independent documentation review exercised all 20 MCP tools and checked
  243 links and anchors. Both pricing consumers agreed on 50,601 input pairs
  before upgrade, after upgrade and after rollback.
- The [Requirements](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65175553)
  import at v2 found 81 Draft scenarios and no Approved scenarios. F-011
  through F-016 contributed 24 drafts. The ten earlier pages were unchanged.
- The [release record](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65798230)
  links the deployed packages. The [three-platform run](https://github.com/DevPossible/LogicDefinitionLibrary/actions/runs/49213577273)
  used physical temporary directories. The published npm archive matched
  the signed build byte for byte and passed the discount edit offline.
- [LDLSpec.com](https://ldlspec.com/workspace) deployed `2d42cb2` with the
  12 examples from `cfe10ce`. The live downloads, skill previews, seven
  sharing images and page anchors matched the release. The CLI and walkthrough
  browser checks passed at 390 and 1440 pixels. [DevPossible.com](https://devpossible.com/)
  deployed `2050f2b`. Its 269 smoke tests passed with one retry for an
  unrelated tool. Both production card checks passed.
- The [0.8.1 verification](https://github.com/DevPossible/LogicDefinitionLibrary/actions/runs/49217044916)
  covered Windows, Linux and macOS. The six downloads and npm archive matched
  the signed build at `2ac16b9`. LDLSpec.com deployed `f09c261` with matching
  examples, skills and TON credit. The desktop and mobile browser suites,
  45 site tests, 20 workspace tests and live download checks passed.
- The [wiki](https://github.com/DevPossible/LogicDefinitionLibrary/wiki)
  revision `b3724c0` preserves the initial Home revision. All six pages and
  the shared sidebar were checked from the public site, including links back
  to the tagged README and LDLSpec.com. The [editing recipe](https://github.com/DevPossible/LogicDefinitionLibrary/wiki/Editing-and-workspace-recipes)
  ran with the published npm CLI and live discount example. The preview kept
  the original bytes. After saving, the new case referenced `#RQ3`. Removing
  its source failed and the saved SHA-256 stayed unchanged.

## Build order

| Phase | Start after | Result a reviewer can try |
| --- | --- | --- |
| 0. Scope | Planning baseline | Review the scenarios and decisions |
| 1. Governance | 0 | Read a policy library and explain its obligations |
| 2. TON and identity | 0 | Locate and patch one entity without rewriting its neighbors |
| 3. Editing | 2 | Complete the discount demonstration from the CLI |
| 4. Workspaces | 1, 3 | Trace and safely change references across files |
| 5. Composition | 4 | Bundle or merge several documents into one output |
| 6. MCP | 4 | Repeat CLI operations in a long-running design session |
| 7. Adoption | 5, 6 | Verify an audited edit and a policy upgrade across workflows |
| 8. Publication | 7 | Verify the released CLI, documentation and public sites |
| 9. TON release | 8 | Verify LDL against the latest stable TON Go release |

Write examples, tests and reference material alongside each step. Keep new
formats opt-in. A phase can ship independently once its advertised capabilities
pass the relevant release checks. Keep the existing offline paths working throughout.

## 0. Scope and evidence

Planning baseline `b9a401883d8342387daf998c0334a7605c7562e5` follows
[LDL-1](https://devpossible.atlassian.net/browse/LDL-1),
[LDL-4](https://devpossible.atlassian.net/browse/LDL-4) and
[LDL-6](https://devpossible.atlassian.net/browse/LDL-6).
[Architecture v8](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65306625)
and [Overview v4](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65142785)
identify no approved LDL product doctrines. Policies in the examples govern
sample applications. They do not establish doctrines for this project.

- [x] Check [Requirements](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65175553)
  with `ConvertFrom-FeaturePage`. F-001 through F-010 were at v1 except F-002
  and F-009 at v2. All 57 scenarios were Draft. No approved feature files resulted.
- [x] Compare [technology constraints v5](https://devpossible.atlassian.net/wiki/spaces/LDL/pages/65372161)
  with [decision 0018](decisions/0018-ton.md). Revision 6 corrects the earlier
  JSON authoring description. Use TON inputs and retain JSON for generated output.
- [x] Draft scenarios for each phase in Confluence. Link related F-001–004
  selection and access, F-005–007 workflows and UX, and F-008–010 evidence.
  Give new scenarios their own IDs. Review the proposed contracts below and
  record significant decisions in [decision records](decisions/). Keep accepted
  records intact. Pull only Approved scenarios using the supplied AA-SDLC scripts.
- [x] Before implementation, compare HEAD and page versions with this baseline.
  Reconcile changes, record confirmation and size the work on LDL-7. Map the
  confirmed checklist to stories and subtasks with tests and dependencies.
  Keep the linked [website story](https://devpossible.atlassian.net/browse/LDL-2)
  responsible for LDLSpec.com. LDL-8 through LDL-17 track the five work
  groups and their verification subtasks. A repeat import found the same
  ten page versions and 57 Draft scenarios.

## 1. Reusable governance

The [standalone governance reader and scoped report](cli.md#inspect-a-governance-set)
exercise the [draft profile](ton.md#governance-records). The
[consumer plan](cli.md#review-inherited-obligations) checks explicit scope
assignments, resource conflicts, reviewed exceptions and declared evidence.
The [adoption rehearsal](adoption.md) derives applicability from selected
operations and verifies observations from a separate JavaScript runner.
These examples use a synthetic consumer and reviewer. Product decisions
about confidentiality, retention and audit behavior remain open.

Extend [definitions](definitions.md), [behavioral contracts](behavioral-contracts.md),
the [profile schemas](../src/cli/schemas/) and [TON reader](../src/cli/ton.go).
Keep the eight existing definition kinds. Attach governance by stable reference.

| Record | Meaning | Example |
| --- | --- | --- |
| Tenet | Enduring design principle | People control their own data |
| Doctrine | Product commitment used to review requirements | Financial history remains reconstructable |
| Policy | Required behavior with scope and evidence | Never physically delete retained records |
| Guidance | Recommended implementation practice | Prefer optimistic concurrency |
| Decision | Context, alternatives, rationale and consequences | Why this product adopted logical deletion |
| Guidance set | Reusable collection of references | Corporate data protection |

- [x] Draft a versioned governance profile, references on applicable profiles,
  and fixtures for inline and standalone records. Preserve IDs, status, source,
  rationale, links and supersession history. Reject duplicate IDs, dangling
  references and cycles. Require a successor to change an accepted decision.
- [x] Publish a sample set with an exact ID, version and reviewed source digest.
  Resolve local pins offline. Test a shared dependency reached twice, mismatched
  hashes, conflicting versions and a missing library. Keep all incoming paths.
- [x] Compute applicability from explicit scope and declared actions, surfaces
  and resources. Cover organization, application, library, domain, module and
  definition. Show inherited and direct reasons. Permit stricter constraints.
  Report incompatible requirements with both origins. Keep advice advisory.
- [x] Define the exception authority with the consumer. Require an explicit,
  reviewed exception naming the policy, scope, reason and approving authority.
  Test that a publisher cannot waive consumer policy or grant tool permissions.
  Unknown mandatory applicability blocks adoption pending review. Flag ambiguous
  prose for people to resolve.
- [x] Link obligations to resources, cases and observations. Distinguish
  missing evidence, declared coverage, executed results and manual review.
  Prove that a passing schema check alone cannot satisfy an audit obligation.

### Acceptance examples to review

| Requirement | Positive and negative checks | Decision needed before approval |
| --- | --- | --- |
| Never show a plaintext password | Use a synthetic secret on input, error and recovery screens. Fail on visible plaintext. | Identify every covered surface and whether reveal controls are forbidden. |
| Never physically delete records | Remove an item from active results, reload and verify the retained record. Fail on a physical delete or prohibited provider effect. | Specify retained state, visibility and any authorized exceptions. |
| Audit every user edit | Verify actor, time, record identity, changed fields and redaction in the audit system. Exercise stale edits, retries and an unavailable audit service. | Define required before/after values, failed attempts and whether to reject or durably queue an edit during an outage. |

## 2. Source-preserving TON and stable identity

- [x] Put [specVersion](ton.md#specification-versions) first in every LDL
  file. Require 1.0 without keys and 1.1 with keys. Upgrade on allocation,
  reject inconsistent headers and resolve mixed-version dependencies.
- [x] Assign a two-letter key per named entity in creation order within its
  kind and document. Keep numbers when inserting or deleting. Require a
  source entry for each test. Validate `#` references independently of
  rule coverage. See [decision 0020](decisions/0020-entity-keys.md).

- [x] Time-box a half-day experiment in `devpossible-ton/src/Go` at the
  [pinned revision](../go.mod). Its serializer moves comments above the data.
  Demonstrate source ranges and localized replacements for a keyed rule and
  an array case. If ranges are unavailable, plan the smallest upstream parser
  change, add upstream tests and pin the reviewed revision in `go.mod` and
  `go.sum`. Keep unsupported edits read-only until the proof passes.
- [x] Exercise first, middle, last and only members, commas, nearby comments,
  duplicate keys, Unicode, multiline strings, inline types, schema blocks,
  LF and CRLF. Reparse strictly. Compare the intended data change and every
  untouched byte. A no-op must keep the original SHA-256.
- [x] Introduce a shared Go workspace package under `src/`. Reuse the checks in
  [ton.go](../src/cli/ton.go) and [graph.go](../src/cli/graph.go) behind
  both interfaces. Retain source bytes, revision, profile, entity kind, parent
  and stable ID. Qualify names by document and owner. Reject ambiguous short
  names. Test two files with a case called `tie` and two modules with the same
  function name.
- [x] Start with function rules and cases. Publish a capability matrix for all
  six [original profiles](ton.md) and new profiles. Distinguish structural,
  reference and behavioral checks. Fail clearly on an unsupported mutation.
  Never serialize the JSON from `ldl read` back over authored TON.

## 3. One file and one transaction

- [x] Support [property flags](editing.md) for function requirements, cases
  and governance records. Insert before or after a key, preview and apply
  key reissue in file order and rewrite local references in one pass.

Extend [CLI dispatch](../src/cli/cli.go) and [CLI tests](../src/cli/cli_test.go).
The existing `ldl update --check` and `ldl update --skills` must stay compatible.
Use the positional file and entity form for edits and reject mixed maintenance flags.
Give each property its own named flag. Repeat the flag for list items. Keep
structured documents out of command arguments. Reserve files or stdin for
optional batches. Omitted fields on update retain their values.

```powershell
ldl list sales.ldl.ton --kind function
ldl get sales.ldl.ton function editNote
ldl add sales.ldl.ton function editNote --operation "editNote(id, note) -> integer"
ldl update sales.ldl.ton function editNote --operation "editNote(id, revision, note) -> integer"
ldl rename sales.ldl.ton function editNote updateNote
ldl remove sales.ldl.ton function updateNote
ldl add sales.ldl.ton policy P003 --requirement "Audit every edit" --applies-to userEdits --requires auditSystem
ldl update sales.ldl.ton policy P003 --applies-to userEdits --applies-to imports
ldl apply discount.ldl.ton --from changes.ton --dry-run
ldl apply discount.ldl.ton --from changes.ton
```

- [x] Implement list, get, search, references and impact. Return bounded
  results, entity locations, revision and dependency paths. Test missing IDs,
  ambiguous matches and pagination without returning the entire document.
- [x] Define one versioned change format with ordered operations, expected
  revision and typed input. Support file and stdin input, human output and
  structured JSON diagnostics with operation, path, ID and error code. Test
  invalid payloads, unknown fields, explicit null versus omission and exit codes.
- [x] Add, update, remove and rename by ID. Reject duplicates, missing targets
  and removal of referenced entities. Rewrite only typed references during a
  rename. Report prose mentions for review. Test that unrelated text survives.
- [x] Stage operations in memory, validate the complete candidate and emit a
  diff. Allow intermediate gaps within a batch. Test a rule plus case succeeding
  together, an uncovered rule failing alone and a failed final operation leaving
  the entire original unchanged. Dry runs must write nothing.
- [x] Serialize cooperating writers, recheck the expected source hash and
  atomically replace a single file from a validated sibling temporary file.
  Preserve file permissions. Test concurrent saves, locked files, write failures
  and interrupted writes. Report changed pins without updating published
  snapshots, manifests, locks or receipts automatically.
- [x] Extend the same operations and tests to domains, modules, types, events,
  resources, functions, processes, workflows and their steps, dependencies,
  calls, access, manifests, bindings, application targets, journeys, surfaces,
  UX intent, validations, evidence and all governance records. Address nested
  entities through their owner. Define stable keys before editing unnamed rows.

## 4. Work across files

- [x] Support a single file, repeated explicit files, a nonrecursive directory,
  opt-in recursion and a named `*.workspace.ton` manifest. Define roots, include
  and exclude rules and read-only versus writable paths. Resolve relative paths
  against the manifest. Test deterministic discovery, duplicates, nested
  folders, generated outputs, symlinks, junctions and attempted path escapes.
- [x] Index definitions and reverse references incrementally. Compare changes
  against a full rebuild after add, remove, rename and external edits. Discovery
  grants no dependency, policy inheritance or extra write authority. Show
  unresolved external references and the limits of the scanned scope.
- [x] Preview a cross-file rename with each affected file and originating
  reference. Reject a read-only dependent or stale revision before writing.
  Reload clean external changes and preserve dirty buffers for reconciliation.
- [x] Time-box one day to demonstrate recoverable multi-file saves on supported
  platforms. Preflight all files, stage replacements, retain original bytes and
  record recovery progress outside version control. Inject failure after each
  replacement and restart. Recover or identify exact unresolved paths without
  overwriting later edits. Document visibility to other readers during save.
  Keep multi-file writes disabled if recovery cannot be demonstrated.

## 5. Combine documents

Follow [decision 0004](decisions/0004-resolution.md) and the
[Resolved LDL model](decisions/0013-resolved-ldl.md). Keep inputs immutable.

See [combining documents](composition.md) for tested examples.

| Command | Expected output |
| --- | --- |
| `ldl bundle a.ldl.ton b.ldl.ton --out sales.bundle.ton` | One portable container with independent documents, source bytes, identities, pins and digests |
| `ldl merge a.ldl.ton b.ldl.ton --id example/sales --version 1.0.0 --out sales.ldl.ton` | One new editable draft with an explicit identity, compatible definitions and traceable origins |
| `ldl resolve --manifest ldl.ton --out generated` | The existing per-target selection and lock, extended only for supported profiles |

- [x] Specify and validate bundle membership. Round-trip three inputs, including
  comments and schemas, byte for byte. Detect tampering. Avoid machine-specific
  paths. Verify deterministic output under reordered input.
- [x] Define compatible merge profiles, output metadata, namespace mappings,
  retained provenance and schema reconciliation. Combine disjoint definitions,
  deduplicate identical qualified entities and preserve meaningful array order.
  Require explicit resolution for incompatible identities, licenses, schemas,
  aliases, versions, references or mandatory policies. Show both source paths.
- [x] Revalidate the merged candidate before creating a fresh output. Test an
  overlapping destination, a conflict in the last input and a failed write.
  Reopen successful output in the editor. Compare the original discount plan
  with resolution from the same bundled inputs, including the rounding edge.

## 6. Background MCP sessions

- [x] Run the single-file `ldl_reissue_keys` tool over stdio. Compare its
  applied bytes with the CLI preview in the [executable test](../tests/e2e/KeyEditing.Tests.ps1).
  Broader session support remains below.

- [x] Keep standalone launches in the foreground unless `--background`
  starts an independent process. Print [connection details](editing.md#mcp)
  in both modes. Test startup, loopback access, shutdown and cleanup.
  Keep `--stdio` available for agent-managed sessions.

Ship `ldl mcp` inside the [Go executable](../main.go). Keep files
authoritative between sessions. All launch forms below support scoped queries.

```powershell
ldl mcp --file sales.ldl.ton
ldl mcp --file sales.ldl.ton --background
ldl mcp --file sales.ldl.ton --stdio
ldl mcp --file customers.ldl.ton --file orders.ldl.ton
ldl mcp --folder ./definitions
ldl mcp --folder ./definitions --recursive
ldl mcp --workspace enterprise.workspace.ton
```

- [x] Time-box half a day to test a client handshake through the executable and
  [npm launcher](../npm/ldl.cjs). Record the negotiated protocol version,
  dependency and license review, binary impact and cross-platform build results.
  Keep stdout for protocol messages and diagnostics on stderr. Test malformed
  requests, cancellation, EOF and cleanup without an orphan process.
- [x] Expose typed `ldl_list`, `ldl_get`, `ldl_search`, `ldl_references` and
  `ldl_impact` tools. Enforce the host-selected scope on every call. Return
  bounded pages and relevant excerpts. Test a read-only session and a client
  attempting to expand its roots through a document or tool argument.
- [x] Route `ldl_add`, `ldl_update`, `ldl_remove`, `ldl_rename` and `ldl_apply`
  through the same workspace operations as the CLI. Expose `ldl_validate`,
  `ldl_diff`, `ldl_undo`, `ldl_redo`, `ldl_save` and `ldl_discard`. Group a
  batch into one undo step. Mark save points, clear redo after a divergent
  edit and reject stale requests. Test two sessions editing one source.
- [x] Run the same transcript through both interfaces. Compare saved bytes,
  diagnostics, references and diffs. Disconnect before save and verify no
  writes. Reopen after save and verify exactly the saved revision. Test every
  launch mode and a cross-file conflict during a session.
- [x] Generate a 50,000-line test fixture and replay 500 edits. Measure cold
  startup, query and edit latency, response sizes, memory and full reparses.
  Compare against individual CLI invocations. Verify no full document is returned for a single-entity
  query and no unrelated files change.
- [x] Agree on release-runner regression limits from the
  [measured baseline](decisions/0021-workspace.md#design-session-measurements).

## 7. Adoption, evidence and rollback

Run [the upgrade rehearsal](../scripts/Test-Adoption.ps1) with a compiled CLI.
The [guide](adoption.md) explains the evidence, permissions and draft formats.

- [x] Record the [Gherkin authoring tenet](ton.md#requirement-wording) in
  the spec and all skills. Generate scenarios mechanically from recognizable
  steps. Test prose, incomplete and mixed rules without changing validation,
  test coverage or the specification version. Refresh the public skill previews.

- [x] Extend [resolution](../src/cli/graph.go), [explanations](../src/cli/explain.go)
  and [translation](../src/cli/cli.go) to carry applicable policy IDs, origins,
  pins, exceptions, required resources and cases per target. Keep unconditional
  obligations. Exclude unrelated writers and their bindings. Update lock and
  fingerprint formats deliberately and test old inputs and unsupported versions.
- [x] Use a new draft derived from [reviews](examples/reviews.ldl.ton) for
  `sales.reviews.editNote`. Declare a user edit, bind a fake audit system
  and add successful, stale, retry and outage cases. Implement the required
  domain selection and effect checks in Go using the [PowerShell selection
  pilot](selection.md) as a comparison. Keep pure function selection independent.
  Prove `summary` alone needs no edit-specific audit binding.
- [x] Trace each selected obligation through the Resolved LDL, lock,
  implementation brief, Gherkin and independent observations. Remove the audit
  call in a faulty adapter and require a failing check. Show missing evidence
  when the runner did not execute. Keep policy prose as data.
- [x] Update [publish](../skills/ldl-publish/SKILL.md) to author, validate and
  review pinned sets. Update [extract](../skills/ldl-extract/SKILL.md) to
  distinguish observations from proposals during library conversion and
  application migration. Update [consume](../skills/ldl-consume/SKILL.md) to
  inspect impact, preview edits and verify obligations. Exercise each workflow
  with and without MCP. Preserve locally customized skills during upgrade.
- [x] Upgrade one governance library in a disposable consumer. Explain affected
  operations and show unchanged unrelated targets. Detect a tampered source,
  roll back the reviewed sources, pins, lock and outputs together and rerun
  offline verification. Recheck the [.NET and JavaScript experiment](portability.md)
  against the original fixtures with independent runners.

## 8. Documentation, distribution and public verification

Keep public instructions tied to a tested release. Publish the source first,
then refresh each independent destination. Record the release tag, source
commit, test results, live URLs and rollback revision on LDL-7. Never include
credentials, private ticket content or session state in public artifacts.

### Source and supporting documentation

- [x] Update [design](design.md), decisions, [definitions](definitions.md),
  [TON](ton.md), [behavioral contracts](behavioral-contracts.md),
  [selection](selection.md), [applications](applications.md) and
  [UX intent](ux-intent.md). Show scope, inheritance, authority, evidence,
  conflict resolution and the difference between bundles, merges and selection.
- [x] Update the [CLI guide](cli.md), help, [npm README](../npm/README.md),
  [workflows](workflows.md), [enterprise guide](enterprise.md),
  [portability](portability.md) and [development setup](development-environment.md).
  Cover every command and MCP tool, client setup, JSON errors, schema versions,
  migration, recovery and rollback. Run the documented examples from a clean
  checkout and an installed package.
- [x] Refresh sample TON, manifests, checked-in generated examples, skill
  references, metadata and the [review skill template](../scripts/reviews.skill.in).
  Regenerate through the supplied tools and check output drift. Add versioned
  release notes, retaining historical instructions for earlier versions.
- [x] Reconcile Confluence Overview, Requirements, Architecture, Technology,
  Guides, Operations and Releases with the reviewed revision. Correct the old
  JSON authoring description. Check links, page versions and feature provenance.

### Release checks

- [x] Run Go unit tests for public operations, including edge and failure
  cases. Run `go vet ./...` and `go test -cover ./...` with at least 80%
  coverage as the target. Run `./build.ps1 -Lint` and `./test.ps1`.
  Add integration tests for filesystem recovery and protocol parity and
  end-to-end tests for editing, adoption and rollback. Verify the new tiers
  actually ran. Capture independent review and stakeholder acceptance.
- [x] Run `./pack.ps1` on a clean commit. Exercise standalone and npm launches
  on Windows, Linux and macOS, check x64 and ARM64 packaging and preserve
  offline installation behavior. Use the Linux package job for release files.
  Verify GitLab CI, signed artifacts, GitHub release and npm package version.

### Public destinations

- [x] **[GitHub README](https://github.com/DevPossible/LogicDefinitionLibrary#readme).**
  Update the [source README](../README.md) through GitLab. Keep four distinct
  workflows beginning with skill installation and an agent request. Add a
  safe-edit example, MCP quick start, governance example, feature availability,
  wiki and site links. Check the mirrored commit, rendered anchors and commands.
- [x] **[GitHub wiki](https://github.com/DevPossible/LogicDefinitionLibrary/wiki).**
  Verify wiki access and existing content. GitHub reports it enabled but the
  wiki Git remote did not resolve during planning. Initialize Home if empty.
  Preserve existing pages. Add navigation, governance examples, editing and
  workspace recipes, MCP setup, merge troubleshooting and recovery. Link to
  versioned source references. Verify public navigation and backlinks separately
  from the repository mirror.
- [x] **[LDLSpec.com](https://ldlspec.com/).** Under LDL-2 in
  `website-ldlspec-com`, refresh `site/index.html`, `spec.html`, `cli.html`,
  `guides.html`, walkthroughs, playground, diagrams and skill previews.
  Import examples from the exact reviewed source commit. Align the site README,
  tests, metadata, sitemap and sharing cards. Run `npm run build` and `npm test`
  with Node 24. Verify the production pipeline, desktop and mobile navigation,
  anchors, downloads and example output against the released binary.
- [x] **[DevPossible.com](https://devpossible.com/).** In
  `website-devpossible-com/site/index.html`, update the LDL project card with
  the shipped authoring and governance capabilities. Check the LDLSpec.com,
  GitHub and npm links, logo, badges and mobile layout. Run the site's
  Playwright smoke suite and verify the deployed card and destinations.
- [x] Follow a public link from DevPossible.com through LDLSpec.com to the
  GitHub README, wiki and install instructions. Repeat the first demonstration
  with the published CLI. Compare versions and feature claims across all
  destinations. If one fails, restore its previous reviewed content, record
  the gap and recheck it before closing the epic.

## 9. Adopt the latest stable TON release

- [x] After phase 8, run `go list -m github.com/DevPossible/devpossible-ton/src/Go@latest`.
  Record the resolved stable version on LDL-7. Compare its Go module with
  baseline `3f636bc43cf0` and check compatibility with the phase 2 editing APIs.
  Pin the reviewed version in `go.mod` and refresh `go.sum`. Run `go mod verify`,
  the Go and PowerShell suites and the offline build. Verify TON behavior,
  including lossless edits, and document any compatibility changes.

The [0.8.1 patch](releases/0.8.1.md) resolves TON for Go to `v1.1.0`
at `a03d638c8fd7def60c3bb90381b35ee9b40e8c2f`. Only its README changed
from the baseline. Module verification, the offline build, the PowerShell
and Go suites and the focused editing checks passed. This work followed
the 0.8.0 distribution and both website deployments. The final wiki
checks used the published 0.8.1 CLI.
