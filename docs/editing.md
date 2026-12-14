# Edit an LDL draft

**CLI 0.10.0 · [LDL-7](workspace-plan.md)**

Try this in PowerShell 7 from the repository root. Use a scratch copy so
the [pinned example](examples/round.ldl) remains unchanged.

```powershell
$dir = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid()))
$file = Join-Path $dir.FullName 'round.ldl'
Copy-Item docs/examples/round.ldl $file
$edit = @('add', $file, 'requirement', 'R3', '--before', 'RQ1',
          '--text', 'Zero stays zero. See #RQ1.', '--case-id', 'zero',
          '--arg-number', '0', '--arg-number', '1', '--result-number', '0')
$change = go run . @edit --dry-run | ConvertFrom-Json
$change
go run . @edit --if-sha256 $change.sha256
go run . add $file case probe --source-key OP1 --arg-number 2 --arg-number 2 --result-number 1
go run . update $file case probe --source-key RQ1
go run . remove $file case probe
```

The new requirement gets `RQ3` even though it appears first. Its first
case links to `#RQ3` in the same edit. Use either `--before` or `--after`
on add. Omit both to append. Select an existing entry by key or ID. If
the two collide, use `id:R3` for an ID or quote `'#RQ1'` for a key.
A failed validation, stale hash or conflicting lock leaves the file alone.

## Test sources

Each test must link to an existing source entry. For a function, choose
one requirement, the operation itself or a declared dependency. Pass
`--source-key OP1` to store `source = "#OP1"`. Only cases linked to a
requirement count toward that requirement's coverage. Another test cannot
serve as the source. Adding a requirement also needs `--case-id`, arguments
and the expected outcome.

For older functions, a valid `rule = "R1"` already supplies a source.
Issuing keys converts that link to `rule = "#RQ1"` if R1 is first. Changing
the source replaces the old link. Domain and acceptance cases can also use
a named workflow step, a checked rule, constraint or validation, or an
explicit source such as `#sales.reviews.label`.

## Properties

For a policy, decision or guidance entry, use `--source`, `--rationale`
and repeat `--links` to record documentary evidence. Use
`--applies-to always` for an unconditional policy or recommendation.

Use `ldl add|update|remove FILE KIND ID` followed by individual flags. For
help, include an ID after the kind, for example
`ldl add draft.ldl case probe --help`. Repeat a flag for list entries.
An update replaces supplied lists and retains omitted properties.

| Kind | Property flags |
| --- | --- |
| requirement | `--text` or `--given`, `--when` and `--then` |
| tenet, doctrine | `--text` or `--statement`, `--rationale`, `--status`, `--evidence`, `--decisions`, `--retired-on`, `--reason`, `--replacement` |
| scenario | `--title`, `--description`, `--tags`, `--steps`, [examples](requirements.md#scenario-outlines), `--status`, `--ticket`, `--approval`, `--source`, `--reason`, `--retired-on`, `--replacement` |
| relationship | `--from`, `--relation`, `--to` |
| requirements evidence | `--source`, `--assertion` |
| case | `--source-key`, repeated `--arg-number`, `--arg-string`, `--arg-bool` or `--arg-null` in argument order, and one corresponding `--result-*` or `--error` |
| policy | `--requirement`, `--applies-to`, `--requires`, `--forbids`, `--decisions` or `--decision-key` |
| guidance | `--recommendation`, `--applies-to` |
| decision | `--title`, `--status`, `--context`, `--decision`, `--consequences`, `--alternative`, `--number`, `--date`, `--ticket`, `--supersedes`, `--amends`, `--clarifies`, `--scope`, `--depends-on` |
| set | `--member` or `--member-key` |

Null flags take no value. Use `--clear-requires`, `--clear-forbids` or
`--clear-decisions` to remove optional policy lists. Preserve accepted
decisions with a [new history entry](traceability.md#amend-a-decision-and-render-the-history).
Preview a policy against the draft governance library.

```powershell
go run . add docs/examples/governance.ldl policy P004 --requirement 'Audit every edit.' --applies-to userEdits --applies-to imports --requires auditSystem --decision-key DC1 --dry-run
```

## Write requirement steps

Prefer [Gherkin wording](ton.md#requirement-wording) for a requirement with
clear context, action and outcome. On a disposable copy of the discount
example, update D1 and preview the result.

```powershell
ldl update discount.ldl requirement D1 --given "an integer price from 0 to 1000000 cents" --given "an integer percent from 0 to 100" --when "the discount is calculated" --then "return round.nearest(price times percent, 100) cents" --dry-run
```

A step edit replaces the full wording. Supply all three flags for an
exportable scenario. Repeat `--given` or `--then` to append `And` steps to
that group. Use `--text` for prose or to write steps with explicit `And`
or `But` keywords. The same rule ID keeps its case links. A new
requirement still needs a linked case.

For MCP and batch edits, put `given`, `when` and `then` in `properties`.
Use strings for single steps and arrays of strings for repeated `given`
or `then` steps. Supply `text` on its own when using free-form wording.

## Keys

The first key allocation changes the [specification header](ton.md#specification-versions)
from `specVersion = "1.0"` to `specVersion = "1.1"` in the same write.
Previews show `originalSpecVersion` and the proposed `specVersion`.
The publisher's `version` and the profile's `format` stay the same.

Each keyed document has its own `entityKeys` registry. A binding such as
`RQ3 = "requirement/R3"` keeps the existing ID. Deleting a record retires
its number. Ordinary edits preserve existing assignments. In an unkeyed
file the first allocation uses source order. Governance updates by ID can
leave an unkeyed file unchanged outside the edited property.

| Profile | Named entries | Support |
| --- | --- | --- |
| Function | OP operation, DP dependency, RQ requirement, TC case | Update or rename the operation. Edit dependencies, requirements and cases. |
| [Feature requirements](requirements.md) | FE feature, SC scenario, RQ requirement, TC case, ED evidence, RL relationship | Edit the feature and scenarios. Review each scenario separately. Requirements can start without a test. |
| Draft governance | TN tenet, DO doctrine, PL policy, GD guidance, DC decision, GS set | Issue keys and edit existing collections. |
| Domain | DM domain, MD module, FN function, PR process, WF workflow, ST step, RS resource, TY type, EV event, DP, AX access, RQ, TC | Rename or update the single domain. Edit named definitions and their children. |
| Acceptance | CN constraint, VL validation, ED evidence, ST, OP, RQ, TC | Edit constraints, validations, evidence, requirements, cases and named steps. The operation identifies the subject. |
| Application | SF surface, JR journey, AC action, TG target, IF interface, LB library | Edit named records, including the purpose and actors of a surface. |
| Bindings and consumer manifests | BI binding, AX access, SO source | Edit grants and exact source pins. Resolve again to verify the new pins. |
| Governance consumer and exception review | No registry | Review separately. A cross-file rename can update declared references in a draft consumer. |
| [Adoption manifest](adoption.md) | No registry | Inspect the read-only target and trace it to its pinned library operation. |

Reserve standalone tokens such as `#RQ1` and `#TC2` for local references.
Plain `RQ1` in a sentence stays literal. Named entries in different owners
can have the same local ID. The registry qualifies their addresses.

## Edit a nested entry

Use a qualified ID, an entry key, or a short ID with `--owner`. An owner
can be a qualified name or a key. Scope insertion anchors to the same
collection. The `owner` property works in batches and MCP calls too.
These commands use a disposable copy of the
[reviews library](examples/reviews.ldl).

```powershell
Copy-Item docs/examples/reviews.ldl review-copy.ldl
ldl add review-copy.ldl function greeting --owner sales.reviews --operation "greeting(id) -> string" --before FN1
ldl add review-copy.ldl requirement G1 --owner sales.reviews.greeting --text "Greet this ID." --case-id greet --arg-string A --result-string "Hello A"
ldl update review-copy.ldl case greet --owner sales.reviews.greeting --scenario "Use the supplied ID."
ldl rename review-copy.ldl function sales.reviews.greeting welcome
ldl get review-copy.ldl function sales.reviews.welcome
```

| Entry | Example properties |
| --- | --- |
| Function or process | `--operation`, repeat `--calls`, `--requires`, `--consumes`, `--emits` |
| Workflow and step | `--initial`, `--terminal`, `--snapshot` on workflows. Use `--from`, `--to` and `--calls` on a step. |
| Module, type, event or resource | `--description`, `--base`, `--unit`, `--payload`, `--delivery`, `--type`, `--phase`, `--revision` where applicable |
| Dependency or source | Use the alias with `--library-id` and `--version` on a dependency. Use the library ID with `--path`, `--version`, `--sha256` on a source. |
| Binding and access | `--revision`, `--deny-effects` on bindings. Grant rows accept `--resource`, `--operation`, `--schema`, `--table`, `--columns`, `--scope`. |
| Target and interface | `--roots`, `--requires` on targets. Interfaces accept `--from`, `--to`, `--request`, `--operation`, `--authorization`. |
| Surface, journey and action | `--target`, `--states`, `--purpose`, `--actors` on surfaces. Set `--surface`, `--given`, `--expect` on journeys. Set `--journey`, `--intent`, `--state` on actions. |
| Constraint, validation and evidence | `--kind`, `--subject`, `--condition` on constraints. Use `--constraint`, `--when`, `--failure-stop true` on validations and `--source`, `--assertion`, `--checks` on evidence. |

Calls are references on their owner. Use `--clear-calls` for an empty call
list. Existing anonymous access rows use their resource and operation or
database object and action as a local name. If these collide, give the grants
distinct IDs first. Selecting a test source uses `--source-key`. A workflow
step invocation refers to its definition. Add or update that definition
under the owning workflow.

Edits check the profile, author schema, local links and key registry.
Pure operations also check arity, result shape and rule coverage.
Only resolution checks external dependencies and consumer pins. Executing
cases and reviewing evidence are separate checks.

## Reissue keys

```powershell
$preview = go run . reissue-keys $file | ConvertFrom-Json
$preview.mapping
$preview.entityKeys
go run . reissue-keys $file --apply --if-sha256 $preview.sha256
```

Review the mapping before applying. Each kind restarts at 1 in file order.
In the example, R3 becomes `RQ1`, the text now says `See #RQ2.` and the
zero case still points to R3. Reissue rewrites local tokens including
those in comments inside the data section. It leaves appended schemas,
other files and consumer pins alone. Refresh pins after reviewing the diff.
Use version control to recover an earlier revision.

## Rename and batch edits

Run `ldl rename FILE requirement RQ1 WholeNumber --dry-run` to inspect
an ID change. The entry keeps its key. The editor rewrites local typed
links and reports remaining lines containing the old ID for review.
Review references in other files separately.

For an ordered transaction, save the following as `changes.ldl`. Use
a fresh copy of the [discount example](examples/discount.ldl).

```ton
{
  specVersion = "1.0",
  format = "ldl-changes-draft/1",
  operations = [
    { action = "add", kind = "requirement", id = "D3", before = "RQ1",
      properties = { text = "Zero stays zero. See #RQ1." } },
    { action = "add", kind = "case", id = "zero",
      properties = { sourceKey = "RQ3", args = [0, 50], result = 0 } },
    { action = "rename", kind = "case", id = "zero", newId = "zeroCents" }
  ]
}
```

```powershell
$preview = ldl apply discount.ldl --from changes.ldl --dry-run | ConvertFrom-Json
$preview.diff
ldl apply discount.ldl --from changes.ldl --if-sha256 $preview.sha256
```

Pass `--from -` to read the changes from stdin. The file can also include
`ifSha256`. The final candidate must validate before any write. A failed
operation rejects the entire batch. The diff shows byte offsets and up to
4096 bytes on each side of the change. Inspect `operations` for individual
edits when excerpts are truncated. Add `--json` for structured failure
details on stdout and a nonzero exit code on failure. The diagnostic
includes `code`, `path` and `message`. An identified operation adds its
one-based position and, when available, `action`, `kind` and `id`. Use
`--human` for a short summary of the count, path and hashes.

Properties use `text`, `given`, `when`, `then`, `members`, `memberKeys`, `sourceKey`, `args`,
`result`, `error`, `appliesTo`, `decisionKeys`, `alternatives` or the
corresponding property name in the TON draft. An omitted field retains its
value. A null result is a literal null. A null optional policy list clears it.

## Workspace queries

Query the original documents directly. No key assignment is needed to
search an older draft. Run these examples from the checkout.

```powershell
go run . list --folder docs/examples --kind function --limit 5
go run . get docs/examples/reviews.ldl function sales.reviews.label
go run . search --file docs/examples/round.ldl --file docs/examples/discount.ldl RANGE --kind case
go run . references docs/examples/discount.ldl requirement D1
go run . impact --folder docs/examples --document round.ldl operation root
```

Use a qualified ID when owners reuse a name. Select a file with
`--document` and its absolute path or a unique basename. Keys are local.
Use `--offset` with the returned `nextOffset` and a `--limit` of 1 to 100
(default 25). Results include the file revision, one-based line, and
zero-based byte offsets with an exclusive end. `get` includes up to 8192
bytes of source. Search and reference excerpts are limited to 256 bytes.

`references` follows incoming links one hop. `impact` walks dependents and
follows [typed relationships](traceability.md#record-and-check-relationships)
forward. Use `--incoming` to reverse typed links. Read `via` for the path.
The scanned scope decides what can be found.
The index tracks local keys, function calls, test sources, governance members
and selected application links. Up to 25 unresolved names are shown.
Use the resolver separately to verify pins and validate adoption.

To reuse a scope, save the following as `pricing.workspace.ldl` beside
the example files. Run `ldl list --workspace pricing.workspace.ldl`.

```ton
{
  specVersion = "1.0",
  format = "ldl-workspace-draft/1",
  folder = ".",
  recursive = true,
  include = ["*.ldl"],
  exclude = ["scratch/*"],
  readOnly = ["round.ldl"]
}
```

Choose `folder` or an explicit `files` array. Paths are relative to the
manifest. Use forward slashes. Patterns match a basename or, when they
contain a slash, a relative path. Folder scans include `.ldl` and legacy
`.ton` files. Use `include = ["*.ldl"]` to restrict discovery and
creation to the new convention. Folder scans skip hidden names, generated
directories, node_modules, workspace manifests and bundles. Linked paths
are skipped or rejected. An explicit file list cannot contain duplicates.

## MCP

Run `ldl mcp --file FILE` to serve the draft in the foreground until
Ctrl+C or an authenticated stop request. Add `--background` to start a
separate process and return once the listener is ready. Both print one
JSON record with the server PID, scoped files, transport, protocol version,
loopback URL, token file and stop URL. Use the printed server PID, which
differs from the launcher PID in background mode.

```powershell
$server = ldl mcp --file $file --background | ConvertFrom-Json
$server
$headers = @{ Authorization = 'Bearer ' + [IO.File]::ReadAllText($server.tokenFile) }
# Configure the client's Streamable HTTP transport with $server.url and $headers.
# When the session ends, stop this server.
Invoke-RestMethod -Method Post -Uri $server.stopUrl -Headers $headers
```

The server accepts authenticated requests on a random IPv4 loopback port.
Keep the token private. Normal shutdown removes it from the user cache.
The [HTTP transport](https://modelcontextprotocol.io/specification/2025-06-18/basic/transports)
returns a private `Mcp-Session-Id` on initialization. Send it on subsequent
requests. Send HTTP DELETE to the MCP URL with that header and the bearer
token to close one session and discard its unsaved changes. For an agent host that owns the process,
use `ldl mcp --file FILE --stdio`. It prints startup details on stderr,
reserves stdout for the protocol and exits on EOF.

In a stdio client, set the command to the installed `ldl` executable and
the arguments to `mcp`, `--file`, an absolute path to the draft, and
`--stdio`. Configure multiple files by repeating `--file`. An HTTP client
uses the printed URL and bearer token. Use the client's support for
Streamable HTTP and protocol initialization.

Follow the [MCP lifecycle](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)
and call the [tool](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)
`ldl_reissue_keys` with no arguments for the same JSON preview. Pass
`apply` as true and `ifSha256` as the reviewed source digest to save
immediately. To serve multiple files, choose the scope at launch.

```powershell
ldl mcp --file discount.ldl --file round.ldl --stdio
ldl mcp --folder . --read-only
ldl mcp --folder . --recursive --background
ldl mcp --workspace pricing.workspace.ldl --stdio
```

Use `ldl_files` to list allowed paths. The host takes a snapshot at startup
and registers new files created through `ldl_create` in that session.
Pass a listed path or unique basename as `file` for a multi-file
edit. `ldl_list`, `ldl_get`, `ldl_search`, `ldl_references` and `ldl_impact`
accept the corresponding query fields. Supply `id` for lookups or `text`
for searches. Optional fields are `kind`, `file`, `offset` and `limit`.
Changed files are reindexed on the next query. Read-only files support
queries, validation, diffs and key reissue previews. Launching with
`--read-only` applies that restriction to all files.

### Tool reference

Use `tools/list` to inspect the server's current input schemas. Send
`tools/call` with the tool name and an `arguments` object. The tool result
contains text with the report or an error. A tool failure sets `isError`.

| Tool | Arguments and result |
| --- | --- |
| `ldl_files` | Pass `{}` for the current paths and permissions. |
| `ldl_create` | [Preview a file](traceability.md#create-the-first-file) with `file`, `id` and `title` in a writable folder. Repeat with `apply` and the reviewed `ifSha256` to create immediately. |
| `ldl_links` | Check qualified relationships in the active scope. |
| `ldl_list` | Optionally filter by `file` and `kind`. |
| `ldl_get` | Use `id` and optionally `kind` and `file` for a single entry. |
| `ldl_search` | Supply `text` and optionally `kind` and `file`. |
| `ldl_references`, `ldl_impact` | Supply `id` and optionally `kind` and `file` for direct references or transitive impact. Use `incoming: true` to reverse typed relationships in impact. |
| `ldl_add`, `ldl_update` | Supply `kind`, `id` and `properties`. Add accepts `before` or `after`. |
| `ldl_remove`, `ldl_rename` | Supply `kind` and `id`. Rename also requires `newId`. |
| `ldl_apply` | Supply an ordered `operations` array for one staged transaction. |
| `ldl_validate`, `ldl_diff` | Validate the buffer or compare it with its last save point. |
| `ldl_undo`, `ldl_redo` | Move one transaction backward or forward in buffer history. |
| `ldl_save`, `ldl_discard` | Save one buffer or reload it from disk and clear its history. |
| `ldl_save_all` | Pass `{}` to save all dirty buffers in the session. |
| `ldl_reissue_keys` | Preview with optional `file`. To write immediately, pass `apply` and the reviewed `ifSha256`. |
| `ldl_rename_workspace` | Supply `file`, `kind`, `id` and `newId`. To write immediately, pass `apply`, the reviewed `ifSha256` and `repin` if needed. |

Queries accept paging fields `offset` and `limit`. For single-file buffer
tools, include `file` when the scope has multiple documents. Pass
`ifSha256` to guard the buffer revision. Use `owner` on nested entries when
needed to select the parent. Run the [Gherkin exporter](cli.md#export-requirement-scenarios)
from the CLI against the saved draft.

## Design sessions

Stage edits with `ldl_add`, `ldl_update`, `ldl_remove` and `ldl_rename`.
Supply the fields of a [batch operation](#rename-and-batch-edits) without
`action`. Use `ldl_apply` with an `operations` array to group edits into one
undo step. Queries see the staged changes. `ldl_validate` checks the current
document and `ldl_diff` compares it with the last save point.

Use `ldl_undo` or `ldl_redo` to navigate history in one file. A new edit
after undo clears its redo history. Pass the current buffer digest as
`ifSha256` to guard against stale requests. Use `ldl_save` to write the
selected file. An external change stops a conflicting save and leaves the
buffer available for review. `ldl_discard` reloads the file and clears history.
Close a stdio connection to abandon all unsaved changes. Key reissue with
`apply` writes immediately and requires a clean buffer.

## Review a cross-file rename

Start with a disposable folder containing `discount.ldl`,
`round.ldl` and `discount.consumer.ldl` from [the examples](examples/).
Run the commands from inside that folder.

```powershell
$argsForRename = @('rename-workspace', 'round.ldl', 'operation', 'nearest', 'rounded', '--folder', '.')
$preview = ldl @argsForRename | ConvertFrom-Json
$preview.files | Format-List file, references, diff
ldl @argsForRename --apply --if-sha256 $preview.sha256 --repin
ldl plan --manifest discount.consumer.ldl
```

The preview shows the operation signature, the dependent call
`round.rounded` and both new source digests. It includes all scanned
revisions in the review hash. Change the scope or any file and a new
preview is required. Only add `--repin` after reviewing the draft consumer
pins. Local `rename` never changes another file. Generated locks, receipts
and published snapshots remain separate.

The same command handles governance set assignments and declared policy
evidence. Review executed evidence and approved exceptions separately.
Read-only dependents and mismatched pins block the save. Include all relevant
drafts using repeated `--file`, `--folder` with optional `--recursive`, or
`--workspace`. The preview cannot identify references outside that scope.

In a clean MCP session call `ldl_rename_workspace` with `file`, `kind`, `id`
and `newId`. Repeat with `apply`, the reviewed `ifSha256` and, for changed
pins, `repin`. This commits the group immediately. Use `ldl_rename` for a
staged local change.

The [session design](decisions/0021-workspace.md) covers the protocol,
validation and recovery model. A client can send `notifications/cancelled`
with the pending request ID in `requestId`. Cancellation is best effort.
Inspect the current revision before retrying a save that may have started.

## Save and recover multiple files

Use `ldl_diff` on each changed file before calling `ldl_save_all` with
empty arguments. It validates every dirty buffer in the current session,
checks disk revisions and permissions, locks all affected drafts and stages
replacements beside the originals. Other readers may see a mixture of old
and new files until all replacements finish. Pause consumers during a save.
Single-file saves use the same checks and a single replacement.

LDL keeps a private recovery record with original bytes under
`ldl/recovery` in your user configuration directory. Treat it as sensitive.
Successful saves remove the record. After an interruption, stop editing
and run these commands from the same account.

```powershell
ldl recover
ldl recover ID
ldl recover ID --apply
```

Choose the ID from the first command. The preview identifies files still at
their original revision and replacements to restore. Apply rolls back the
group, including abandoned staging files and locks belonging to that save.
Recovery refuses a missing file or a later change to content or permissions.
Preserve any later edits separately and reconcile the reported paths before
retrying. Reopen affected sessions after recovery. Keep source control and
backups for disk failure. This procedure covers interrupted processes.
The recovery directory must support hard links.
