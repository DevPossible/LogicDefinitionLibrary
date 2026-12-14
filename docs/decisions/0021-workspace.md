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

At TON revision `3f636bc43cf0`, `Object` tracks property order and
`Document` stores ordered comments separately. Neither exposes byte offsets.
The [local reader](../../src/cli/ton_edit.go) locates object and array
members after strict parsing. The [range tests](../../src/cli/ranges_test.go)
compare exact bytes for a keyed rule and an array case with LF, CRLF,
Unicode, annotations, comments and a schema. They exercise all separator
positions including a single remaining entry. This proves the supported
edits without changing the upstream parser.

- [CLI and MCP parity](../../src/cli/mcp_parity_test.go), [session isolation](../../src/cli/mcp_edit_test.go),
  [process recovery](../../src/cli/save_test.go) and [installed npm tests](../../scripts/test-npm.mjs).
- GitLab pipeline 10313 checked the Linux package and six cross-builds for
  Windows, Linux and macOS on amd64 and arm64. Cross-builds establish
  packaging compatibility. Native execution requires separate checks.
- A Windows amd64 build with `-trimpath -buildvcs=false -ldflags="-s -w"`
  measured 7,496,704 bytes at planning baseline `b9a4018` and 8,773,120
  bytes with workspace editing and cancellation. This includes all CLI
  changes since that baseline.

## Design session measurements

On Windows amd64, [the replay script](../../scripts/measure-workspace.ps1)
used two 50,000-line drafts with 4,999 policies each. It edited 500 separate
policies, checked byte equality against 500 CLI invocations and verified an
unchanged sibling. These measurements cover the revision cache and undo
patches at the start of the cancellation work on top of `afe7f03`.

| Operation | Median | 95th percentile | Total |
| --- | ---: | ---: | ---: |
| 50 warm single-entity queries | 10.7 ms | 12.9 ms | 535 ms |
| 500 staged MCP edits | 291 ms | 334 ms | 146.4 s |
| 500 standalone CLI edits | 627 ms | 830 ms | 328.6 s |

The handshake took 141 ms, initial indexing and lookup 573 ms, and the
group save 261 ms. The largest response was 1,324 bytes. Peak server
working set was 77.1 MiB. From the exercised code paths, the CLI parses
the input and candidate on each run (1,000 document parses). The session
parses two files on initial indexing, one original on first edit, 500
candidates and one saved candidate (504). Warm queries reuse the index.
These counts exclude schema parsing.

Repeat with `./scripts/measure-workspace.ps1 -CLI PATH_TO_LDL -Verbose`.
GitLab runs `measure-workspace` on Linux after `cli` on main and tags.
On a feature branch, start it manually.
It replays both paths against the native release binary and saves the JSON
report as a job artifact. Compare runs on similar hardware and load.
The agreed limits are 25 ms for warm query p95, 500 ms for staged edit p95,
128 MiB peak working set and 4 KiB for the largest reply in this workload.
[The release check](../../scripts/Test-WorkspaceLimits.ps1) requires the
full 500 edits. Every measurement must be present and within its limit
before signing.

### Linux release runner

The manual job on `f782343` replayed 500 edits in a 50,000-line draft.
Warm lookup p95 was 2.7 ms and staged edit p95 was 95.2 ms. Peak server
working set was 70.1 MiB and the largest reply was 1,274 bytes. The
staged edits took 46.0 seconds and separate CLI edits took 88.9 seconds.
The job compared saved bytes and verified that the sibling was unchanged.
This run fell within all four limits. A single measurement
does not establish normal runner variance.
