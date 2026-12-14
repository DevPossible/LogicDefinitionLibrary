# What can an LDL define?

LDL-1 · F-002 draft scenarios · [System design](design.md) · [Decision 0006](decisions/0006-definitions.md)

**Working proposal · 2026-12-12.** A publisher can give a consumer one calculation,
a reusable business process, or a whole workflow. The consumer chooses an entry point.
That choice determines which logic to implement and which outside capabilities to supply.

## Rules that span definitions

A governance set can apply to many operations. A tenet expresses a
principle, a doctrine states a product commitment and a decision records
why the team chose an approach. A policy requires behavior. Guidance
recommends a practice. Keep these [records](ton.md#governance-records)
in an addressable set alongside the definitions.

For example, both [review operations](adoption.md) use persistent storage.
They inherit the retention policy. Only `editNote` needs to append an
audit entry. An application surface can add UI obligations even when
the underlying operation is read-only. Inspect the origins in the
consumer's plan before changing a shared set.

## Eight kinds of definition

An [application profile](applications.md) composes these definitions at release
level. It records how users and systems reach them across deployment targets.

| Kind | What the publisher describes | Example | What to check |
| --- | --- | --- | --- |
| Domain | A top-level namespace for related definitions | `checkout` | Unique names, valid references, no behavior |
| Module | Optional container with shared resource aliases and requirements | `sales.reviews` | A member can resolve its aliases without inheriting sibling access |
| Type | The shape and meaning of a value | `QuoteTotals` | Units, bounds, nulls and serialization |
| Event | A fact published after a successful change | `QuoteApproved` | Payload version, correlation, delivery and duplicate handling |
| External resource | An outside capability, its operations and limitations | `catalog.getPrice` | Compatible binding, expected replies and failures |
| Function | One focused question or action and its rules | `savings` returns a single amount | Inputs, outputs, errors and observable effects |
| Process | One invocation owns execution through a final answer | `quote` checks access, reads the catalog and prices the item | Completion, intermediate failures, cancellation and observable effects |
| Workflow | A continuing instance advances through separately invoked steps | `approval` accepts a submission and waits for review | State after each step, allowed transitions, rejection and resumption |

Use **domain** in the document and **namespace** to explain its role. A domain can have
a name, documentation and members. It has no inputs, tests of business behavior, entry
point, initialization or side effects. The release owns versioning and distribution.
A generated implementation might map the domain to a package, module or namespace.

See [module scope and resource access](selection.md) for how a consumer can select a
single operation without adopting every dependency in the domain.

## Portable values and events

Types cover constrained scalars, enumerations, records, collections and references.
Use a stable key for an entity. For a value object specify which fields determine
equality. Specify ranges, precision, units, time zones, collection ordering, uniqueness
and validation errors where relevant. Define a portable serialization for exchanged
values. An absent field and a present field containing null have distinct meanings.

Use [behavioral constraints and validations](behavioral-contracts.md) to give
those conditions stable IDs. Bind them at the point of use. Specify failure
precedence, permitted effects, postconditions and invariants across steps.

In [checkout](examples/checkout.ldl.ton), `Money` is an integer number of cents from
0 through 1,000,000 inclusive. The two fields of `QuoteTotals` are required.
`submittedQuote: QuoteTotals?` requires a field whose value may be null. A draft
snapshot with a missing field is malformed. Every binding must preserve these rules.

A command asks for work. An event records a fact. After approval, the host commits
the next snapshot, command outcome and pending `QuoteApproved` event together.
Delivery can repeat. The event envelope carries a stable event ID, qualified event
name, schema version, correlation ID and payload. Correlate by instance ID. Maintain
order by instance revision where required and define how to handle gaps.

The [reviews module](examples/reviews.ldl.ton) consumes the version 1 event. Bind the
trusted tenant separately, validate the payload, and deduplicate by tenant and event ID.
Reject the same ID with different payload data. A subscriber imports the event and
its referenced types without importing an implementation of the producer. API calls,
messages and timers can trigger commands through host bindings. Transport, scheduling
and persistence remain consumer choices.

## Who advances execution?

A process owns its next action until completion. The caller invokes `quote` once and
receives the price or an error. It can block or await that answer. The process may
use an internal state machine, await several services or dispatch work to other workers.
Its caller never needs to issue a separate command to continue the business operation.

A workflow exposes a state machine to its callers. Each command asks for **one step**.
The caller waits for the outcome of that step, which can leave the instance waiting
for hours. The next step may come from a person, timer or event on another machine.
A host can execute a single step synchronously even when the overall lifecycle is
asynchronous. A queued command needs a way to observe completion. A queue receipt alone
is insufficient evidence that the state changed.

A function describes one focused operation. It can delegate to a process or invoke a
named workflow step. A process can also orchestrate functions and other processes.
The draft shares the same input, result, error and effect model for functions and
processes. Their distinction is author intent unless a process exposes additional
obligations such as cancellation, ordering or recovery. A generator should never infer
purity, cost, atomicity or an execution thread from the label.

## An approval that survives a change of worker

The host creates Q1 in Draft at revision 0. The instance identifies the work in
progress. Its revision counts successful changes. The workflow definition version
identifies the rules used to interpret it. These identities serve different purposes.

| Command | Before | Work performed | Returned state |
| --- | --- | --- | --- |
| Submit | Draft, 0 | Run the quote process once and store the result | InReview, 1 |
| Request changes | InReview, 1 | Clear the submitted quote | Draft, 2 |
| Submit again | Draft, 2 | Price the revised request | InReview, 3 |
| Approve | InReview, 3 | Accept the stored quote without repricing | Approved, 4 |

Each row is an independent invocation. The caller can stop after any row. The host
supplies an instance store, actor identity and authorization checks. The definition
describes allowed transitions, guards, data changes, effects and errors. The host can
map these to its existing application storage. LDL needs no central workflow service.

The example proposes that a step supply an instance ID, command ID, expected revision,
command and payload. The fixtures use distinct implicit command IDs except where a
retry is explicit. Authenticate and authorize before returning any stored outcome.
For the same instance and command ID, replay the committed outcome for the same request
or reject a changed request. Otherwise check revision, validate the transition,
perform the declared work and save the result only if the revision still matches.
Return the committed snapshot. Reject a stale revision or illegal step without advancing.
If pricing fails, keep the prior draft. A transition back to Draft is a valid business
loop. It introduces no recursion in the dependency graph.

### Failure and upgrade contract

For each operation declare its effects, failure categories, deadline, retry owner and
safe retry conditions. Where no retry policy exists, surface the error. Cancellation
before commit leaves the prior snapshot. After commit, cancellation requires a separate
business action if reversal is supported. A timeout with an unknown result requires a
status lookup by command ID or manual reconciliation before repeating a write.
For partial success across providers, name the compensating action, its prerequisites
and the recovery path if it also fails.

Keep the definition release digest and dependency lock digest with each instance,
separate from its state revision. On resume, use those exact bindings or stop if they
are unavailable. To migrate, map old states and data explicitly, account for outstanding
commands and events, rehearse rollback and record the new pins with the migrated state.
Never silently reinterpret a waiting instance against the latest workflow.

## Follow the calls

The [checkout document](examples/checkout.ldl.ton) illustrates a function that calls
a workflow. Arrows below mean “may call.” All the local definitions belong to checkout.

```text
submitForReview (function)
  └─ approval.submit (workflow step)
       └─ quote (process)
            ├─ identity.canQuote (authentication resource)
            ├─ catalog.getPrice (API resource)
            └─ price (process)
                 └─ offers.discount (imported function)
                      └─ round.nearest (imported function)
```

For a member requesting 15% off a 1,999-cent item, the catalog supplies 1,999.
The quote process returns 300 saved and 1,699 due. A product listing can call
`savings` for just the 300. Calling `submitForReview` instead stores the quote and
returns InReview. Approval requires a separate command.

**Containment, invocation and binding answer different questions.**

- *Where is it named?* Within the release, `checkout.price` names a member. Local calls
  use the member name. An import alias such as `offers` refers to a pinned release.
  Resolve `offers.discount` against that release's exported operation. Reject collisions
  between aliases and members, unknown operations and ambiguous names.
- *What can it call?* Any callable may invoke a function, process, workflow step or declared
  resource operation. A domain cannot be called. The possible calls form a graph.
  A workflow's rules specify which calls occur and in what order. The list of possible
  calls alone cannot tell an agent what to do on denial.
- *Who provides it?* Generate native implementations of the selected logic. Bind each
  reachable external operation to an approved provider. The publisher defines the
  required behavior of that operation. The host decides how to satisfy it.

For the draft, use case-sensitive names, one domain per document and no recursive calls.
Report cycles with the complete path, for example `savings → quote → savings`.
A bounded retry inside a workflow needs an explicit limit and tests. It need not create
a recursive dependency. The earlier [discount](examples/discount.ldl.ton) and
[rounding](examples/round.ldl.ton) sketches each export a single function. The checkout
sketch uses a separate draft format revision to explore multiple named definitions.
Neither revision is a published schema.

## Resolve the selected behavior

| Selected entry | Required behavior | Required external operations |
| --- | --- | --- |
| `checkout.price` | Price, discount, rounding | None |
| `checkout.quote` | Quote plus the pricing path | Check access and read price |
| `checkout.savings` | Savings plus the quote path | The same two operations |
| `checkout.submitForReview` | Approval submission plus the quote path | Identity, catalog and host state storage |

Validate every definition at publication. Derive a requirements report for each entry.
At adoption, union the paths reachable from the requested entries, including all possible
branches. Keep the entire release digest and enforce release-wide requirements on every
selection. A resource used solely by a sibling does not constrain a standalone calculation.
An access denial at runtime cannot excuse a missing catalog binding at adoption.

Propagate effects and restrictions back to every caller. A function returning one number
may still read identity data, require a network, fail on a timeout or trigger a write.
An offline-only app can select `price`. If its catalog binding requires Windows, an
Android build selecting `submitForReview` fails before generation with the path
`checkout.submitForReview → approval.submit → quote → catalog.getPrice → Windows provider`.

## Open design risks

| Stress case | Contract needed before production |
| --- | --- |
| Two reviewers act on revision 1 | The host must atomically compare and save. Only one change can win. |
| A response is lost after submission | A stable command ID and recorded outcome can distinguish a retry from a conflicting command. A revision check alone cannot tell the caller what succeeded. |
| A provider writes successfully but the state save fails | Require an idempotent provider, durable delivery or explicit reconciliation. |
| A worker disappears while a step is running | Define timeouts, retry ownership and how to determine whether work completed. A timeout may leave the external outcome unknown. |
| Version 2 removes InReview while version 1 instances are waiting | Pin each instance to its definition and dependencies. Retain compatible handlers or migrate state explicitly with tests and a rollback policy. |
| A reviewer lacks permission or a deadline expires | Define who may issue each command, how time enters the contract and which transitions are permitted after expiry. |
| Two runtimes exchange a snapshot | Specify serialized data types, missing fields, error codes, and state compatibility. Test that one runtime can resume another's output. |

The sketch assumes a trusted host and serialized steps. The examples simulate
deduplication. Real permission checks, concurrent updates, timers, migration and
external delivery remain untested.

## Describe external resources

Separate the portable operation from the provider's implementation. For each resource,
declare the interface revision, phase of use, inputs, results, errors, effects, permission
needs and compatibility limits. A resource may require another resource, such as a service
requiring an identity provider. Include that relationship in resolution and cycle checks.

| Resource type | Contract detail | Consumer binding |
| --- | --- | --- |
| API | Operation, request and response fields, error and timeout semantics | Approved service client and environment-specific endpoint |
| MCP | Tool identity, argument and result schemas, side effects | Approved MCP server and allowed tool |
| CLI | Tool version, argument types, output, exit codes and supported platforms | Approved executable and argument mapping |
| AI skill | Capability, permitted inputs, allowed actions and criteria for an acceptable result | Approved skill revision, execution environment and review policy |
| Authentication | Identity evidence, audience, scopes, denial and unavailability | Host identity adapter and runtime credential source |
| Database | Schema, tables, views, columns, procedures, arguments, results and effects | Host data adapter and scoped database identity |

Distinguish authoring, generation, verification and application runtime. A generator
skill belongs to the development environment. A skill called by a running application
is a runtime dependency and changes what the consumer must deploy. Check tool constraints
against the host for that phase. Keep ordinary pre-build verification offline.

A declaration grants no permission. Never put passwords, tokens, raw commands or provider
setup instructions into a portable case. Record non-secret binding identities and revisions
in the lock. A missing, disallowed or incompatible provider blocks the plan. Do not invoke
a live provider to discover whether resolution works.

## Test results and interactions

In the example, each `trace` entry supplies an expected operation, one argument and
a scripted reply. The harness observes the actual operation and argument before returning
the reply. Fail on an extra, missing or out-of-order interaction even if the result looks
right. Only externally significant interactions belong in this trace. Consumers can
inline or reorganize internal calculations.

| Probe | Expected external calls | Outcome |
| --- | --- | --- |
| Guest requests a quote | Identity denies access. No catalog read. | DENIED |
| Identity service unavailable | One identity call. No catalog read. | UNAVAILABLE |
| Catalog unavailable | Identity allows access. One failed lookup. No retry. | UNAVAILABLE |
| Member requests 101% off | Identity allows access. One lookup. | RANGE from pricing |
| Local price for a one-cent item at 50% | None | One cent saved, zero due |

Use doubles for conformance. Test live provider compatibility separately with explicit
permission. For variable AI output, assert a verifiable property or require human review.
A mock passing a fixed reply says nothing about the quality of a live model.

## Trace to F-002

| Draft scenario | Design responsibility |
| --- | --- |
| F-002-01 | Name resolution, inert domains and per-entry selection |
| F-002-02 | Call graph traversal, cycle reporting and inherited behavior |
| F-002-03 | Binding validation without invoking providers |
| F-002-04 | Runner checks denied paths and forbidden calls |
| F-002-05 | Target resolver explains inherited provider constraints |
| F-002-06 | Process adapter returns one final answer |
| F-002-07 | Step contract preserves the submitted quote across workers |
| F-002-08 | Transition table permits a return to Draft and resubmission |
| F-002-09 | Revision and state guards reject stale and illegal commands |

The [example check](../tests/unit/Checkout.Tests.ps1) compares the declared graph and
scripted results with the existing discount vectors. It does not run generated logic.
The [approval check](../tests/unit/Approval.Tests.ps1) serializes state after each
successful transition and replays saved snapshots. It simulates a stale request.
Real concurrent writes and cross-runtime recovery still need separate experiments.

F-003 extends this model. Scenarios 06–09 cover portable
types, event delivery, command replay and definition pinning respectively.
[Decision 0009](decisions/0009-continuity.md) records the proposed boundary.
