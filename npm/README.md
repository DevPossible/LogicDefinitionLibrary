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

Author libraries as `*.ldl.ton` and use `ldl.ton` as the project manifest.
`ldl read FILE` checks a single document's TON schemas and emits JSON.
`ldl validate` checks pinned sources, rules and their dependency graph.
Use `ldl explain owner/name --manifest ldl.ton` to trace a dependency to
its callers. The [CLI guide](https://github.com/DevPossible/LogicDefinitionLibrary/blob/main/docs/cli.md)
includes a working example.

## Edit and verify a workspace

Start each TON object with `specVersion = "1.0"` without keys or
`specVersion = "1.1"` with `entityKeys`. Preserve original bytes when
upgrading an older document. Review every changed pin before adoption.

On a disposable copy of the discount example, preview a new rule and test.

```sh
ldl get discount.ldl.ton requirement D1
ldl add discount.ldl.ton requirement D3 --text "Zero percent saves nothing." --case-id zeroRate --arg-number 300 --arg-number 0 --result-number 0 --dry-run
```

Replace `--dry-run` with `--if-sha256 HASH` using the returned source hash.
Use `ldl mcp --file discount.ldl.ton --stdio` with an agent client. For
local HTTP, `ldl mcp --folder . --read-only` reports the connection details
and blocks. Add `--background` to launch a separate server. Review
[scope and recovery](https://github.com/DevPossible/LogicDefinitionLibrary/blob/main/docs/editing.md).

Use `ldl bundle` to transport original bytes or `ldl merge` to make a new
library. For consumer policy, inspect `ldl plan --adoption MANIFEST` and
check the [governed edit](https://github.com/DevPossible/LogicDefinitionLibrary/blob/main/docs/adoption.md)
with independent observations.

The package includes the Go CLI for Windows, Linux and macOS on x64 and
ARM64. No install scripts or runtime downloads are required. The
[examples and sales pilot](https://github.com/DevPossible/LogicDefinitionLibrary/tree/main/docs/examples)
stay in the source repository.
