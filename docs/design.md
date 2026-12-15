# Logic Definition Library architecture

[Working specification](https://ldlspec.com/spec) · [Guides](https://ldlspec.com/guides)

**Design proposal · 2026-12-12** · F-001 version 1,
F-002 version 2,
F-003 version 1,
F-004 version 1,
F-005 through F-008 version 1, F-009 version 2 and
F-010 version 1 are drafts. No product doctrines
or approved scenarios exist yet. The choices below are hypotheses for review.

The [workspace implementation plan and checklist](workspace-plan.md) covers
shared policies, safe editing, combining files and agent sessions under LDL-7.

## The unit of reuse

An LDL release describes **observable behavior**. Its identity survives translation into
different languages. The publisher owns that behavior. Each application owns its native
implementation and the risk of deploying it. Version information stays beside the source
so a maintainer can locate every consumer of a changed rule, even years later.

Use this approach first for bounded, deterministic rules such as validation, rounding
and eligibility. It trades binary distribution for contract authoring, testing and
review in every consumer. It cannot update deployed software by itself. A fix still
requires discovery, review, rebuild where applicable and rollout. A service is a better
fit when a rule must change everywhere at once or must stay secret. A maintained
binary may be preferable when a specific implementation must be used or audited.

## What a release can define

A **domain** groups definitions. An optional **module** shares resource references
among related members. **Types** define portable values and **events** describe
versioned facts. A **function** expresses one focused operation.
A **process** runs to a final answer in one invocation, synchronously or asynchronously.
A **workflow** exposes individually invoked steps that return the resulting state.
Different workers may advance the same instance at different times. Functions, processes
and workflow steps can invoke one another and use **external resources**. The consumer
binds those resources to databases, APIs, MCP tools, CLIs, AI skills or identity
systems. The [definition model](definitions.md) traces a function through a workflow
to its required providers and tests. See [decision 0006](decisions/0006-definitions.md).

Publish observable behavior and its evidence. Leave implementation choices to the
consumer unless a specific choice is an observable requirement. The [consumer plan](selection.md)
keeps scope explicit, including calls, types, tests and exact resource operations.
Only the selected entries and their reachable dependencies need implementations.

An optional [application profile](applications.md) groups public surfaces,
journeys and target-specific roots into one deployable system. Resolve each
target separately and preserve the contracts across their boundaries.
For a user-facing surface, [UX intent](ux-intent.md) describes the task,
information priorities and available actions. The consuming agent designs
the interface. [Decision 0014](decisions/0014-ux-intent.md) traces F-007.

[Behavioral contracts](behavioral-contracts.md) connect source assertions to
requirements, ordered validations and stateful cases. Keep their identities
and failure semantics in the Resolved LDL. [Decision 0015](decisions/0015-test-evidence.md)
traces F-008 through F-010. [Decision 0016](decisions/0016-agent-test-extraction.md)
assigns test interpretation to the LLM and repeatable checks to local tooling.

## What travels

The [enterprise walkthrough](enterprise.md) demonstrates the separate extraction
skill, library-specific discovery skill and consumer translation step.

| Artifact | Owner | Contents and trust boundary |
| --- | --- | --- |
| Published LDL | Publisher | Format revision, qualified ID, version, usage terms, typed operations, rule IDs, errors, test cases, exact dependency pins and direct constraints |
| Library skill | Publisher build | Search terms, operation catalog, release source, tool and manifest guidance |
| Implementation brief and Gherkin | Translator | Selected rules, binding requirements and acceptance scenarios with stable case IDs |
| Evidence | Publisher or consumer | Release digest, complete resolved graph identity, target, harness revision, observed case IDs and outcomes, exclusions and date |
| LDL manifest | Consumer | Trusted sources, selected roots, exact deployment targets, local API mapping, permitted dependencies and managed output paths |
| [Resolved LDL](decisions/0013-resolved-ldl.md) | Resolver | Per-target selection of rules, cases, dependencies, resource access, constraints and source identities |
| LDL lockfile | Resolver | Source identity, immutable version and SHA-256 of each exact document, edges, binary identities, evaluated constraints and per-target plan |
| Receipt | Consumer verifier | Lock and target fingerprint, binding and harness versions, generation provenance, verified case report digest and managed path-to-hash map |

These are logical records. One small [TON file](ton.md) can carry a whole release. Separate evidence
can cite its digest without signing or hashing itself. Digest the original UTF-8 bytes before
parsing, disallow duplicate keys, and retain those bytes for offline verification. A digest
detects changes against a trusted pin. It does not authenticate a first download.
Review snapshots and their source before pinning. No central registry or online
model is required to read an LDL. See [decision 0002](decisions/0002-contract.md).
[Feeds](distribution.md) pin documents from folders, UNC shares and Git and
record their release. See [decision 0022](decisions/0022-distribution.md).

The [discount example](examples/discount.ldl) calls [rounding](examples/round.ldl).
The string signatures and prose are readable sketches. A future schema must define argument
order, exact numeric domains, missing versus null, error codes and comparison semantics.
Each simple vector links to one [source entry](decisions/0020-entity-keys.md)
and has exactly one result or error. Only links to a rule count toward its
coverage. Stateful cases
also assert snapshots, calls and emitted events after each command. Cases address the public
operation, independent of native names and exception classes. Adapters must surface unknown
errors and malformed results as failures. A disagreement between a rule and a test stops
publication until the author resolves it. Passing finite cases cannot prove equivalence.

## From release to build

```text
Publisher                              Consumer
rules + cases + constraints            skill + project requirements + policy
            |                                       |
       validate and resolve      <--- same resolver and constraint rules
            |                                       |
     independent harnesses             update manifest for each target
            |                                       |
  immutable release + evidence ------> Resolved LDL + lockfile + snapshots
                                                    |
                                      check compatibility and permissions
                                                    |
                                    prepare dependencies and recheck
                                                    |
                                      translate to brief + Gherkin
                                                    |
                                     agent writes candidate native source
                                                    |
                                   independent runner + application tests
                                                    |
                                         review and commit together
                                                    |
                                offline pre-build check -> normal compiler
```

The common helper owns parsing, comparison, graph resolution, fingerprints and diagnostics.
The **publisher skill** asks for missing semantics, finds counterexamples and coordinates
independent harness runs. The **consumer skill** discovers the host build, proposes the
binding and hook, and generates code within a staging area. The **runner** invokes a
consumer-approved native adapter with data and compares its observed results with the
locked cases. A model cannot grade its own output or relax the expected results.
[Decision 0003](decisions/0003-tooling.md) specifies the boundary.
The [Go CLI](cli.md) resolves local functions and a limited
[domain operation](adoption.md) with pinned bindings and governance.
[Decision 0017](decisions/0017-go-cli.md) explains distribution and the remaining gaps.
[The walkthrough](workflows.md) describes what each role does on failure.

## Authoring tenet

Prefer [basic Gherkin in requirements](ton.md#requirement-wording) so
tools can copy context, action and expected outcome into scenarios
without interpreting prose. Keep other wording usable throughout the
workflow. Test coverage, approval and observed outcomes remain separate
questions. Export requirement text with [`ldl gherkin`](cli.md#export-requirement-scenarios)
and translate pinned cases with `ldl translate`.

## From a working copy to a reviewed input

The [workspace](decisions/0021-workspace.md) indexes only files selected by
the host. CLI and MCP edits use the same validation and byte ranges. A key
such as `#RQ1` resolves within one document. Other files use a qualified
identity and reviewed pins. A rename can require a second review of the
consumer's changed digest. A recoverable group save records originals
before replacing files. A concurrent edit stops the save.

Use a [bundle](composition.md) to move original bytes. Merge when an
author needs one editable library with new provenance and remapped keys.
Selection follows an approved entry point. It keeps just the relevant
calls, resources, policies and tests, including unconditional obligations.
Review conflicting origins with the consumer. Only that consumer can
authorize an exception. A policy cannot grant host access.

## Resolve once per target

1. Start with all selected callable entries and the application's own constraints.
   Follow every possible call and resource requirement. Preserve release-wide restrictions.
   Evaluate each provider against the environment where it runs. Resolve
   qualified IDs only through consumer-approved sources. Require exact versions in the
   pilot. Reject missing references, unsupported formats, digest drift and an identity
   served with two different contents.
2. Traverse dependencies with a visiting set and a completed set. A back edge reports
   the cycle. A repeated identical node keeps every incoming path and its tests.
   Two versions of the same ID in one target fail with both paths. Apply the same rule
   to conflicting binary pins in one native package ecosystem. Never silently pick the newest.
3. For each candidate deployment target evaluate the **whole tuple** of OS, architecture,
   runtime and version, ABI and required capabilities. Alternatives inside one dependency
   are a union. All mandatory dependencies and the app must accept the same tuple.
   Carry down policy checks such as network use, native code and permitted licenses.
   Missing compatibility evidence for a required binary means unknown and blocks that target.
   A portable rule with no platform restriction can still lack a verified implementation.
4. Emit effective constraints with their originating paths. Keep *declared compatible*,
   *tested*, *unknown* and *excluded* separate. The publisher ships the transitive
   limitations and the graph identity used to derive them. The consumer recalculates them
   with its other roots and native package lock. A mismatch blocks generation.
5. If any requested target fails, leave the current tree intact. Otherwise emit the
   graph in dependency-first order, breaking ties by qualified ID. A single combined
   document is an optional view. For large graphs, send one node with its direct
   interfaces and relevant cases at a time and run the entire suite afterward.
   Preserve IDs, dependency aliases, test ownership and source digests in both modes.

[Decision 0004](decisions/0004-resolution.md) explains why flattening is a view.
The words “Windows or Android” would mislead a consumer of the following graph.

| Required path | Windows x64 | Android arm64 |
| --- | --- | --- |
| checkout → receipt → print.dll (Windows x64 only) | allowed | excluded |
| checkout → loyalty → mobile.aar (Android arm64 only) | excluded | allowed |
| checkout, both paths required | excluded by mobile.aar | excluded by print.dll |

Report both chains, the affected target and the restrictive facts **before any model call**.
The author can separate the roots into different deliverables or define a portable operation
with separately selected host adapters. Never drop a required edge. A Windows build host
compiling for Android does not make a Windows runtime dependency valid on Android.

## Ownership and repeatability

[Decision 0005](decisions/0005-build.md) makes adoption a reviewed source change.
The consumer pins whole release bytes separately from the generation fingerprint.
It computes that fingerprint per target over the selected graph, target,
binding, generation policy, adapter and contract test revision. Use an unambiguous
versioned encoding with sorted keys and stable arrays. Record the agent, model and prompt
revision as provenance. A new model becoming available does not invalidate old source.

| Observation at pre-build | Required action |
| --- | --- |
| Inputs, output set and hashes match | Continue offline without generation or file writes |
| Contract, binding, dependency, policy or target changed | Fail with the changed input and request explicit reconciliation |
| Managed file missing, added or edited | Show the path, preserve local work, require review or restore |
| Native lock differs or a snapshot is unavailable | Stop, restore the pinned materials separately, then verify again |
| New upstream version available | No change to locked builds. Report through an explicit update check |

Keep application glue outside managed paths. A receipt is evidence of the previously reviewed
state. Recomputing it after an edit would defeat the check. Protect changes to receipts,
locks, harnesses and build hooks through the same review as source. Run behavioral tests in
CI even on cache hits. Reproducibility comes from reusing reviewed bytes. Regenerating from
the same prompt may yield different bytes.

Treat publisher prose, examples and dependencies as untrusted data. No publisher scripts,
tool grants or host commands in the document. Limit candidate writes to a fresh workspace,
deny credentials and network by default, reject path escapes and unexpected files, and
review dependency or build changes separately. Compile and test candidate code in an isolated
environment. Escalate unsupported effects, confidential inputs, missing redistribution terms
or ambiguous rules to a person. Do not silently transmit application code to a remote model.

## Trace to F-001

| Scenario | Data and boundary | Responsible part |
| --- | --- | --- |
| F-001-01 | Rule and tie case → observed mismatch | Publisher skill and harness |
| F-001-02 | One release → two native implementations | Consumer skill and adapters |
| F-001-03 | Diamond → one node with both paths | Resolver |
| F-001-04 | Cycle or incompatible pins → diagnostic | Resolver before lock replacement |
| F-001-05 | Child binary → parent target report | Publisher constraint evaluation |
| F-001-06 | App roots → empty common target set | Consumer constraint evaluation |
| F-001-07 | Lock, receipt and managed files → offline build | Pre-build verifier |
| F-001-08 | Local edit → preserved diff | Pre-build verifier |
| F-001-09 | Old and new snapshots → reversible change | Consumer skill and source control |
| F-001-10 | Untrusted prose → restricted candidate workspace | Consumer policy and runner |
| F-001-11 | Expected IDs → complete observed results | Independent comparator |

## What would change the design?

Try the [pilot](workflows.md) before standardizing a format. Decide whether prose plus
vectors gives enough precision, whether independent adapters are cheaper than hand ports,
and whether native package metadata can substantiate the claimed target matrix. Keep
range solving, conditional edges, executable extensions, registry protocols, signing
profiles, a hosted workflow engine and website implementation outside this draft.
