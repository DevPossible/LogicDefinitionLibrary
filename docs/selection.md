# Select what an application uses

LDL-1 · F-003 · F-004 · [Design](design.md)

**Proposed build contract.** A dashboard needs the current status and note for one
review. Its publisher also ships a note editor and a handler for approved quotes.
Selecting `sales.reviews.summary` should produce a read-only dashboard without pulling
in those writers. The [library](examples/reviews.ldl.ton) and
[consumer manifest](examples/consumer.ton) show both sides of the contract.

## What does the resolver produce?

The manifest records what the application requests. For each target the proposed
resolver follows calls and required types across pinned releases. The resulting
[Resolved LDL](decisions/0013-resolved-ldl.md) carries the reachable operations,
rules, cases, constraints and resource access, with a path back to each source.
The lockfile pins the exact versions, digests and edges. After checking compatibility
and preparing dependencies, translate that subset into the brief and Gherkin.

The Go CLI now exercises this selection in a
[pinned adoption walkthrough](adoption.md) alongside a governed writer.
Use `ldl translate` for Gherkin with the selected cases and results.
A separate [requirement export](cli.md#export-requirement-scenarios)
reads the rule wording directly from one authored document.
The PowerShell pilot below remains the independent comparison.

## Try the plan

Run `./docs/examples/Get-ReviewPlan.ps1 | ConvertTo-Json -Depth 8` from the repository
root in PowerShell 7. The [offline example](examples/Get-ReviewPlan.ps1) follows the
manifest's roots and checks the declared uses against its binding. It writes no files,
contacts no database and invokes no model. It previews the dashboard selection.
It does not emit a standalone Resolved LDL or resolve arbitrary libraries.

| Included in the dashboard | Reason |
| --- | --- |
| `sales.reviews.status` | Summary calls it to read the status view |
| `sales.reviews.note` | Summary calls it to read the note table |
| `sales.reviews.summary` | Explicit application entry point |
| `sales.ordersDb` | Both readers need a binding. No provider implementation is generated. |

The consumer exposes only its selected entry points. Dependencies can remain internal.
No code or provider permissions are needed for `editNote`, `recordApproval` or
`label`. The checkout event and workflow are also absent.

Try the same module without a database.

```powershell
$request = ./docs/examples/Read-Ldl.ps1 ./docs/examples/consumer.ton | ConvertFrom-Json
$request.roots = @('sales.reviews.label')
$request.bindings = $null
./docs/examples/Get-ReviewPlan.ps1 -Consumer $request
```

The example planner handles this module, its local calls, database policy and the
specific pinned checkout event import. It is an executable illustration of selection.
It does not parse arbitrary LDLs, inspect application source, enforce permissions on
live systems, calculate production fingerprints or generate code.

## A module shares names

A domain supplies the top-level namespace. An optional module groups members inside it.
Both containers are inert. Neither needs initialization, its own package or a runtime.
In the example, `sales` is the domain, `reviews` is the module and `db` is a local
alias for the domain resource `ordersDb`. The domain also happens to share a spelling
with a database schema. Those are independent names.

| Declaration | Meaning when selecting a member |
| --- | --- |
| `resources: {"db":"ordersDb"}` | Every member can refer to the same resource as `db`. This alone requires no binding. |
| `requires: ["db"]` | Every selected member needs a compatible binding even when it makes no direct call. No operations are granted. |
| `access = []` | This member performs no direct resource operation. It can inherit requirements from what it calls. |
| Nonempty `access` | The member lists each direct operation and the parts of the resource it may use. |

A local member name resolves inside its module. Explicit aliases identify resources
and imported releases. Reject collisions, shadowed aliases and unresolved references.
Check mapped native names for collisions before generation. For example, a target that
folds case needs distinct mappings for `Quote` and `quote`. The pilot permits one
module level. Domain-level members remain valid.

## The resource access contract

Require a direct access list on every function, process and workflow step. An omitted
list is unknown and blocks the plan. Each use identifies the resource, operation,
phase inherited from its resource, data members and applicable scope. Keep calls to
other logic in `calls`. Compute inherited access from those edges instead of copying
declarations into every caller. Show both direct and effective access to reviewers,
including the path to the member that introduced each requirement.

For APIs, identify the operation and request and response fields. For MCP, identify the
tool, arguments and result members. For a CLI, identify the subcommand, arguments and
streams. For a skill, identify the allowed action and data passed to it. For identity,
specify the check, necessary claims and decision returned. A provider revision owns
the meaning of those names. Propagate effects such as network calls or external writes.

### Database example

The logical resource declares its interface revision and the schema members a consumer
can bind. Physical database names, connection details and credentials belong to the host.

| Member | Direct access in the `sales` schema | Purpose |
| --- | --- | --- |
| `note` | Select `Review.tenantId, id, note` | Filter by tenant and ID and return one nullable note |
| `status` | Select `ReviewStatus.tenantId, id, status` from the view | Read a projection |
| `summary` | None directly | Inherits exactly those two reads |
| `editNote` | Select `Review.tenantId, id, revision` and update `Review.note, revision` | Conditional update with a revision check |
| `recordApproval` | Execute `RecordApproval(tenantId, eventId, id, revision, saved, due)` and read `recorded` | Record one logical decision per event |
| `label` | None | Format an ID locally |

Column sets include fields used in filters, joins, sorting, grouping, comparison and
returned data. Record reads separately from insert and update fields. Delete is a
row operation with an explicit scope and separate predicate reads. Reject wildcards,
unknown members, unconstrained dynamic identifiers and implicit whole-schema access.
Schema changes and administrative operations lie outside this example.

Bind `currentTenant` from trusted host context. The host must enforce the row boundary
on every operation and validate caller authority. The declaration describes required
behavior. It cannot grant access or establish that the implementation respects it.
The publisher supplies no connection strings, SQL batches or credentials.

**Direct access and provider effects have different owners.** A view read does not
request a direct grant on its base tables. Procedure execution does not grant the
caller arbitrary writes. The provider still discloses what it reads or changes,
including indirect effects from triggers and nested operations. Report those effects
alongside the direct interface. The example procedure writes `sales.Decision`, so an
application forbidding writes must reject it even if execution is available. If lineage
is unknown, mark it unknown and block any policy requiring proof of its absence.

At binding time, map logical names to the host's actual interface and compare types,
nullability, parameter directions, result sets, permitted actions and row scopes.
Check known provider effects against policy. At verification time, use a constrained
adapter or a test double to capture operations and fields. Reject undeclared access
even if every result is correct. A changed provider contract, new column use or
broader scope requires a fresh review. Never automatically expand a grant.

## Consumer build algorithm

1. **Select roots per target.** Check the manifest into the application. Name public
   operations, specific workflow steps, subscribed handlers and any dynamic entry
   points. Source analysis can suggest roots. Reflection, routing and configuration
   require explicit declarations. An empty or unresolved selection fails.
2. **Follow typed edges.** Visit every possible call, referenced type, selected step's
   state and guards, emitted or consumed event schema, resource operation, module
   requirement and relevant test fixture. Include required imports at their pinned
   versions. Enforce release-wide constraints even for a narrow selection. Retain all
   incoming edges and generate a shared dependency once per compatible target.
3. **Respect boundaries.** Consuming an event imports its schema and payload types.
   It does not include the producer or other subscribers. Invoking a named workflow
   step includes its transition contract and shared snapshot type. Exporting the
   complete workflow includes all steps. A worker handling a subset must still accept
   the shared states it can encounter. Test fixtures do not create production roots.
4. **Validate before generation.** Union the requirements for all selected paths,
   preserving origin, scope and action. Check the target, provider and consumer policy
   together. Reject unknown dynamic targets unless a finite candidate set is declared.
   A denied branch cannot be removed just to make the build pass.
5. **Generate and verify.** Supply only the selected behavior, required interfaces,
   constraints and tests to the agent. Preserve the publisher's tests. Keep the
   selected names, edges, effective access and managed outputs in the consumer lock
   and receipt. A build can explain why each generated member exists.

### Incremental updates

Keep two comparisons. The full release digest protects provenance. The generation
fingerprint covers the selected definitions, edges, cases, relevant module and release
requirements, provider contracts, policy, target, local mappings and generator settings.
Use deterministic ordering and a versioned encoding. Include all shared semantics that
can affect the selection. If their boundaries are uncertain, invalidate conservatively.

| Change | Action |
| --- | --- |
| No changes | Verify hashes and build offline. No model calls. |
| Unselected sibling changes in a new release | Review the new release and resolve again. Reuse verified source if the selected fingerprint is identical. Record the new lock and receipt. |
| Selected dependency changes | Recheck affected callers, regenerate affected outputs and rerun their tests. |
| Root removed | Identify unreachable managed files. Review the removal and preserve edited or shared files. |
| Same pinned version returns different bytes | Reject the substitution before considering reuse. |

An ordinary pre-build check never chooses a new release or regenerates files silently.
An explicit adoption or update can run generation before compilation in a staged
workspace. A failed plan leaves the last accepted output intact.

## Draft coverage

[Decision 0007](decisions/0007-access.md) covers F-003-01 through F-003-05.
[Decision 0008](decisions/0008-selection.md) covers F-004-01 through F-004-05.
[Selection checks](../tests/unit/Selection.Tests.ps1) exercise direct and inherited
access, exclusions, denied requests, duplicate roots, event imports and bad references.
Incremental generation and live provider enforcement remain design work.
