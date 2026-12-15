# Use LDL from the command line

**CLI 0.10.0 · experimental** · [Release notes](releases/0.10.0.md) · [Design](design.md) · [CLI decision](decisions/0017-go-cli.md)

See [combining documents](composition.md) for `bundle`, `unbundle`,
`merge` and offline use of a bundled manifest.

## Import a library

With CLI 0.10.0, choose a source folder and optionally a destination.

```sh
ldl LibraryImport ../library
ldl LibraryImport ../library --targetdir ./project
```

The browser shows the source and destination above two columns. The left
side lists folders and files with checkboxes. The right side lists the
selected paths and their total, even when a folder is collapsed. By default
LDL copies to the current directory. `library-import` is an alias.

| Key | Action |
| --- | --- |
| Up / Down, Page Up / Page Down | Move through the library |
| Space | Toggle a file or fold a folder |
| Left / Right | Collapse or expand a folder |
| A | Select all files, including collapsed folders, or clear all |
| `[` / `]` | Scroll the selected paths |
| Enter, then Y | Review the destination and confirm the copy |
| N at confirmation | Return to the browser |
| Q or Ctrl+C | Cancel |

With redirected input or output, enter a displayed row number on its own
line to toggle it. Use `n` and `p` to page, `a` for all, `import` to
review, then `y` to confirm. Use `q` to cancel. End of input cancels.

The scan checks `.ldl` and legacy `.ton` documents recursively against LDL's built-in
profiles and skips invalid inputs, links, `.git` and `node_modules`. The
browser shows how many candidate documents failed validation. Choose any
required dependencies too. Import copies only your selection, preserves
original bytes and relative paths, and leaves source files in place. For
example, `pricing/round.ldl` goes to `project/pricing/round.ldl`.
It does not resolve dependencies, rewrite pins or update a project manifest.
To pin documents with their dependencies and check them for updates later,
use `ldl project reference add FEED --browse`. See [distribution](distribution.md).

LDL rechecks the selected source digests and all destinations before copying.
Existing paths stop the import. New files are staged on the target filesystem,
which must support hard links. If publication of a later file fails, LDL
removes earlier copies that still match its staged files. A process crash
can leave partial output. Review the target before retrying.

## Project setup

Install with Node.js 22 or later, then run the CLI in your project directory.

```sh
npm install -g @devpossible/ldl
ldl version
ldl init
```

Alternatively, download the matching [standalone executable](https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest)
and [verify it](#release-and-recovery). Rename it to `ldl` or `ldl.exe` on
your PATH. On Linux and macOS mark it executable with `chmod +x ldl`.

Choose a workflow by name or number. Both `init` and `install` use the same
installer. Use `install` when adding another workflow. Either command accepts
`--workflow` to skip prompts and `--agent` to select one destination.

| Workflow | Skill | Where to run the command |
| --- | --- | --- |
| `publish` | `ldl-publish` | Library project, to turn requirements into reviewed rules and cases |
| `extract` | `ldl-extract` | Existing library, to characterize its behavior and read source tests |
| `migrate` | `ldl-extract` | Source app, to map its surfaces, journeys and dependencies |
| `consume` | `ldl-consume` | Destination project, to implement a reviewed contract |

```sh
ldl init --workflow extract
ldl install --workflow publish --agent claude
```

LDL checks only the current directory. It installs the entire selected skill
into every matching destination, once per path. No global configuration is changed.

| Existing folder | Explicit agent | Destination |
| --- | --- | --- |
| `.agents` or `.codex` | `agents` or `codex` | `.agents/skills` |
| `.claude` | `claude` | `.claude/skills` |
| `.github` | `github` | `.github/skills` |
| `.cursor` | `cursor` | `.cursor/skills` |
| `.gemini` | `gemini` | `.gemini/skills` |

Without a match, interactive setup offers these destinations. Press Enter
for `.agents/skills`. With an explicit workflow and no match that default
is automatic. Review the printed paths. Reopen the agent if it caches skills,
then describe your goal. Installation creates no sample project or manifest.

An identical skill is left alone. If files differ, are missing or have been
added, LDL preserves the whole skill and reports a conflict with exit code 1.
Other detected destinations can still receive the skill. Use
[manual export](#export-and-update-skills) to compare before merging.

## Run a local example

Use CLI 0.10.0 with the examples from the matching release. For older
projects see [TON authoring and migration](ton.md#move-a-v070-project).

The [samples](https://github.com/DevPossible/LogicDefinitionLibrary/tree/main/docs/examples)
and [PowerShell pilot](enterprise.md) stay in the GitHub repository.
From a checkout, try the one-cent discount. The manifest pins the discount
function and its rounding dependency. Run these commands from the repository
root, using fresh output directories.

```sh
ldl read docs/examples/discount.ldl
ldl validate --manifest docs/examples/discount.consumer.ldl
ldl plan --manifest docs/examples/discount.consumer.ldl
ldl explain example/round --manifest docs/examples/discount.consumer.ldl
ldl resolve --manifest docs/examples/discount.consumer.ldl --out selection
ldl translate --manifest docs/examples/discount.consumer.ldl --out candidate
ldl verify --manifest docs/examples/discount.consumer.ldl --out candidate --locked --offline
```


| Command | What to expect |
| --- | --- |
| `read FILE` | Check one TON document against its built-in profile and author schemas. Print JSON for adapters without following dependencies. |
| `gherkin FILE [--out NEW.feature]` | Export recognizable requirement text as scenarios. Keep prose requirements in comments. |
| `gherkin FILE --strict [--scenario ID] [--executor-tag TAG] [--out NEW.feature]` | Export [reviewed features](requirements.md). Repeat IDs or allowed executor tags. File output includes a separate JSON report on stdout. |
| `gherkin --strict --workspace FILE --out DIR [--check]` | Generate [a workspace](requirements.md#generate-and-check-a-workspace) or verify it offline. |
| `create FILE.ldl --id ID --title TITLE [--workspace FILE] [--dry-run]` | [Start a feature](traceability.md#create-the-first-file). Optionally confirm its content with `--if-sha256 HASH`. |
| `links --workspace FILE` | Check [typed relationships](traceability.md#record-and-check-relationships) across a scope. Also accepts `--folder` or repeated `--file`. |
| `markdown FILE ... [--out NEW.md]` | Render [requirements and governance](traceability.md#amend-a-decision-and-render-the-history) together. Use `--workspace FILE` instead of positional files to render a manifest. |
| `licenses` | Display the TON, Go terminal and system package notices. |
| `validate` | Check the local manifest, every declared source, pins, graph and case references. Report two operations and 15 cases. |
| `plan` | Print the proposed lock as JSON. Look for `example/round@1.0.0#nearest` before `example/discount@1.0.0#discount`. |
| `explain` | Trace every selected root to a pinned operation. See [the example report](#trace-a-dependency). |
| `resolve` | Save `ldl.lock.json` and the selected documents in `resolved.json`. Use a fresh directory to inspect the selection independently. |
| `translate` | Recompute the selection and write those two files plus `implementation.md` and `cases.feature` to a new directory. No prior resolve is needed. |
| `verify` or `check` | Compare the entire translated directory with the expected file set and bytes. Both spellings are read-only, locked and offline. |

`--manifest` defaults to `project.ldl`. If absent, LDL checks the older
`ldl.ton` in the same directory or bundle. An explicit path always wins.
`--out` defaults to `generated` for
resolution, translation and verification. Use a separate path for each
candidate. Commands return 0 on success and 1 with a diagnostic on failure.
The manifest target is a local label. It makes no platform compatibility claim.

## Export requirement scenarios

```sh
ldl gherkin docs/examples/discount.ldl
ldl gherkin docs/examples/discount.ldl --out discount-requirements.feature
```

The default command reads function, domain and acceptance documents. It prints an
English feature to stdout by default or creates a fresh file with `--out`.
The discount example shows D1 as a scenario and D2 as a requirement comment.
Scenario names and `@rule.*` tags carry the requirement identity. Domain
requirements use qualified names. If a requirement has a key, a tag such as
`@RQ1` carries that key.

Recognition requires a `Given`, a `When` and a `Then` in order with one step
per line. A group can continue with `And` or `But`. A requirement with prose
or incomplete steps appears in a comment. Use `ldl translate` for the
selected cases and their expected results. Review [requirement wording](ton.md#requirement-wording)
and [structured edit flags](editing.md#write-requirement-steps).

## Bring another function

1. Ask the agent to read the original tests and their helpers directly, propose
   missing constraints and separate observations from decisions. Review the
   [evidence](behavioral-contracts.md). Nothing in the CLI discovers source tests.
2. Use one `ldl-draft/1` document per function. Give it an `owner/name` ID,
   an exact `X.Y.Z` version, license, signature like `discount(cents, percent) -> integer | error`,
   named rules and nonempty cases. Each case needs an ID, a link to a source
   entry, an argument array and exactly one of `result` or `error`. A source
   can be a rule, the operation or a dependency. Every rule still needs a case.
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

## Edit a draft

The [editing guide](editing.md) covers property flags, insertion by key,
test sources and previewing a key reset through the CLI or MCP. Review
the changed bytes and refresh consumer pins separately.

## Command reference

Run `ldl help` for the available syntax. The guides below include runnable
examples and describe the limits of each operation.

| Command | Role and references |
| --- | --- |
| `help`, `version`, `licenses` | Show usage, the installed version or the embedded TON license. See [setup](#project-setup) and [version checks](#export-and-update-skills). |
| `init`, `install`, `export`, `update --skills`, `update --check` | Install, inspect or update local project skills and check for a CLI release. See [skill setup](#project-setup) and [updates](#export-and-update-skills). |
| `read`, `gherkin` | Check a single document and print JSON, or [export requirement scenarios](#export-requirement-scenarios). |
| `list`, `get`, `search`, `references`, `impact` | Browse a file or [scoped workspace](editing.md#workspace-queries) by name, type, text or incoming links. |
| `add`, `update FILE`, `remove`, `rename` | [Change one draft](editing.md) with property flags and an optional preview. |
| `apply`, `reissue-keys` | [Apply ordered operations](editing.md#rename-and-batch-edits) or [reissue local keys](editing.md#reissue-keys). |
| `rename-workspace`, `recover` | [Preview and apply a cross-file rename](editing.md#review-a-cross-file-rename) or [restore an interrupted group save](editing.md#save-and-recover-multiple-files). |
| `mcp` | Start an agent-managed or local HTTP server. See [client setup and tools](editing.md#mcp). |
| `bundle`, `unbundle`, `merge` | [Transport exact documents or create a fresh draft](composition.md). |
| `project feed`, `project reference` | [Name feeds, pin documents and check for updates](distribution.md). Changes preview until `--apply`. |
| `release index`, `release check`, `release publish` | [Index a release folder, check its version bump and publish it to a folder feed](distribution.md#publish-a-release). |
| `explain`, `plan`, `validate`, `resolve`, `translate`, `verify`, `check` | Follow pinned [function sources](#run-a-local-example), inspect [governance](#inspect-a-governance-set) or [adopt a domain operation](adoption.md). Supported flags depend on the input and command. |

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

## Trace a dependency

Use `ldl explain example/round` in a project with `project.ldl`. For the example
above, the last line shows why the rounding rule belongs in the pricing build.

```text
example/discount@1.0.0#discount -> example/round@1.0.0#nearest
```

The report includes the target, resolved operation, case count, source path,
SHA-256 and every selected chain to that dependency. Narrow the query to
`example/round@1.0.0` or `'example/round@1.0.0#nearest'`. LDL checks the
manifest and pinned bytes before answering. An invalid graph or unmatched
query fails. No output directory, lock or network access is needed.

## Inspect a governance set

From this source checkout, inspect the [draft sales policies](examples/governance.ldl)
before designing an edit. These commands work offline with the source CLI.

```sh
go run . read docs/examples/governance.ldl
go run . explain sales --governance docs/examples/governance.ldl
go run . explain sales --governance docs/examples/governance.ldl --scope userEdits
```

The scoped JSON report follows `sales` through `dataProtection` to policy
`P003`. It requires the `auditSystem` resource. Guidance `G1` recommends
optimistic concurrency. The report includes the original source SHA-256,
status, set membership and any cited decisions. Compare the results with
`--scope persistentStorage` to see why `P002` calls for retention.

Omit `--scope` to include every member. Labels match exactly. A scope with
no matches in the chosen set fails. Choose either `--governance` for a
standalone file or `--manifest` for the existing pinned dependency report.
The [governance profile](ton.md#governance-records) describes declarations.
An application still needs to bind resources and verify its behavior.

### Review inherited obligations

Run these from the checkout. The first command produces a JSON report. The
second deliberately fails because both libraries are drafts and the cases
still need evidence.

```sh
go run . plan --governance docs/examples/reviews.governance.ldl
go run . validate --governance docs/examples/reviews.governance.ldl
```

The [consumer](examples/reviews.governance.ldl) selects the same audit policy
through the organization and the reviews module. Look for both origins on
`P003` and the additional revision requirement `R1` on the definition.
Unknown applicability, unavailable resources, conflicting requirements and
missing or failed observations appear in `blockers`. Invalid references or
changed pins fail before any report is printed.

Both commands accept an optional `--exceptions FILE` supplied by the consumer.
Review its authority independently before use. See [consumer governance](ton.md#consumer-governance)
for the review format and the limits of validation.

### Adopt a domain operation

Use [the audited edit walkthrough](adoption.md) for `--adoption`,
consumer-controlled exceptions, independent `--observations`, fault injection
and offline rollback. Compare the access and policy origins of a note
editor and its read-only dashboard.

## Export and update skills

Run `ldl export --list` to inspect the bundled files. Run `ldl export --out review`
to create `review/ldl-publish`, `review/ldl-extract` and `review/ldl-consume`.
Use `--workflow` with either command to select just one skill. Both `migrate`
and `extract` select `ldl-extract`. Use a new destination and copy the complete
reviewed folder into your agent’s skills directory.

`ldl version` prints the installed version. Only `ldl version --check` and
`ldl update --check` ask GitHub for the [latest release](https://github.com/DevPossible/LogicDefinitionLibrary/releases/latest).
Both report availability without installing anything.
To update npm installations, run `npm install -g @devpossible/ldl@latest`.
Otherwise verify a new standalone executable before replacing the old one.
Updating the CLI leaves installed skills alone. From the project root, run

```sh
ldl update --skills
ldl update --skills --workflow extract --agent claude --apply
```

The first command previews all detected project skills offline. The second
backs up and updates just the Claude extraction skill from the installed CLI.
Omit both filters to apply all recognized updates. The CLI recognizes
unedited skills from 0.5.0 through 0.10.0. Current copies stay in place.
Missing skills require `ldl install`.
The CLI prints each backup path under the agent's `.ldl-backup-*` directory.
Keep backups out of source control. To undo an update, move the new skill aside
and restore the printed backup to its original directory.

Local edits and unknown copies stay untouched and cause a nonzero exit.
Other eligible skills can still update. For manual comparison, run

```sh
ldl export --workflow extract --out review
git diff --no-index .agents/skills/ldl-extract review/ldl-extract
```

Review any differences and merge the files you want. Keep your customizations
and a copy of the previous working skill for rollback.

## Scope and next decisions

| Draft scenarios | Owner and next evidence |
| --- | --- |
| F-001, F-004, F-005 | CLI resolves local functions and translates cases. See the [.NET and JavaScript comparison](portability.md) for a shared child, pin conflict, tie mutation and rollback. |
| F-002, F-003 | The [domain example](adoption.md) selects local calls and checks resource grants. Use the [PowerShell sales example](enterprise.md) and design fixtures for workflows and event delivery. |
| F-006, F-009 | Agent inventories evidence and drafts requirements. Review omissions against upstream tests. |
| F-007, F-008, F-010 | Agent and native adapters own UX, validation timing and ordered observations. Future translations must carry those IDs and reject partial evidence. |

Next, compare native observations against locked cases across more consumers.
A later receipt can cover managed native files and bindings. [Feeds and
references](distribution.md) pin documents from folders, UNC shares and Git
and report updates. Signature checks and redistribution terms remain open.
Git handles rollback today. There is no registry service, model call or
automatic installation during a build.

## Release and recovery

Use Go 1.25 or later for development. Run `go vet ./...`, `go test -cover ./...`
and `go run . validate --manifest docs/examples/discount.consumer.ldl`.
Follow the [release checks](development-environment.md). The same Conventional
Commit version feeds the Go executable and npm metadata. The source package
version is a staging placeholder. The release job stages on Linux to preserve
Unix execute bits.

Use the GitHub CLI to verify a download before running it. Substitute the
actual filename for your platform.

```sh
gh attestation verify ldl-linux-amd64 --repo DevPossible/LogicDefinitionLibrary --signer-workflow DevPossible/LogicDefinitionLibrary/.github/workflows/publish-npm.yml
```

For v0.6.0 onward, use the [protected signing job](development-environment.md#sign-and-promote-a-release).
It signs a Git tag containing `Release-SHA256: <digest>` over the six
executables and npm tarball. The maintainer verifies and promotes that object.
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
