# Logic Definition Library

Follow AA-SDLC with the project mapping in `aa.config.yaml`. The initial architecture
is tracked in LDL-1.
Read the current design and decisions before proposing changes. Preserve the distinction
between draft scenarios and approved requirements. Pull approved feature files from
Confluence using the supplied scripts. Keep credentials and local agent state out of Git.

## Working context

This is the source repository for the draft, examples, skills, Go CLI and PowerShell pilot.
Start with [the overview](README.md), [architecture](docs/design.md),
[decisions](docs/decisions/) and [workflows](docs/workflows.md).
All four workflows start with a project skill and an agent request. Library
conversion and application migration share the extraction skill. Keep both paths
distinct from publication and consumption in the [README](README.md).
The [consumer walkthrough](docs/enterprise.md) and [selection example](docs/selection.md)
explain the Resolved LDL. The [Go CLI](docs/cli.md) handles local function drafts.
The broader resolver and portable format are proposals.
The [UX intent draft](docs/ux-intent.md) briefs the consuming agent on user
goals and outcomes. Keep control, layout and platform choices with the consumer.
The next experiment after approval compares independent .NET and JavaScript
implementations, including offline verification and rollback.

## Check and publish

Use PowerShell 7 at the repository root. See [setup](docs/development-environment.md).
Run `./build.ps1 -Lint` and `./test.ps1`. Run `./pack.ps1` on a clean commit to check
the archives. Run `go vet ./...` and `go test -cover ./...` for the Go CLI.
Use the Linux package job for release files. Keep generated outputs out of commits.
Use `./scripts/get-version.ps1` in a full checkout with release tags. The helper
and skills share the repository release version. Keep example library pins separate.

Push to GitLab. Protected branches mirror to [GitHub](https://github.com/DevPossible/LogicDefinitionLibrary).
Treat everything committed here as public. Verify CI and the mirrored commit.
The separate `website-ldlspec-com` repository owns [LDLSpec.com](https://ldlspec.com/)
and imports reviewed examples by commit. Coordinate changes to the site and skill
previews there under LDL-2.
