# Development environment

LDL-1 · [Architecture](design.md)

Use Git 2+, Go 1.25+ and PowerShell 7.4+ for source builds and signing tests.
The package-manager examples in `aa.config.yaml` assume the relevant repositories are
configured. The CLI includes the TON reader. The interactive import browser
uses `golang.org/x/term` for keyboard input and dimensions and `golang.org/x/sys`
for Windows console modes. The [notices](../src/cli/TERMINAL-LICENSE) ship
in `ldl licenses`. Run `./initialize.ps1` once with network access
to populate the Go module cache. Set `GOPROXY=off` for offline builds.
PowerShell runs the local reader from Go source by default. For repeated runs,
set `LDL_CLI` to the absolute path of your freshly built executable. Packaged
PowerShell pilots need that variable or a TON-capable `ldl` on PATH.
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
| `go build -o .build/ldl.exe .` | Build a local executable for the following checks |
| `go run . gherkin docs/examples/discount.ldl.ton` | Preview one requirement scenario and one prose requirement comment |
| `./scripts/Test-Adoption.ps1 -Cli .build/ldl.exe` | Compare the PowerShell selection and Node.js observations, upgrade a policy and roll back offline |
| `./scripts/Test-Portability.ps1 -Cli .build/ldl.exe` | Compare the .NET 8 and JavaScript pricing implementations |
| `./scripts/measure-workspace.ps1 -CLI .build/ldl.exe` | Compare 500 staged edits with separate CLI processes on a disposable 50,000-line draft |
| `./scripts/get-version.ps1` | Print the repository version from a full checkout with tags |
| `./src/ldl.ps1 help` | Show the offline sales review helper commands |
| `./pack.ps1` | Lint, test, archive and smoke-test the helper, both skills and draft under .dist |

Run `go vet ./...` and `go test -cover ./...` for the Go CLI, including
workspace queries, batch edits, MCP transports and recovery. See the
[editing guide](editing.md) for client setup and recovery on the same account.

## Measure workspace performance

The mandatory `measure-workspace` job on main and tags runs the Linux CLI
on a disposable 50,000-line draft with 500 edits. It keeps
`.build/workspace-measurements.json` as a job artifact. Branch pipelines
offer the job manually. Signing requires it to pass.

```powershell
./scripts/measure-workspace.ps1 -CLI .build/ldl.exe > .build/workspace-measurements.json
./scripts/Test-WorkspaceLimits.ps1 -Path .build/workspace-measurements.json
```

| Measurement | Release limit |
| --- | --- |
| Warm lookup latency, p95 | 25 ms |
| Staged edit latency, p95 | 500 ms |
| Peak server memory | 128 MiB |
| Largest reply | 4 KiB |

## Project setup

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

## Prepare a repository release

Start with a clean full checkout and fetch GitLab tags. The first repository
release is `0.2.0`. On a release commit the version stays fixed. For subsequent
work use the highest reachable stable `vMAJOR.MINOR.PATCH` tag and examine
non-merge commits since it. Take the largest applicable increment once.

| Conventional Commit | Increment |
| --- | --- |
| Breaking header such as `feat(cli)!:` or a `BREAKING CHANGE:` / `BREAKING-CHANGE:` footer | Major, including before 1.0 |
| `feat:` or `feat(scope):` | Minor |
| Fix, maintenance or other change | Patch |

Use `./scripts/get-version.ps1 -Verbose` to check the candidate. Write release
notes in `docs/releases/<version>.md`. GitLab fetches full history and runs
`./pack.ps1`. The verify job produces four ZIPs and `SHA256SUMS` inside
`.dist/<commit>/`. The ZIP names carry the version. The directory identifies
the build. The `cli` job runs Go vet and tests, then cross-compiles the binaries.
The Linux `package` job stages them with Node.js 24, tests the npm tarball
offline and collects both sets of downloads. Use the [CLI release procedure](cli.md#release-and-recovery).
Example pins, schema revisions and the website have separate lifecycles.

The `portability` job runs [both native consumers](portability.md) on Linux.
Before changing a bundled skill, add its last released fingerprint to
`releasedSkills` in `src/cli/update.go` and test the upgrade from that release.

## Sign and promote a release

After release approval and successful `package` and `portability` jobs, run
`sign-release` manually on protected `main`. The protected, hidden and masked
`LDL_TAG_SIGNING_KEY_B64` variable is scoped to `release-signing`. The job
signs and verifies a tag object without pushing it. Keep `v*` restricted to
maintainers. Download `package` and `sign-release` artifacts from that same
pipeline to `.build/release`. On a clean checkout of its commit with
PowerShell 7.4+, Git and OpenSSH, run

```powershell
$dist = ".build/release/.dist/$(git rev-parse HEAD)"
$tag = '.build/release/release.tag'
./scripts/Test-Release.ps1 -Directory $dist -Version (./scripts/get-version.ps1)
./scripts/Release-Tag.ps1 -Directory $dist -TagFile $tag
```

Review the commit, version and seven-file digest. Verification uses
`.github/ci-release-signers`. To push that exact signed object to GitLab,
repeat the last command with `-Promote`. This checks that main still points
at the release commit. Check the mirror and tag pipeline. Confirm the rebuilt
files match the signed digest. Publish the six CLI executables and release notes. Check the
downloaded bytes against CI and verify the GitHub attestations and npm integrity.
Never move a published tag. Restore an earlier verified bundle for rollback.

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
are open. The integration tier checks governance selection. End-to-end tests
exercise the installed command boundary, source links and MCP server lifecycle.
The feature importer found no approved scenarios. Keep fixture checks and
independent execution results separate from product approval.
