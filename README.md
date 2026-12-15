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

Read the [public draft](https://ldlspec.com/spec),
try the [discount playground](https://ldlspec.com/#playground) or follow the
[guides](https://ldlspec.com/guides). The format, translator and skills are experimental.
The [0.10.0 release](docs/releases/0.10.0.md) uses `.ldl` filenames with
TON content. The [Go CLI](docs/cli.md) supports feature review, Gherkin
generation, linked governance, Markdown and a library browser. [Feeds](docs/distribution.md)
share releases from folders, UNC shares and Git without a registry. A general
application resolver remains a proposal.

## Author LDL in TON

Use `.ldl` for authored files, for example `discount.ldl`. The default
consumer manifest is `project.ldl`. [Existing files](docs/ton.md#filenames)
continue to work without a format conversion.
Put `specVersion` first. Use `"1.0"` without
entity keys and `"1.1"` with them. The [editing guide](docs/editing.md)
shows how to introduce keys, link tests and run the local MCP server.
Prefer [Given, When and Then](docs/ton.md#requirement-wording) in requirement
text so tools can generate scenarios directly. Prose remains valid and its
linked cases still run. Use comments to explain why a case matters and schemas to check the document's
shape. Keep behavior in rules and executable examples. See the [TON guide](docs/ton.md)
and a [commented discount library](docs/examples/discount.ldl).

From a checkout, use Go 1.25+ to try this revision even with an older CLI installed.

```sh
go run . read docs/examples/discount.ldl
go run . gherkin docs/examples/discount.ldl
go run . validate --manifest docs/examples/discount.consumer.ldl
```

The [export](docs/cli.md#export-requirement-scenarios) shows D1 as a scenario
and D2 as a comment. Both rules keep their linked cases.

For a feature or agent workflow, try the [requirements profile](docs/requirements.md).
Draft scenarios through the CLI or MCP, review them
individually and export approved scenarios with their public tags and Background.
Try the [traceability walkthrough](docs/traceability.md) to create a feature,
link decisions to evidence and generate a Markdown review. The
[implementation checklist](docs/requirements-plan.md) records local verification.

## Import files from a local library

From this checkout, try `go run . LibraryImport docs/examples --targetdir .build/sample-project`.
Move with the arrow keys, press Space to check files and review the selection
on the right. Press Enter and then Y to copy. Without `--targetdir` the
[import browser](docs/cli.md#import-a-library) uses the current directory.
It keeps subfolders intact and refuses to overwrite existing files.

## Share a library through a feed

Publish a release folder, then pin documents from it in another project.
Each change previews first. Add `--apply` to write it.

```sh
ldl release index pricing --id acme/pricing --version 1.0.0 --apply
ldl release publish pricing --to '\\files.example\ldl' --apply
ldl project feed add acme '\\files.example\ldl' --apply
ldl project reference add acme --select acme/pricing/1.0.0 --apply
ldl project reference outdated
```

A feed can also be a local folder, a single file or a Git repository at a
tag. The CLI adds pinned dependencies, checks the release index and copies
the files so builds stay offline. See [distribution](docs/distribution.md).

## Review an edit before saving

From the checkout in PowerShell 7, make a disposable copy of the discount
example. Add a requirement and its test in one operation. The preview
allocates keys and shows the diff. Review it before running the final line.

```powershell
$file = Join-Path ([IO.Path]::GetTempPath()) "$([guid]::NewGuid()).ldl"
Copy-Item docs/examples/discount.ldl $file
$edit = @('add', $file, 'requirement', 'D3', '--given', 'a price in cents',
          '--when', 'the discount rate is zero percent', '--then', 'the amount saved is zero cents',
          '--case-id', 'zeroRate', '--arg-number', '300', '--arg-number', '0', '--result-number', '0')
$preview = go run . @edit --dry-run | ConvertFrom-Json
$preview.diff
go run . @edit --if-sha256 $preview.sha256
```

The new test links to `#RQ3`. Removing its source would leave a dangling
reference, so `go run . remove $file requirement RQ3` fails without a write.
Use [workspace queries](docs/editing.md#workspace-queries) to inspect
references. [Bundle](docs/composition.md) to preserve the original files
or merge compatible drafts into one new editable library.

## Work with an agent

Use `ldl mcp --file FILE --stdio` in an MCP client. Ask the agent to
inspect the rule, stage a change and show `ldl_diff` before `ldl_save`.
For HTTP, `ldl mcp --folder DIR --recursive` prints the connection details
and stays in the foreground. Add `--background` to return to your shell.
Keep the token private. See [client setup and shutdown](docs/editing.md#mcp).

For a shared rule such as “audit every user edit”, try
`go run . explain sales --governance docs/examples/governance.ldl --scope userEdits`.
The [audited edit walkthrough](docs/adoption.md) shows how to trace a
policy to the affected operation and detect a missing audit call.
See the [project wiki](https://github.com/DevPossible/LogicDefinitionLibrary/wiki)
and [workflow guide](docs/workflows.md) for related tasks.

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

Use `ldl version --check` or `ldl update --check` to ask GitHub for the latest
release. Ordinary commands stay offline. After `npm install -g @devpossible/ldl@latest`,
preview project changes with `ldl update --skills`. Add `--apply` to back up
and replace recognized, unedited skills. [Review local edits separately](docs/cli.md#export-and-update-skills).

## Start with a project skill

Run `ldl init` in your project root and choose the work you want to do.
LDL installs the matching skill in the detected project agent folders.
Describe your goal to your agent after installation.

| Goal | Noninteractive setup | Skill |
| --- | --- | --- |
| [Publish a library](https://ldlspec.com/#publisher) | `ldl init --workflow publish` | [ldl-publish](skills/ldl-publish/SKILL.md) |
| [Extract an existing library](https://ldlspec.com/#extraction) | `ldl init --workflow extract` | [ldl-extract](skills/ldl-extract/SKILL.md) |
| [Migrate an app](https://ldlspec.com/#migration) | `ldl init --workflow migrate` in the original project | [ldl-extract](skills/ldl-extract/SKILL.md) |
| [Consume an LDL](https://ldlspec.com/#consumer) | `ldl init --workflow consume` in the destination | [ldl-consume](skills/ldl-consume/SKILL.md) |

To add a workflow, run `ldl install --workflow consume`. Select one agent with
`--agent claude` or let LDL detect all supported folders. With no match,
interactive setup offers a choice and unattended setup uses `.agents/skills`.
Existing customizations are preserved. See [agent paths and manual installation](docs/cli.md#project-setup).

The CLI ships only the three general skills. The [discount example](docs/cli.md#run-a-local-example)
and [PowerShell sales pilot](docs/enterprise.md) live in this repository.
Use a checkout for those exercises. If you used v0.4.0, replace `ldl init --out`
with a workflow choice and use `ldl export --out review` for manual skill copies.

Try the [guided walkthroughs](https://ldlspec.com/walkthroughs) or trace the
discount example from this checkout. The command below shows which root
needs rounding, the selected version, its source hash and the case count.

```sh
ldl explain example/round --manifest docs/examples/discount.consumer.ldl
```

The [.NET and JavaScript experiment](docs/portability.md) shows how to
test the same rule in two runtimes and roll back a change in rounding.
The agent reads upstream tests directly and proposes missing requirements for
review. The checks replay selected cases. The app exercise distinguishes a
.NET model reload from a real Go process restart.

## Publish a library

Install the publisher skill in your library project. Give the agent your policy or a reviewed draft from an existing system.

> Create a sales review library. Define what happens when a review is missing or has no note. Draft the tests and show me the release before publishing.

1. **Install the publisher skill.** Run `ldl init --workflow publish` in the library repository.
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

1. **Install the extraction skill.** Run `ldl init --workflow extract` in the existing project. Keep the draft in a separate directory.
2. **Choose the operation.** Ask the agent to trace the summary at a fixed revision. Identify callers and exclude unrelated features such as editing notes.
3. **Trace dependencies and effects.** Follow calls through both readers. Record data access, permissions, versions, side effects and any unknown provider behavior.
4. **Capture observed behavior.** Inventory source tests down to each assertion and parameter row. Replay them and label additional probes separately. Record results, errors and calls in order.
5. **Draft rules and scenarios.** Link each proposed rule and Gherkin case to evidence from code, tests or requirements. Flag contradictions and missing examples.
6. **Resolve discrepancies.** Decide which behavior consumers should rely on. Document intentional changes and retain the original observations.
7. **Hand off the reviewed draft.** Bring the approved draft and cases to the publisher project. Install the publisher skill there to validate and package the library.

## Migrate an application

Install the extraction skill in the original application. Ask the agent to map what users and connected systems experience across every target.

> Map our review dashboard for a new web client. Keep the existing API. Trace sign-in, missing reviews and offline behavior, then show me what we still need to verify.

1. **Install the extraction skill.** Run `ldl init --workflow migrate` in the source project. Ask the agent for an application profile and a separate coverage report.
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

After installing the consumer skill, a developer could give the agent one request.

> Review our dashboard against the sales LDL. Show the status and latest note.
> Update the manifest, check dependencies and adapt the existing code and tests.

The [proposed consumer workflow](https://ldlspec.com/#consumer) has eight steps.

1. **Install the skill.** Run `ldl init --workflow consume` in the application. Review any library-specific catalog and instructions supplied by the publisher.
2. **Discover applicable rules.** The agent compares existing code or new requirements with the library catalog.
3. **Update the manifest.** The agent preserves existing entries and proposes the operations, targets and resource bindings the app needs.
4. **Generate the Resolved LDL.** For local functions, `ldl resolve` follows the pinned dependencies. Use the PowerShell pilot for the sales example.
5. **Validate compatibility.** Run `ldl validate` for local function pins. Have the agent check target platforms, installed packages, permissions and available resources.
6. **Prepare dependencies.** The agent installs or updates approved packages and configures bindings. Recheck the plan and stop on unresolved conflicts.
7. **Implement or update the code.** The translator derives a brief and Gherkin scenarios from the Resolved LDL. The agent uses both to write native code and test adapters.
8. **Verify and integrate.** Run the scenarios and application tests, review the diff and commit the approved files. Routine builds check for drift offline without calling an agent.

The [manifest](docs/examples/consumer.ldl) requests one entry, `sales.reviews.summary`.
The **Resolved LDL** includes that entry and the internal status and note readers.
It excludes the editor and approval handler. The **lockfile** records the exact
versions and hashes needed to reproduce the selection.

The PowerShell prototype demonstrates [selection](docs/examples/Get-ReviewPlan.ps1),
[translation and drift checks](docs/enterprise.md) for this example. Dependency
installation and native code generation are proposed parts of the agent workflow.

## Explore the design

- [From an assertion to a requirement](docs/behavioral-contracts.md) links
  tests to constraints and validations. See [why one passing test left an open requirement](docs/behavioral-contracts.md#what-the-net-to-go-pilot-caught)
  in the .NET to Go pilot. Follow [two tasks with the same name](docs/examples/tasks.acceptance.ldl)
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
  through approval to a versioned event in [checkout](docs/examples/checkout.ldl).
- [Selecting entries and database access](docs/selection.md) shows how a module shares
  resource names and how the consumer selects only the code and bindings it needs.
- [Publisher and consumer walkthrough](docs/workflows.md) follows one dependency through a breaking change.
- [Discount](docs/examples/discount.ldl) and [rounding](docs/examples/round.ldl) are illustrative inputs.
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
an API. The [application profile](docs/examples/dashboard.application.ldl) shows
how to keep database privileges on the server.

This is a public mirror. The [website](https://ldlspec.com/) deploys separately.
