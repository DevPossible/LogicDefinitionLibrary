# Trace a requirement to its evidence

**Checkout preview** · [Review a feature](requirements.md) · [Editor and MCP](editing.md)

Start with a feature and add governance when you need it. A typed link
identifies both ends by public ID. The file name and the local editing key
can change without changing what the link means.

## Create the first file

Run the following blocks in order in PowerShell 7 from the checkout.
The [checkpoint library](examples/checkpoints.governance.ton), review and
test results are fictional. The example works in a new scratch directory.

```powershell
$dir = (New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid()))).FullName
$doc = Join-Path $dir 'checks.requirements.ton'
$lib = Join-Path $dir 'checks.governance.ton'
Copy-Item docs/examples/checkpoints.governance.ton $lib
$createArgs = @('create', $doc, '--id', 'F-1', '--title', 'Check a release', '--tags', '@cli', '--background', 'Given a candidate build', '--path', 'cli/check.feature')
$preview = go run . @createArgs --dry-run | ConvertFrom-Json
$preview.document
```

Review the target and bytes. Omit the next step to abandon the preview.
The hash binds the document content. Creation requires an existing parent
directory and never replaces a file. To enforce a folder manifest, use a
slash-separated file name relative to that folder and supply `--workspace FILE`
on both calls. Repeat `--tags` and `--background` in order.

```powershell
go run . @createArgs --if-sha256 $preview.sha256
go run . add $doc requirement R1 --text 'When I release a build Then I can inspect its results'
go run . add $doc scenario F-1-01 --title 'Inspect the results' --steps 'When I open the release' --steps 'Then I see its results'
go run . add $doc case inspect --source-key SC1 --result-string visible
go run . add $doc evidence run1 --source 'demo/run/1' --assertion 'The result was visible.'
```

The new file uses specification `1.1` with `FE1` for the feature. Its first
scenario is `SC1`. A case always needs a non-test source. Evidence records
identify a source and an assertion. LDL does not run the case or verify the
assertion. Review the source and use the [approval workflow](requirements.md#edit-and-review-separately)
before exporting any approved behavior.

For MCP, start `ldl mcp --folder DIR --stdio`, even in an empty directory.
Call `ldl_create` with `file`, `id` and `title`. Optional fields are `description`,
`path`, `tags` and `background`. The last two take ordered arrays. Review
the preview, then repeat with `apply: true` and its `sha256` as `ifSha256`.
The new file is saved immediately and listed by `ldl_files` in this session.
Subsequent edits are staged as usual. Undo and discard do not delete a
created file. Folder filters, recursive access and read-only restrictions
apply. Explicit file lists cannot grow.

## Record and check relationships

Store links in a requirements file. Use `FEATURE#kind/id` for feature
documents and `owner/name@version#kind/id` for governance libraries.
Quote these arguments in PowerShell. The following examples cover all five
supported combinations, including two different paths from governance.

```powershell
$gov = 'example/checkpoints@1.0.0'
go run . add $doc relationship L1 --from "$gov#doctrine/D1" --relation constrains --to 'F-1#requirement/R1'
go run . add $doc relationship L2 --from "$gov#decision/ADR21" --relation establishes --to "$gov#policy/P1"
go run . add $doc relationship L3 --from "$gov#policy/P1" --relation governs --to 'F-1#scenario/F-1-01'
go run . add $doc relationship L4 --from 'F-1#scenario/F-1-01' --relation verifiedBy --to 'F-1#case/inspect'
go run . add $doc relationship L5 --from 'F-1#case/inspect' --relation hasEvidence --to 'F-1#evidence/run1'
go run . links --folder $dir
go run . references --folder $dir 'F-1#scenario/F-1-01'
go run . impact --folder $dir "$gov#policy/P1"
go run . impact --folder $dir --incoming 'F-1#evidence/run1'
```

A file edit checks endpoint syntax, allowed kinds and local targets. Run
`links` or `ldl_links` with all referenced documents in scope to detect
missing and ambiguous targets. Read-only targets can participate. Keep
this check separate from strict Gherkin generation, whose workspace
contains only requirements files.

`references` returns direct incoming links. `impact` follows typed links
forward by default. Use `--incoming` or `incoming: true` on `ldl_impact` to
trace them backward. Existing dependency impact still follows dependents.
Read `via` and `viaRelations` for the path. Use [workspace rename](editing.md)
for referenced names and recheck links afterward. Key reissue leaves
qualified public IDs alone.

## Amend a decision and render the history

```powershell
go run . explain review --governance $lib
go run . markdown $lib $doc --out (Join-Path $dir 'review.md')
```

In this library, decision 0022 changes when the full suite runs. Decision
0021 still supports policy P1 on keeping results. Use a new decision with
`--amends ADR21` or `--clarifies ADR21` and a specific `--scope`. Repeat
`--depends-on` for prerequisites. Accepted partial changes and dependencies
need `--number`, `--date` (YYYY-MM-DD) and `--ticket`. Reserve `--supersedes`
for full replacement. Preserve leading zeros in decision numbers.

String tenets and doctrines remain valid. To expand one, update it with
`--rationale` and `--status Draft`. Its existing text becomes the statement.
Use `--statement` for a new structured entry and repeat `--evidence` and
`--decisions` for references. Approved entries can be retired with
`--status Retired`, `--reason`, `--retired-on` and an optional `--replacement`.
Keep a binding rule in a policy and a recommendation in guidance. The
sample policy records a rationale, alternatives and a review question.

`markdown` accepts requirements and governance files in argument order or
`--workspace FILE`. It includes every review status, SHA-256 provenance,
public anchors and links to supplied records. References outside the input
remain text. Omit `--out` for stdout or choose a fresh output file.
Regenerate from saved TON after edits. Keep templates and publishing in the
consumer project.
