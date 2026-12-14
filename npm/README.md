# @devpossible/ldl

Install the [Logic Definition Library](https://ldlspec.com/cli) CLI with
Node.js 22 or later. Run it from your project root.

```sh
npm install -g @devpossible/ldl
ldl version
ldl init
```

Choose `publish` to author a library, `extract` to convert existing logic,
`migrate` to characterize an application or `consume` to adopt a library.
LDL installs the selected skill in detected project agent folders. If none
exist, choose an agent or press Enter for `.agents/skills`.

```sh
ldl init --workflow extract
ldl install --workflow consume --agent claude
ldl export --list
ldl export --workflow publish --out review
```

Use `--workflow` to skip prompts. An existing custom skill is preserved.
Compare it with a manual export before updating. Restart your agent if needed
and describe the outcome you want. Migration and extraction share one skill.

Use `ldl version --check` or `ldl update --check` to check GitHub explicitly.
To upgrade, run `npm install -g @devpossible/ldl@latest`. In your project,
`ldl update --skills` previews offline changes. Add `--apply` to back up and
update recognized copies. Customized skills are preserved and reported.

Author `.ldl` files in TON. Use `project.ldl` as the project manifest.
Legacy `.ldl.ton` files and the older `ldl.ton` manifest remain supported.
`ldl read FILE` checks a single document's TON schemas and emits JSON.
`ldl validate` checks pinned sources, rules and their dependency graph.
`ldl gherkin FILE` exports recognizable Given, When and Then requirements.
It includes prose as comments. Add `--out NEW.feature` to write a fresh file.
Use `ldl explain owner/name --manifest project.ldl` to trace a dependency to
its callers. The [CLI guide](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/cli.md)
includes a working example.

## Review features and import a library

```sh
ldl create checks.requirements.ldl --id F-1 --title "Check a release" --dry-run
ldl LibraryImport ../library --targetdir ./project
```

Inspect the preview before creating the file without `--dry-run`.
The browser copies confirmed selections with their relative paths and
refuses overwrites. Use [scenario review](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/requirements.md)
to export approved IDs with `ldl gherkin FILE --strict`. Check typed links
with `ldl links --workspace FILE` and render all review statuses with
`ldl markdown FILE`. See the [traceability walkthrough](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/traceability.md).

## Edit and verify a workspace

Start each LDL document's root object with `specVersion = "1.0"` without
keys or `specVersion = "1.1"` with `entityKeys`. Upgrade on a copy and
review changed pins before adoption. See the [migration guide](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/ton.md#move-a-v070-project).

On a disposable copy of the discount example, preview a new rule and test.

```sh
ldl get discount.ldl requirement D1
ldl add discount.ldl requirement D3 --given "a valid price in cents" --when "the discount rate is zero percent" --then "the amount saved is zero cents" --case-id zeroRate --arg-number 300 --arg-number 0 --result-number 0 --dry-run
```

Replace `--dry-run` with `--if-sha256 HASH` using the returned source hash.
Use `ldl mcp --file discount.ldl --stdio` with an agent client. For
local HTTP, `ldl mcp --folder . --read-only` reports the connection details
and blocks. Add `--background` to launch a separate server. Review
[scope, tools and recovery](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/editing.md).

Use `ldl bundle` to transport original bytes or `ldl merge` to make a new
library. For consumer policy, inspect `ldl plan --adoption MANIFEST` and
check the [governed edit](https://github.com/DevPossible/LogicDefinitionLibrary/blob/v0.10.0/docs/adoption.md)
with independent observations.

The package includes the Go CLI for Windows, Linux and macOS on x64 and
ARM64. No install scripts or runtime downloads are required. The
[examples and sales pilot](https://github.com/DevPossible/LogicDefinitionLibrary/tree/v0.10.0/docs/examples)
stay in the source repository. See the [project wiki](https://github.com/DevPossible/LogicDefinitionLibrary/wiki).
