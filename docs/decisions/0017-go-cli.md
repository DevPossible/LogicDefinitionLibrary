# 0017 Distribute one offline Go CLI through GitHub and npm

**2026-12-12 · Proposed** · LDL-4 · LDL-1 · [CLI guide](../cli.md)

## Context

The PowerShell sales helper has a fixed library and binding model. We need a
small test of the [tooling boundary](0003-tooling.md) using other local rules.
Developers should be able to run the same checks on a laptop and in CI.

## Options

Expanding the scripts would require PowerShell in every consumer. A Node-only
tool would require Node on build hosts. Separate npm packages per platform
would reduce download size but require coordinated publication and installation.

## Decision

Build one Go command with the standard library. Cross-compile without cgo for
Windows, Linux and macOS on amd64 and arm64. Offer the binaries directly and
bundle them in one scoped npm package with a Node launcher. Accept the larger
download to avoid install scripts and platform-specific registry requests.
Build once on GitLab. Test the same tarball on GitHub before npm publication.

## Consequences

Go is a build dependency. Node is needed only for the npm route. Keep the
PowerShell pilot for data access examples until a comparable resolver exists.
The CLI treats rules and cases as data. The [agent](0016-agent-test-extraction.md)
reads tests and drafts missing requirements. Consumers retain native code,
adapters and review authority. This decision does not approve a draft format.
