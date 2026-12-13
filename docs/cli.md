# Use LDL from the command line

**LDL-4 · experimental** · [Design](design.md) · [Decision 0017](decisions/0017-go-cli.md)

Start with a question about a one-cent purchase. At 50% off, does the
customer save zero cents or one? The discount rule calls a rounding rule.
The CLI shows exactly which version supplies that answer and carries the
publisher's examples into a native implementation brief.

## Run a local example

The npm launcher requires Node.js 22 or later. Alternatively, download the
matching [standalone executable](https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest)
and [verify it](#release-and-recovery). Rename it to `ldl` or `ldl.exe` on
your PATH. On Linux and macOS mark it executable with `chmod +x ldl`.

```sh
npm install -g @devpossible/ldl
ldl version
ldl init --out pricing
cd pricing
ldl validate
ldl plan
ldl resolve --out selection
ldl translate
ldl verify --locked --offline
```

`init` creates a [manifest](examples/discount.consumer.json) named `ldl.json`
and copies the [discount](examples/discount.ldl.json) and [rounding](examples/round.ldl.json)
snapshots. There are no network calls. The illustrative examples remain drafts.

| Command | What to expect |
| --- | --- |
| `validate` | Check the local manifest, every declared source, pins, graph and case references. Report two operations and 15 cases. |
| `plan` | Print the proposed lock as JSON. Look for `example/round@1.0.0#nearest` before `example/discount@1.0.0#discount`. |
| `resolve` | Save `ldl.lock.json` and the selected documents in `resolved.json`. Use a fresh directory to inspect the selection independently. |
| `translate` | Recompute the selection and write those two files plus `implementation.md` and `cases.feature` to a new directory. No prior resolve is needed. |
| `verify` or `check` | Compare the entire translated directory with the expected file set and bytes. Both spellings are read-only, locked and offline. |

`--manifest` defaults to `ldl.json`. `--out` defaults to `generated` for
resolution, translation and verification. Use a separate path for each
candidate. Commands return 0 on success and 1 with a diagnostic on failure.
The manifest target is a local label. It makes no platform compatibility claim.

## Bring another function

1. Ask the agent to read the original tests and their helpers directly, propose
   missing constraints and separate observations from decisions. Review the
   [evidence](behavioral-contracts.md). Nothing in the CLI discovers source tests.
2. Use one `ldl-draft/1` document per function. Give it an `owner/name` ID,
   an exact `X.Y.Z` version, license, signature like `discount(cents, percent) -> integer | error`,
   named rules and nonempty cases. Each case needs an ID, a rule, an argument
   array and exactly one of `result` or `error`. Every rule needs a case.
   Only pure functions with empty `access` and `requires` are supported.
3. In the manifest, name roots as `owner/name@X.Y.Z#function`. List the
   reviewed files relative to the manifest, including children. Record the
   lowercase SHA-256 of their original bytes. Preserve LF line endings. A
   digest cannot authenticate a new source. Review it before pinning.
4. A call such as `round.nearest` uses the dependency alias `round`. Each
   alias must resolve once. Reject missing pins, cycles, multiple versions of
   a library and unknown fields. A shared child appears once. The lock records
   all source pins and the selected edges. Only reachable functions contribute
   cases. The two local `tie` cases have distinct library-qualified IDs.

## Give the agent the brief

> Implement the selected functions using our project conventions. Expose
> only the requested roots. Bind each scenario to our test runner. Preserve
> every expected value. Report contradictions and any case you cannot run.

Check the one-cent tie in both libraries. Make the discount implementation
round down and confirm that a native test fails. Verification alone will
still pass if the translation is untouched. It checks generated artifacts
and pins. Your runner establishes the behavior of your code.

Commit the manifest, snapshots, generated directory, reviewed implementation
and test bindings together. Run `ldl verify --locked --offline` before the
native build and run the actual tests too. Edit one generated scenario and
repeat verification. It should fail and preserve the edit. Update a rule
in a separate candidate directory, review the diff and rerun the suite.
Revert the adoption commit to restore the previous snapshot and bindings.

## Export and update skills

From v0.4.0, `ldl export --list` prints every embedded path without writing
files. `ldl export --out ldl-kit` unpacks a new directory. Both commands run
offline. The export includes the draft, examples, `skills/ldl-extract`,
`skills/ldl-sales-reviews` and `ldl-helper`. The sales skill lists the SHA-256
of each local bundle file. PowerShell 7 is needed only to run the pilot scripts.

The CLI does not check GitHub for updates. Compare `ldl version` with the
[latest release](https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest).
For npm, run `npm install -g @devpossible/ldl@latest`. Otherwise verify
the new executable before replacing it. Export into another fresh directory
and review the changes, for example with
`git diff --no-index ldl-kit/skills new-kit/skills`. Update the entire
reviewed skill directory in your project and retain any local customizations.
Updating the CLI leaves previously exported files alone.

## Scope and next decisions

| Draft scenarios | Owner and next evidence |
| --- | --- |
| F-001, F-004, F-005 | CLI resolves local functions and translates cases. Next, compare [.NET and JavaScript](workflows.md#first-experiment), including a shared child, a pin conflict, a broken tie and rollback. |
| F-002, F-003 | Keep resources, workflows and events in the [PowerShell sales example](enterprise.md) and design fixtures. Add target and permission checks before accepting those formats in Go. |
| F-006, F-009 | Agent inventories evidence and drafts requirements. Review omissions against upstream tests. |
| F-007, F-008, F-010 | Agent and native adapters own UX, validation timing and ordered observations. Future translations must carry those IDs and reject partial evidence. |

Next, add `explain` for dependency paths and compare native observations
against locked cases. A later receipt can cover managed native files and
bindings. `install` and `update` need a trusted source policy. `publish`
needs release review and redistribution terms. Git handles rollback today.
There is no automatic package installation, model call or registry resolver.

## Release and recovery

Use Go 1.25 or later for development. Run `go vet ./...`, `go test -cover ./...`
and `go run . validate --manifest docs/examples/discount.consumer.json`.
Follow the [release checks](development-environment.md). The same Conventional
Commit version feeds the Go executable and npm metadata. The source package
version is a staging placeholder. The release job stages on Linux to preserve
Unix execute bits.

Use the GitHub CLI to verify a download before running it. Substitute the
actual filename for your platform.

```sh
gh attestation verify ldl-linux-amd64 --repo DevPossible/LogicDefinitionLibrary --signer-workflow DevPossible/LogicDefinitionLibrary/.github/workflows/publish-npm.yml
```

For new releases, sign the tag with the release SSH key. Include a
`Release-SHA256: <digest>` line in the tag message. Calculate the digest
in a directory containing only the six executables and the npm tarball
from the same tested pipeline with `LC_ALL=C bash -c 'sha256sum -- * | sha256sum'`.
Attach only the six executables to GitHub. The [release workflow](https://github.com/DevPossible/LogicDefinitionLibrary/blob/main/.github/workflows/publish-npm.yml)
checks the tag, packs the same binaries on Linux and verifies all seven
files against the signed digest. It signs the downloads with Sigstore
through GitHub attestations. The two older tags use reviewed file digests
for retrospective attestations. Their original tags remain unchanged.
Stable releases test the tarball on Windows, Linux and macOS before npm
trusted publishing with provenance.

The first package version requires an authorized npm maintainer. Publish
the verified tarball once, then run `npm trust github @devpossible/ldl --repo DevPossible/LogicDefinitionLibrary --file publish-npm.yml --allow-publish --yes`.
For retries, dispatch the workflow on main with the existing release tag.
It defaults to verification only. With publishing selected, an identical
registry version succeeds and a different digest fails. The workflow checks
the public registry for up to ten minutes after npm accepts an upload. If
that times out, check `npm stage list @devpossible/ldl` and `npm view
@devpossible/ldl@0.3.0 dist.integrity` for the release version before retrying.
Never move a tag or overwrite a version. Pin the previous known-good release
to recover.
