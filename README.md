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

This repository is the public mirror of the LDL specification, tools and examples.
The [website](https://ldlspec.com/) is maintained separately. Start with the
[skill previews](https://ldlspec.com/#skills) to compare the proposed workflows.
