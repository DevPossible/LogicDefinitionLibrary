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

The package includes the Go CLI for Windows, Linux and macOS on x64 and
ARM64. No install scripts or runtime downloads are required. The
[examples and sales pilot](https://github.com/DevPossible/LogicDefinitionLibrary/tree/main/docs/examples)
stay in the source repository.
