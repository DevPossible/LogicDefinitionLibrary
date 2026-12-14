# From one cent to a portable library

[Working specification](https://ldlspec.com/spec) · [Guides](https://ldlspec.com/guides)

The [Go CLI](cli.md) checks pure functions and the scoped
[governed edit](adoption.md). The [enterprise walkthrough](enterprise.md)
runs the PowerShell sales example. Broader native receipts and compatibility
checks remain proposals in [the architecture](design.md).

## Try each workflow

Install the skill in the project with `ldl init --workflow NAME`. Ask the
agent to investigate the example using a local checkout's `docs/examples`.
For a single inspection run `ldl get FILE KIND ID`. For repeated work start
`ldl mcp --file FILE --stdio` from your client and call `ldl_get` with
the same `kind` and `id`. The [package test](../scripts/test-npm.mjs)
compares both responses for each row.

| Workflow | Agent request | File | Kind | ID |
| --- | --- | --- | --- | --- |
| `extract` | Trace the rounding rule to the original library and flag missing evidence. | `discount.ldl.ton` | requirement | D1 |
| `migrate` | Inventory the dashboard's recovery paths and what users must be able to do. | `dashboard.application.ton` | surface | review |
| `publish` | Review the audit policy and its required resources before pinning the set. | `governance.ldl.ton` | policy | P003 |
| `consume` | Explain the editor's additional obligations and verify the observed cases. | `adoption/edit.ton` | target | sales.reviews.editNote |

Use a disposable copy for [editing](editing.md). Review proposed changes
with `--dry-run` or `ldl_diff`. For adoption, verify the saved files
with an independent runner after reviewing the new pins.

When drafting a rule, prefer [Given, When and Then](ton.md#requirement-wording)
where the behavior fits. Run [`ldl gherkin FILE`](cli.md#export-requirement-scenarios)
to review recognizable steps and prose together. Keep the concrete cases
linked to their source and review the two artifacts together before publication.

## When a library contains several definitions

The [checkout example](definitions.md) adds a second use case. A publisher groups its
definitions under one domain and reports requirements for each entry. The consumer
selects `checkout.price` for offline pricing or `checkout.savings` for a live quote.
The latter requires both identity and catalog bindings, even though it returns one number.
Check those bindings before generation. Use scripted resource replies for conformance
and verify which calls must never occur.

For `checkout.approval`, test each step separately. Submit a quote, save the returned
state, then resume on a fresh worker to approve it or request changes. The host binds
state storage and controls access. During upgrades, account for in-flight instances
before removing the old handlers. Reverting source alone cannot undo a state migration.

## Publisher

1. **Install the publisher skill.** Run `ldl init --workflow publish` in the library project to add [ldl-publish](../skills/ldl-publish/SKILL.md).
2. **Describe the behavior.** Ask the agent to define discount savings from the
   policy or a reviewed [extraction draft](enterprise.md#extract-an-existing-library).
   Resolve open questions with the rule owner.
3. **Draft the contract.** Give each operation stable rule IDs,
   domains, units, rounding and errors. Publish the amount saved in integer cents.
   Ask whether a tie favors the customer. Put that answer into both a rule and a case.
   In [round](examples/round.ldl.ton), 50 divided by 100 rounds to 1.
   In [discount](examples/discount.ldl.ton), 50% off one cent saves one cent.
4. **Declare dependencies and access.** Record the scope of each resource use.
   Resolve every child and native package. Review a table
   of target claims with a reason and a dependency path for every exclusion. Include
   usage terms and inherited obligations. Reject an empty mandatory target set.
   Separate tested targets from untested candidates.
5. **Write and validate acceptance cases.** Include success, boundary and error cases.
   [Trace source assertions](behavioral-contracts.md) to the rules they support.
   Include validation order, rejected effects and intermediate observations.
   Report missing coverage in both directions.
   The publisher skill checks for uncovered rules, ambiguous strings,
   missing bounds, unstated environmental assumptions and contradictory examples.
   For a function manifest, `ldl validate` checks syntax, unique IDs, references and exact pins.
   It cannot settle an ambiguous business decision.
6. **Challenge the tests.** Use independent harnesses to run the same vectors against
   a reference and generated implementations. Include valid, boundary and invalid
   inputs. Deliberately change a tie to round down. If the suite stays green, block
   release. Keep extra probes outside the generation prompt to detect hard-coded answers.
   A small app may demonstrate integration, but it cannot replace assertions.
7. **Review the release.** Ask the rule owner to approve the document bytes, dependency snapshot,
   limitations, harness versions, evidence and change notes. Pin the content digest
   outside the document.
8. **Publish the LDL and consumer skill.** Package the approved revision with the
   evidence and a library-specific skill that explains retrieval, verification
   and selection. Use a trusted repository or file bundle. A corrected release gets
   a new version. Flag withdrawn versions with the reason and replacement.

## Extraction paths

Install the [extraction skill](../skills/ldl-extract/SKILL.md) in the source project.
Use `ldl init --workflow extract` for libraries or `ldl init --workflow migrate` for applications.
Ask the agent to [convert a library](enterprise.md#extract-an-existing-library)
or [extract an application](applications.md#extract-and-verify). The former traces
a public operation. The latter also captures interfaces, journeys, deployment
boundaries and [UX intent](ux-intent.md). Review what users need to understand
and accomplish separately from the original design. Both paths produce drafts
that require review before publication.

## Consumer

The [eight-step workflow](../README.md#use-an-ldl-in-an-application) describes the
proposed tooling. The [sales example](enterprise.md) exercises a subset in PowerShell.

1. **Install the skill.** Use `ldl init --workflow consume` in the destination project.
   Review any library-specific instructions, scripts and pinned source alongside
   the [general consumer skill](../skills/ldl-consume/SKILL.md).
2. **Discover applicable rules.** The agent compares existing code or new requirements
   with the catalog. Inspect the public interface, build entry points, native package
   locks, deployment targets, test runner and existing managed paths.
3. **Update the manifest.** Preserve existing entries. Propose roots per target,
   including dynamic handlers, and approved bindings in the
   [consumer manifest](examples/consumer.ton). Review the expected diff.
4. **Generate the Resolved LDL.** The proposed `ldl resolve` follows selected roots
   through pinned releases. Review the [selection and access report](selection.md)
   and candidate lockfile. Each target gets its own rules, dependencies, resource
   requirements, constraints and cases with their source identities.
5. **Validate compatibility.** The resolver checks platforms, versions and permissions.
   The agent compares the result with installed packages and available resources.
   Show which root introduced each transitive binary. Block unresolved pins, unknown
   mandatory constraints or conflicts, including a nested binary forbidden by policy.
6. **Prepare dependencies.** Install or update only approved packages, bind resources
   and recheck compatibility. Stop if any requirement remains unmet.
   Map the portable operation to an idiomatic host API. One binding might
   expose a .NET integer method and map an exception to RANGE. Another might expose
   a JavaScript function returning a tagged error. Both adapters preserve input domains
   and exact results. Reject an inexact mapping. Keep business logic out of the adapter.
7. **Implement or update the code.** Translate the Resolved LDL into an implementation
   brief and Gherkin scenarios. The agent uses both and local conventions to write
   native code and test adapters in staging. Never modify upstream cases or unrelated
   application code. For selected user-facing surfaces the agent uses the
   brief and local design system to design the experience and test the journeys.
   Reject undeclared packages, effects, generated build tasks
   or changes outside the plan.
8. **Verify and integrate.** The host runner passes case ID and arguments to the adapter.
   It keeps expected results separate and fails on missing, extra, duplicate, skipped
   or wrong observations, crashes and timeouts. Run child cases through a test-only
   binding if helpers are private. Run application tests. Inspect the source and
   adapter for special-casing, data leakage, unsafe dependencies and local idioms.
   Add one idempotent, read-only `ldl verify --locked --offline`
   before the normal build or as a prerequisite CI job. Fail closed if the verifier
   is absent. Do not install tools or contact an agent from this hook. Commit the
   manifest, snapshots, lockfile, native pins, binding, managed files, tests, receipt
   and build change together. A fresh checkout uses the same reviewed files.

## Maintain installed versions

Search checked-in locks by qualified ID and version across repositories.
For each local manifest, `ldl explain example/round --manifest docs/examples/discount.consumer.ton`
shows the selected paths to the rounding operation. It does not search other repositories.
Schedule update checks independently of builds. Each repository can review a proposed
diff, defer it with a reason, or prioritize a withdrawal. A vendor fix cannot reach
an installed application without a consumer rollout.

## A breaking change and a rollback

Suppose the publisher changes ties to the nearest even integer. Treat the changed output
as a breaking change even though the signature is identical. Release round 2.0.0 and a
discount 2.0.0 that pins it. Keep both old documents available.

| Probe | Old | New | Why keep this probe |
| --- | --- | --- | --- |
| 1 cent at 50% | 1 | 0 | Distinguishes the policies |
| 3 cents at 50% | 2 | 2 | Detects blindly rounding all ties down |
| 1,999 cents at 15% | 300 | 300 | Protects the ordinary case |
| 1 cent at 101% | RANGE | RANGE | Protects validation |

Compute the reverse dependency closure from the changed pin. Recheck every affected
consumer, including roots that call the child indirectly. If another root still pins
round 1.0.0, stop and show both chains. An unrelated root stays untouched. A local edit
requires an explicit choice to move it into an adapter, restore the reviewed version,
or maintain a fork with a new identity. A failed candidate never replaces the working
snapshot. Revert the adoption commit as a unit and rerun offline verification to roll back.

## First experiment

See the [reproducible .NET and JavaScript results](portability.md) for the
technical checks. Independent team review and the cost comparison remain open.

Time-box the pilot to two working days after approval. Try one .NET and one JavaScript
consumer. Keep each team's harness independent of the generator. Use the two example
files, then change the tie policy and exercise a native-dependency conflict on paper
or with synthetic metadata. No live binaries are needed.

- Save prompts, source diffs, review time, model calls, costs and every failed case.
  Compare total human effort with hand-porting this same small rule.
- Require both targets to pass every published case and independent probes. Sweep
  small amounts and all valid percentages. Check savings stay between zero and the
  amount and never decrease as the percentage rises. Kill the tie mutation.
- Build twice offline from a clean checkout. Require zero model calls and zero changes.
  Tamper with one managed file and then one pin. Both must stop the build without overwrites.
- Confirm the Windows/Android collision produces both paths before any generation.
  Upgrade and revert. Verify the original source hashes and test outcomes return.

If independent developers disagree about any observable result, improve the contract
before extending the CLI. If harness and review cost dominate, try a larger rule with
more consumers before claiming a savings. The pilot can disprove portability or economy
for this example. It cannot establish either for arbitrary programs.
