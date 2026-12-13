# Logic Definition Library

**Can two teams share a business rule without sharing a runtime?**

A checkout service and a phone app agree to give a 50% discount on a one-cent item.
One rounds the savings to zero. The other rounds to one cent. Both implementations
look reasonable. A Logic Definition Library (LDL) release tells both teams which answer
the publisher intended and gives them a test that catches the difference.

The publisher ships versioned requirements, examples, errors and constraints. An agent
implements them in each consumer's language. The team reviews and keeps that source.
An ordinary build checks that the approved inputs and outputs still match. A later rule
change produces an identifiable upgrade in each affected repository.

**Working proposal, 12 December 2026.** Read the [public draft](https://ldlspec.com/spec),
try the [discount playground](https://ldlspec.com/#playground) or follow the
[guides](https://ldlspec.com/guides). The format, translator and skills are experimental.
The [Go CLI](docs/cli.md) supports pinned local functions. A production LDL
registry and general application resolver remain proposals.

## Install the CLI with npm

With Node.js 22 or later, install [@devpossible/ldl](https://www.npmjs.com/package/@devpossible/ldl)
and check the installed version.

```sh
npm install -g @devpossible/ldl
ldl version
```

The package includes the Go executables for Windows, Linux and macOS on x64
and ARM64. The launcher selects the local binary without another download.
To run without Node.js, choose the matching [standalone executable](https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest)
and follow the [verification instructions](docs/cli.md#release-and-recovery).

## Try the discount example

Start in a directory where `pricing` does not yet exist.

```sh
ldl init --out pricing
cd pricing
ldl validate
ldl plan
ldl resolve --out selection
ldl translate
ldl verify --locked --offline
```

The sample selects a discount function and its rounding dependency. Review
the 15 scenarios in `generated/cases.feature`. An agent implements the
functions and a native runner tests them. The CLI checks the translation.

## Export the skills and draft

Starting with v0.4.0, the standalone executable and npm installation both
include the skills, draft documents and PowerShell helper. Check `ldl version`
first. Users of v0.3.x can use the [original pilot downloads](https://github.com/DevPossible/LogicDefinitionLibrary/releases/tag/v0.3.0).

```sh
ldl export --list
ldl export --out ldl-kit
```

Review `ldl-kit/skills/ldl-extract` or `ldl-kit/skills/ldl-sales-reviews`
before copying a skill into your agent’s skills directory. Keep its folder
intact. The draft and examples are under `ldl-kit/docs`. Export writes to a
new directory and does not install or execute the files.

## Try the sales review pilot

Use PowerShell 7 to run the exported helper offline.

```powershell
cd ldl-kit
pwsh -File ./ldl-helper/ldl.ps1 version
pwsh -File ./ldl-helper/ldl.ps1 plan
pwsh -File ./ldl-helper/ldl.ps1 translate -OutputDirectory ./review-output
pwsh -File ./ldl-helper/ldl.ps1 check -OutputDirectory ./review-output
```

The helper runs the sales review example. The extraction skill asks your
agent to read existing tests. See the [CLI guide](docs/cli.md) for updates
and verification limits.

## Start with a project skill

Install the reviewed skill in the project where your agent will work, then describe
the outcome you want. Four workflows use three skills. Both extraction paths use
the same [extraction skill](skills/ldl-extract/SKILL.md).

| Goal | Skill and project | Walkthrough |
| --- | --- | --- |
| Publish new rules | Publisher skill in the library project | [Publish](https://ldlspec.com/#publisher) |
| Convert existing code to an LDL | Extraction skill in the source library or application | [Extract a library](https://ldlspec.com/#extraction) |
| Extract or migrate an application | Extraction skill in the original project, then consumer skill in the destination | [Migrate](https://ldlspec.com/#migration) |
| Use or expose published logic | Library-specific consumer skill in the application | [Consume](https://ldlspec.com/#consumer) |

The publisher skill is a proposal. The repository contains a draft extraction
skill and a sample sales consumer skill. The steps below describe the intended workflow.

For hands-on practice, [create a rewards library](https://ldlspec.com/walkthroughs#create),
[extract Roman numeral rules from Humanizer](https://ldlspec.com/walkthroughs#extract)
or [port Avalonia’s SimpleToDoList to Go](https://ldlspec.com/walkthroughs#port).
Each walkthrough starts in VS Code and includes a kit with a worked answer.
The agent reads upstream tests directly and proposes missing requirements for
review. The checks replay selected cases. The app exercise distinguishes a
.NET model reload from a real Go process restart.

## Publish a library

Install the publisher skill in your library project. Give the agent your policy or a reviewed draft from an existing system.

> Create a sales review library. Define what happens when a review is missing or has no note. Draft the tests and show me the release before publishing.

1. **Install the publisher skill.** Add the reviewed publisher skill to the library repository so the agent can guide authoring, testing and release.
2. **Describe the behavior.** Ask the agent to define the review summary. Answer its questions about missing reviews and empty notes.
3. **Draft the contract.** Name the operation `sales.reviews.summary`. Give each rule a stable ID and specify its inputs, results and errors.
4. **Declare dependencies and access.** Trace the status and note readers. List required columns, tenant restrictions, pinned dependencies and inherited platform limits.
5. **Write acceptance cases.** Cover both outcomes. Assert that a missing review returns `NOT_FOUND` without reading the note.
6. **Challenge the tests.** Run the cases with a fake database. Then try a faulty implementation that always reads the note.
7. **Review the release.** Approve the rules, expected results, supported platforms and evidence. Resolve any disputed behavior before release.
8. **Publish the LDL and consumer skill.** Tag the approved revision. Ship the versioned library, digest, limits, test evidence and a skill that helps consumers find and verify it.

## Extract a library

Install the extraction skill where the code lives. Ask the agent to trace one public operation and explain the behavior callers rely on.

The LLM reads tests, fixtures and custom helpers directly. You can start
without a framework-specific importer or a working build. The agent marks
unexecuted cases as unverified and identifies any new tests it proposes.
See [how to extract test evidence](docs/behavioral-contracts.md).

> Extract the review summary from our sales library. Trace the database reads, write tests for missing reviews and flag any conflicts with our policy. Leave the source intact.

1. **Install the extraction skill.** Add the reviewed `ldl-extract` skill to the existing project. Keep the draft in a separate directory.
2. **Choose the operation.** Ask the agent to trace the summary at a fixed revision. Identify callers and exclude unrelated features such as editing notes.
3. **Trace dependencies and effects.** Follow calls through both readers. Record data access, permissions, versions, side effects and any unknown provider behavior.
4. **Capture observed behavior.** Inventory source tests down to each assertion and parameter row. Replay them and label additional probes separately. Record results, errors and calls in order.
5. **Draft rules and scenarios.** Link each proposed rule and Gherkin case to evidence from code, tests or requirements. Flag contradictions and missing examples.
6. **Resolve discrepancies.** Decide which behavior consumers should rely on. Document intentional changes and retain the original observations.
7. **Hand off the reviewed draft.** Bring the approved draft and cases to the publisher project. Install the publisher skill there to validate and package the library.

## Migrate an application

Install the extraction skill in the original application. Ask the agent to map what users and connected systems experience across every target.

> Map our review dashboard for a new web client. Keep the existing API. Trace sign-in, missing reviews and offline behavior, then show me what we still need to verify.

1. **Install the extraction skill.** Add `ldl-extract` to the source project. Ask the agent for an application profile and a separate coverage report.
2. **Inventory the application.** Pin the revision and configuration. List roles, screens, routes, jobs, events, feature flags and recovery paths.
3. **Trace user journeys.** Follow each action through the UI, API and data layer. Capture loading, success, denial, timeout and recovery.
4. **Draft the application profile.** Map shared rules, target boundaries, interfaces and permissions. Describe [UX intent](docs/ux-intent.md) for each user-facing surface. Link actions to journeys and Gherkin scenarios to evidence.
5. **Review the migration scope.** Choose what to keep or replace. Resolve gaps in scope, record exclusions and publish the reviewed profile with its libraries.
6. **Build the replacement.** Install the consumer skill in the destination project. Resolve each target separately. The agent designs the experience using local conventions and implements the selected journeys.
7. **Compare both applications.** Replay the same fixtures. Compare visible states, permissions and side effects. Rehearse data migration and rollback where applicable.
8. **Roll out in stages.** Approve a limited rollout. Watch for errors and unexpected behavior. Restore the previous version if the agreed checks fail.

The [dashboard example](docs/applications.md) specifies seven journeys. None has
been verified against a running application. A team can stop after extraction
with a draft profile and coverage report.

## Use an LDL in an application

After installing the library's skill, a developer could give the agent one request.

> Review our dashboard against the sales LDL. Show the status and latest note.
> Update the manifest, check dependencies and adapt the existing code and tests.

The [proposed consumer workflow](https://ldlspec.com/#consumer) has eight steps.

1. **Install the skill.** Add the publisher's reviewed consumer skill to the application repository.
2. **Discover applicable rules.** The agent compares existing code or new requirements with the library catalog.
3. **Update the manifest.** The agent preserves existing entries and proposes the operations, targets and resource bindings the app needs.
4. **Generate the Resolved LDL.** The CLI follows the selected operations across pinned libraries and collects their dependencies, rules, tests and constraints for each target.
5. **Validate compatibility.** The CLI checks platforms, versions and permissions. The agent compares the requirements with installed packages and available resources.
6. **Prepare dependencies.** The agent installs or updates approved packages and configures bindings. Recheck the plan and stop on unresolved conflicts.
7. **Implement or update the code.** The translator derives a brief and Gherkin scenarios from the Resolved LDL. The agent uses both to write native code and test adapters.
8. **Verify and integrate.** Run the scenarios and application tests, review the diff and commit the approved files. Routine builds check for drift offline without calling an agent.

The [manifest](docs/examples/consumer.json) requests one entry, `sales.reviews.summary`.
The **Resolved LDL** includes that entry and the internal status and note readers.
It excludes the editor and approval handler. The **lockfile** records the exact
versions and hashes needed to reproduce the selection.

The PowerShell prototype demonstrates [selection](docs/examples/Get-ReviewPlan.ps1),
[translation and drift checks](docs/enterprise.md) for this example. Dependency
installation and native code generation are proposed parts of the agent workflow.

## Explore the design

- [From an assertion to a requirement](docs/behavioral-contracts.md) links
  tests to constraints and validations. See [why one passing test left an open requirement](docs/behavioral-contracts.md#what-the-net-to-go-pilot-caught)
  in the .NET to Go pilot. Follow [two tasks with the same name](docs/examples/tasks.acceptance.json)
  through deletion and restart, then try `./test.ps1 -Filter 'Acceptance*'`.

- [UX intent](docs/ux-intent.md) shows how to brief an agent like a designer.
  A reviewer needs to retry the current review without seeing someone else's
  note. Each client can choose its own controls and layout.
- [Whole applications](docs/applications.md) shows how to extract a dashboard,
  isolate browser and server permissions and assess the limits of a port.
- [Enterprise walkthrough](docs/enterprise.md) follows extraction, a publisher-built
  skill and translation into a [brief](docs/examples/generated/implementation.md)
  and [Gherkin scenarios](docs/examples/generated/reviews.feature).
- [System design](docs/design.md) explains the boundary between agents and tooling.
- [What an LDL can define](docs/definitions.md) follows a typed quote from a function
  through approval to a versioned event in [checkout](docs/examples/checkout.ldl.json).
- [Selecting entries and database access](docs/selection.md) shows how a module shares
  resource names and how the consumer selects only the code and bindings it needs.
- [Publisher and consumer walkthrough](docs/workflows.md) follows one dependency through a breaking change.
- [Discount](docs/examples/discount.ldl.json) and [rounding](docs/examples/round.ldl.json) are illustrative inputs.
- [Development environment](docs/development-environment.md) describes AA-SDLC setup and gaps.

Run `./initialize.ps1`, `./build.ps1 -Lint` and `./test.ps1` in PowerShell 7.
These check the documents, example arithmetic and scripted interactions. Cross-runtime
generation is still an experiment. To preview a dashboard's generation plan, run
`./docs/examples/Get-ReviewPlan.ps1 | ConvertTo-Json -Depth 8`.

## Preview the agent instructions

Read the [publisher preview](https://ldlspec.com/#preview-publisher),
[extraction preview](https://ldlspec.com/#preview-extraction) and
[consumer preview](https://ldlspec.com/#preview-consumer) or inspect the
[sample consumer skill template](scripts/reviews.skill.in).

The application team owns its native implementation and can expose it through
an API. The [application profile](docs/examples/dashboard.application.json) shows
how to keep database privileges on the server.

This is a public mirror. The [website](https://ldlspec.com/) deploys separately.
