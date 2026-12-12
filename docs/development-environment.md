# Development environment

LDL-1 · [Architecture](design.md)

This is a specification repository. Git 2+ and PowerShell 7+ are the prerequisites.
The package-manager examples in `aa.config.yaml` assume the relevant repositories are
configured. The scripts need no downloaded modules, services, containers or application SDK.
Use the repository root as the working directory.

| Command | Scope |
| --- | --- |
| `./initialize.ps1` | Check prerequisites and create local conventional folders |
| `./build.ps1 -Lint` | Check documents, AA-SDLC provenance and generated artifacts, then build the offline sales skill |
| `./test.ps1 -Tier unit -Filter 'Examples*'` | Recompute the sample vectors using decimal arithmetic |
| `./test.ps1 -Tier unit -Filter 'Checkout*'` | Check definition references, scripted resource calls and quote outcomes |
| `./test.ps1 -Tier unit -Filter 'Approval*'` | Replay individual commands from serialized workflow state |
| `./test.ps1 -Tier unit -Filter 'Selection*'` | Check selected code, imports, bindings and field-level policy failures |
| `./test.ps1 -Tier unit -Filter 'Dashboard*'` | Check the illustrative UX brief against API fields, states and journey references |
| `./docs/examples/Get-ReviewPlan.ps1` | Preview the example dashboard plan without external services |
| `./test.ps1` | Run all available checks and show empty tiers |
| `./pack.ps1` | Archive the draft, extraction skill and sample consumer skill separately under .dist |

AA-SDLC 0.6.0 initialized the project. Codex skills are installed at user scope.
Run `aa setup -targets codex` for an agent without them. Fresh clones can run
`aa init` to install local Git hooks. Keep the bundled feature tooling in sync with
the framework. Use Confluence as the knowledge root.
Pull approved scenarios with `ConvertFrom-FeaturePage` in `scripts/aa-sdlc/AaFeatures.psm1`
using the page address and version. Do not hand-edit generated features.

The LDL Jira project tracks the source under LDL-1 and the website under LDL-2.
Story work uses Subtask beneath Story, and investigation uses Task.
The initial board has To Do, In Progress, In Review and Done. Add Refined and Planned
before In Progress and Accepted before Done, map each to a board column, verify transitions
including return from review, and complete the mappings in the config (R-41, R-43).

## Verify the public mirror

Maintainers push source changes to GitLab. The push mirror publishes protected
branches to [GitHub](https://github.com/DevPossible/LogicDefinitionLibrary).
After a change to main, check the source pipeline and compare the two commit IDs
from a GitLab checkout.

```powershell
git ls-remote origin refs/heads/main
git ls-remote https://github.com/DevPossible/LogicDefinitionLibrary.git refs/heads/main
```

Confirm the mirror reports a successful update after the source push. A manual
copy can make the IDs match even when automation is broken. If the histories
diverge, review the commits on both sides before retrying. The mirror preserves
divergent refs.

## Website

The [public working draft](https://ldlspec.com/spec) is deployed from a separate
website repository. A site maintainer refreshes its examples from a reviewed
source revision. Changing a contract here does not automatically publish it.

## Open work

No doctrines have been approved (R-48). The specification, product language,
formatter and analyzer baseline, feature runner and supported runtime matrix
are open. There are no integration or end-to-end tests or executable approved features yet.
The example check is a consistency check. It cannot certify an implementation.
