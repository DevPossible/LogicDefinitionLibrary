# 0022 Distribute releases as folders and pin project references

**14 December 2026 · Draft implementation** · LDL-1 · [Distribution](../distribution.md)

## Context

A consumer could select, resolve and translate pinned documents, and
LibraryImport copied them from a folder. Nothing named where a document
came from, checked a release on first fetch or reported a newer version.
[Decision 0002](0002-contract.md) prefers existing repositories to a registry.

## Options

- **A. A central registry.** It adds a service, accounts and namespace ownership before the format is stable.
- **B. An existing package ecosystem such as npm or NuGet.** It favors one runtime in a runtime-neutral format.
- **C. Archives on any host.** Every consumer must extract them before taking only some files.
- **D. Plain release folders on named feeds.** Paths, UNC shares and Git already provide hosting, access and history.

## Decision

Choose D. A release is a folder with an optional `release.ldl` index of
member digests and dependencies. A feed is a named path, UNC path or Git
repository, pointing at a folder or a file. The project manifest names
feeds and pins references, recording the source, commit and release index
digest. User and CI overrides can redirect a feed name. Copy files from
outside the project and pin files inside it where they are. Manage them with
`ldl project feed` and `ldl project reference`. Prepare releases with
`ldl release`, which rejects a version bump smaller than the change in cases.

## Consequences

A consumer can take a whole release or single files and verify either.
Builds stay offline because only `add`, `outdated`, `update` and `verify`
read feeds. Manifests move to `ldl-consumer-draft/2` and `/1` still reads.
First-fetch trust rests on a published index digest until signature checks
exist. Exact pins still conflict across versions until version selection
gets its own decision.
