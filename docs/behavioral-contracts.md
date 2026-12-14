# From a test assertion to a requirement

**Draft · LDL-1 · F-008 through F-010** · [Decision 0015](decisions/0015-test-evidence.md) · [Task list fixture](examples/tasks.acceptance.ldl)

Suppose an existing test accepts 3999 as a Roman numeral input. It establishes
one expected result. To propose an upper bound, inspect the policy and the
implementation, then try 4000. Record the original assertion, the observed
response and the proposed limit separately. Only the owner can settle a
disagreement about what consumers should rely on.

## From behavior to a scenario

Prefer [Given, When and Then](ton.md#requirement-wording) in the
requirement text. A scenario says what should happen. A case supplies
concrete inputs and expectations. An observation records what actually
happened. Keep all three distinct. Free-form wording never invalidates
a requirement or removes its cases. Use [`ldl gherkin`](cli.md#export-requirement-scenarios)
to share a draft's requirements for review. Use the translated cases and
an independent runner to verify the outcomes.

## Trace an obligation to an observation

Give every test a [source entry](editing.md#test-sources). For example,
a keyed case can refer to `#RQ1` or check the operation via `#OP1`.
An operation test alone leaves the requirement's coverage open.

For the [governed review edit](adoption.md), compare the policy's ID and
origins with the declared cases, then check independent observations
against the resolved fingerprint. A schema can establish that the edit
declares an audit obligation. Remove the audit call from the adapter and
the observed effect must fail verification. Record unexecuted checks and
manual reviews separately from passing automated cases.

Every LDL test needs a [link to a source entry](editing.md#test-sources).
For example, a test can exercise a workflow step or a validation while its
underlying requirement is still under discussion. Keep the link to the
original test evidence as well. Neither link grants approval.

## F-008 · Make conditions and their consequences explicit

A behavioral constraint describes what must hold. A validation names when to
check it and what happens on failure. Both have stable IDs. Platform constraints
still describe where the code can run. Keep them separate during resolution.

| Contract element | Example | Where to check |
| --- | --- | --- |
| Value constraint | A task contains at least one character outside Unicode White_Space | At each binding that uses the value |
| Precondition | The selected occurrence exists | Before a toggle or removal |
| Validation | Reject blank input with `BLANK`, retain the draft and perform no writes | Before any mutation |
| Postcondition | A successful add appends one unchecked item and clears the draft | After success |
| Invariant | Unrelated items retain their content, completion and relative order | After every step, including rejection and recovery |

For a reusable numeric example, the following fragment makes the inclusive
endpoints explicit. Bind `C-range` to other parameters only if the same limits
and units apply. Use separate validations if different operations handle failure
differently.

```ton
{
  behavioralConstraints = {
    "C-range" = {kind = "integerRange",minimum = 1,maximum = 3999,inclusive = true}
  },
  validations = [
    {id = "V-range",constraint = "C-range",subject = "input",actions = ["encode"],
     when = "beforeExecution",failure = {error = "RANGE",stop = true,effects = []}}
  ]
}
```

Evaluate applicable checks at the declared phase in array order. A stopping
failure reports its error and skips later checks and work. Declare any allowed
effects explicitly. An empty list forbids effects. Specify the result when
several conditions fail, including whether earlier work is rolled back.
An invariant or postcondition violation fails conformance. It does not invent
a new public error or imply automatic recovery.

Bind shared constraints by qualified ID at the type, operation, workflow step
or surface. A client can explain an input problem early. The owning operation
still enforces it. The Resolved LDL carries the referenced conditions, validation
order, failure semantics and cases. Keep conditions data-only. Prose requires
review and native assertions. An unsupported check remains a gap.

## F-009 · Preserve what the original tests actually assert

The LLM uses the [extraction skill](../skills/ldl-extract/SKILL.md) to read
tests directly. It can start with an unfamiliar framework, a custom matcher
or a project that no longer builds. No parser for that framework is required.
For example, a helper called `expectPreview` might check both the returned
text and the absence of writes. Look inside it and capture both promises.
If the helper is missing, record the gap instead of guessing.

> Read the tests, fixtures and helpers for this operation. Draft LDL cases
> with source references. Account for every assertion, separate inferred
> constraints from observed results and show me the unmapped rows.

If only a policy exists, the agent can propose cases from scratch. Identify
the policy as their source. Mark them unverified until a runner observes the
behavior. [Decision 0016](decisions/0016-agent-test-extraction.md) explains
why builds need only the reviewed cases and adapters.

1. **Inventory first.** Pin the source revision, selected entries, test files,
   fixtures, configuration and known exclusions. Expand parameter rows and
   record each assertion, including expected errors, prohibited calls and
   indirect checks. Preserve skipped tests and unresolved dynamic inputs.
2. **Trace both ways.** Give each source assertion a durable evidence ID, test
   symbol and row key. Link it to one or more draft cases and their rule,
   validation or constraint IDs. Several rows can support one rule. Keep
   separate assertions even if they share a portable case.
3. **Account for every row.** Mark it `mapped`, `disputed`, `unresolved` or
   `excluded`. A mapped row needs a case and a requirement. Give every other
   row a reason and record the owner of any open question. A private helper's
   null test may need a decision about the public input domain.
4. **Probe gaps.** An unmatched assertion suggests a missing requirement.
   Propose it as Draft with the evidence. Exercise boundaries on both sides,
   combined failures and forbidden effects. Label new probes separately.
   Preserve exact text, null, missing values and numeric types at the adapter.
5. **Review before publication.** Compare the declared expectation with actual
   source results and policy. Keep disagreements outside the conformance suite
   until resolved. Explain exclusions. Report missing or duplicate rows, broken
   links, requirements without cases and untested branches separately. Block
   a complete coverage claim for any in-scope gap. A passing example is evidence
   for that input alone.

Keep source paths and sensitive fixtures in a private ledger. Publish sanitized
case IDs and evidence references. Include upstream tests or data only with the
necessary rights and notices. Preserve IDs and reviewed changes on re-extraction.
The [task example](examples/tasks.acceptance.ldl) has synthetic evidence E1–E3
to show a mapping, a dispute and an exclusion. Its dispute deliberately keeps
the example in draft. The missing-target validation V2 has a successful use,
but its failure path still needs a separate case.

### What the .NET to Go pilot caught

The agent read two sets of tests at fixed revisions and drafted the cases
directly. We then ran the selected tests on .NET 8 and compared the source
expectations with independent runs of the .NET and Go adapters.

| Source selection | What xUnit reported | What the agent needed to preserve |
| --- | --- | --- |
| [Humanizer Roman numerals](https://github.com/Humanizr/Humanizer/blob/3ebc38de585fc641a04b0e78ed69468453b0f8a1/src/Humanizer.Tests.Shared/RomanNumeralTests.cs#L7-L55) | 38 passing rows in an isolated project using the pinned source | 19 encoding and 19 decoding assertions. The input and expected result swap positions between the two methods. |
| [Json.NET snake case](https://github.com/JamesNK/Newtonsoft.Json/blob/4e13299d4b0ec96bd4df9954ef646bd2d1b5bf2a/Src/Newtonsoft.Json.Tests/Utilities/StringUtilsTests.cs#L74-L100) | One passing test method in the upstream project | 24 separate assertions. The [equality helper](https://github.com/JamesNK/Newtonsoft.Json/blob/4e13299d4b0ec96bd4df9954ef646bd2d1b5bf2a/Src/Newtonsoft.Json.Tests/TestFixtureBase.cs#L120-L123) compares the expected and actual values. |

Both adapters matched all 61 mapped expectations. The remaining assertion
shows why a passing source test can leave a requirement open.

- **Empty string.** The original helper test expects an empty result.
  That row exposed a missing draft rule. For the default naming strategy,
  an empty property name stays empty.
- **Null.** The next assertion expects null from the helper. A separate probe
  of Json.NET 13.0.4 also returned null for both values of `hasSpecifiedName`.
  The [public method](https://github.com/JamesNK/Newtonsoft.Json/blob/4e13299d4b0ec96bd4df9954ef646bd2d1b5bf2a/Src/Newtonsoft.Json/Serialization/NamingStrategy.cs#L52-L66)
  declares a non-nullable string. The draft keeps null unresolved for owner
  review. Converting it to an empty string would silently merge these cases.

For the range example above, the original tests cover 3999. The
[documented bounds and guard](https://github.com/Humanizr/Humanizer/blob/3ebc38de585fc641a04b0e78ed69468453b0f8a1/src/Humanizer/RomanNumeralExtensions.cs#L84-L100)
and separate probes at 0 and 4000 support the proposed constraint.
Keep those probes distinct from the 38 source rows.

Report runner results, assertion counts and mapped cases separately. A
runner can confirm that the selected methods passed. Review the agent's
inventory against the source to catch an assertion omitted inside a method.

## F-010 · Replay a journey one observation at a time

The [task fixture](examples/tasks.acceptance.ldl) follows two tasks named
“Mail” and a third with significant outer spaces. The test assigns aliases
`a`, `b` and `c` when the items appear. These local names let an adapter
select an occurrence without prescribing database keys or UI selectors.

| Step | Action | Ordered aliases | Checked aliases |
| --- | --- | --- | --- |
| padded | Append the third item | a, b, c | none |
| complete | Toggle b | a, b, c | b |
| removeFirst | Remove a | b, c | b |
| reopen | Restart against the same store | b, c | b |
| undo | Toggle b | b, c | none |

Start from the declared clean state. Give the implementation only the command
and its inputs. The adapter resolves aliases, observes returned state and effects
and records the actual lifecycle boundary. The independent comparator checks
the ordered step IDs, content, completion, input draft and declared effects.
Fail on missing, extra, duplicate or reordered observations, including a missing
restart. Report the first mismatch even if the final empty list matches.

Record a model round trip, a process restart and an application relaunch as
distinct evidence. A snapshot check alone cannot verify a restart. The public
PowerShell pilot checks the illustrative list, references and deliberately
faulty cases offline with `./test.ps1 -Filter 'Acceptance*'`. It simulates a
snapshot only. A real client still needs its own adapter.
