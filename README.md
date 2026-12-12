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
There is no production registry or general-purpose CLI.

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

## Choose a skill

| Starting point | Agent instructions | Output |
| --- | --- | --- |
| New requirements | [Publisher preview](https://ldlspec.com/#preview-publisher) | Proposed workflow for a versioned library and its consumer skill |
| An existing application | [Extraction skill](skills/ldl-extract/SKILL.md) and [preview](https://ldlspec.com/#preview-extraction) | A separate draft with evidence, tests and unresolved decisions |
| A feature that needs published rules | [Consumer preview](https://ldlspec.com/#preview-consumer) and [sample template](scripts/reviews.skill.in) | Selected operations, an implementation brief and Gherkin scenarios |

The application team owns its native implementation and can expose it through
an API. The [application profile](docs/examples/dashboard.application.json) shows
how to keep database privileges on the server.

This is a public mirror. The [website](https://ldlspec.com/) deploys separately.
