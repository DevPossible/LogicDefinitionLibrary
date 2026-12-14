# Edit an LDL draft

**Development build · [LDL-7](workspace-plan.md)**

Try this in PowerShell 7 from the repository root. Use a scratch copy so
the [pinned example](examples/round.ldl.ton) remains unchanged.

```powershell
$dir = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid()))
$file = Join-Path $dir.FullName 'round.ldl.ton'
Copy-Item docs/examples/round.ldl.ton $file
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

Use `ldl add|update|remove FILE KIND ID` followed by individual flags. For
help, include an ID after the kind, for example
`ldl add draft.ton case probe --help`. Repeat a flag for list entries.
An update replaces supplied lists and retains omitted properties.

| Kind | Property flags |
| --- | --- |
| requirement, tenet, doctrine | `--text` |
| case | `--source-key`, repeated `--arg-number`, `--arg-string`, `--arg-bool` or `--arg-null` in argument order, and one corresponding `--result-*` or `--error` |
| policy | `--requirement`, `--applies-to`, `--requires`, `--forbids`, `--decisions` or `--decision-key` |
| guidance | `--recommendation`, `--applies-to` |
| decision | `--title`, `--status`, `--context`, `--decision`, `--consequences`, `--alternative`, `--supersedes` |
| set | `--member` or `--member-key` |

Null flags take no value. Use `--clear-requires`, `--clear-forbids` or
`--clear-decisions` to remove optional policy lists. Supersede accepted
decisions. For example, preview a policy against the draft governance library.

```powershell
go run . add docs/examples/governance.ldl.ton policy P004 --requirement 'Audit every edit.' --applies-to userEdits --applies-to imports --requires auditSystem --decision-key DC1 --dry-run
```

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
| Function | OP operation, DP dependency, RQ requirement, TC case | Issue keys for all. Edit requirements and cases. |
| Draft governance | TN tenet, DO doctrine, PL policy, GD guidance, DC decision, GS set | Issue keys and edit existing collections. |
| Domain and acceptance | DM domain, MD module, FN function, PR process, WF workflow, ST step, RS resource, TY type, EV event, CN constraint, VL validation, ED evidence, OP, DP, RQ, TC | Issue keys and check test links. |
| Application | SF surface, JR journey, AC action, TG target, IF interface, LB library | Issue keys. |
| Bindings, consumer manifests and exception reviews | No registry | Read only. |

Reserve standalone tokens such as `#RQ1` and `#TC2` for local references.
Plain `RQ1` in a sentence stays literal. Named entries in different owners
can have the same local ID. The registry qualifies their addresses.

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

## MCP

Run `ldl mcp --file FILE` to serve the draft in the foreground until
Ctrl+C or an authenticated stop request. Add `--background` to start a
separate process and return once the listener is ready. Both print one
JSON record with the server PID, absolute file, transport, protocol version,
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
uses stateless JSON responses. For an agent host that owns the process,
use `ldl mcp --file FILE --stdio`. It prints startup details on stderr,
reserves stdout for the protocol and exits on EOF.

Follow the [MCP lifecycle](https://modelcontextprotocol.io/specification/2025-06-18/basic/lifecycle)
and call the [tool](https://modelcontextprotocol.io/specification/2025-06-18/server/tools)
`ldl_reissue_keys` with no arguments for the same JSON preview. Pass
`apply` as true and `ifSha256` as the reviewed source digest to save
immediately. The tool cannot select another file. Multi-file sessions,
undo and other edit tools remain on the [checklist](workspace-plan.md).
