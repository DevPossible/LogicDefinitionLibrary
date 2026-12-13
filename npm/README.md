# @devpossible/ldl

The [Logic Definition Library](https://ldlspec.com/) command line for local,
single-function drafts. Requires Node.js 22 or later for the launcher. The
package includes standalone Go binaries for Windows, Linux and macOS on x64
and arm64. No install scripts or runtime downloads.

```sh
npm install -g @devpossible/ldl
ldl init --out pricing
cd pricing
ldl validate
ldl plan
ldl translate
ldl verify --locked --offline
```

The starter contains a discount rule and its rounding dependency. Expect two
operations and 15 cases. Review the lock, selected documents, implementation
brief and Gherkin under `generated/`. Use a fresh directory for each translation.
Verification compares those files with local pins. Run native behavior tests
separately. The agent reads source tests and writes the implementation.

Read the [CLI guide](https://github.com/DevPossible/LogicDefinitionLibrary/blob/main/docs/cli.md)
for limitations and the separate sales review pilot.
