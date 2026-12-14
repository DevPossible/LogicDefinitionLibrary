# 0021 Share the local editor and isolate MCP sessions

**13 December 2026 · Draft implementation** · [LDL-7](https://devpossible.atlassian.net/browse/LDL-7) · [Plan](../workspace-plan.md)

## Context

A long design session can involve thousands of entities. The author needs
to see each proposed change before writing it and to recover from an
interrupted save. The same operation should work from a shell and an agent.

## Decision

Keep the CLI and MCP handler in one executable. Both use the workspace
index, typed change operations, strict TON validation and guarded writes.
Only the host chooses files. Each client has a private session. A new
connection starts from disk. Changes remain in memory until explicit save,
apart from guarded key reissue and cross-file rename.

Use MCP protocol `2025-06-18` with newline-delimited stdio and JSON responses
over loopback Streamable HTTP. Support initialization, notifications, ping
and tools. Keep protocol stdout separate from stderr. The standard library
provides transport, encoding, randomness and process management. The only
Go module dependency remains the existing TON reader with its
[license](../../src/cli/TON-LICENSE). No MCP SDK or runtime service is
required. The packaged launcher delegates to the same executable.

Serial execution preserves request order over stdio. Session cancellation
can stop queued work and suppress an edit before it enters the buffer.
Once replacement starts, finish or recover the group. Closing a client
discards its unsaved state. An incremental index keeps offsets in immutable
revisions. Each edit validates the complete candidate. Cache the validated
projection by digest and retain reversible byte changes for undo.

The TON serializer moves comments. Use localized source ranges over the
strictly parsed document, checking the resulting data independently against
the intended projection. Reject changes that would discard comments.
[Editing and recovery](../editing.md) describes scope, locks, recovery
records and the visibility of intermediate file replacements.

## Evidence

- [CLI and MCP parity](../../src/cli/mcp_parity_test.go), [session isolation](../../src/cli/mcp_edit_test.go),
  [process recovery](../../src/cli/save_test.go) and [installed npm tests](../../scripts/test-npm.mjs).
- GitLab pipeline 10313 checked the Linux package and six cross-builds for
  Windows, Linux and macOS on amd64 and arm64. Cross-builds establish
  packaging compatibility. Native execution requires separate checks.
- A Windows amd64 build with `-trimpath -buildvcs=false -ldflags="-s -w"`
  measured 7,496,704 bytes at planning baseline `b9a4018` and 8,773,120
  bytes with workspace editing and cancellation. This includes all CLI
  changes since that baseline.
