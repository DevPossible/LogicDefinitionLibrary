# Draft and review a feature

**CLI 0.10.0** · [Implementation checklist](requirements-plan.md) ·
[Example with three statuses](examples/bootstrap.requirements.ldl)

Use `ldl-requirements-draft/1` for a feature, a human activity, a process
or agent behavior. Keep one feature per `.ldl` file in TON under version control.
The CLI and MCP editor share the same checks. Generate Gherkin from the
saved file. No operation signature, validation block, prior evidence or
test case is required.

## Try an approved export

Run this in PowerShell 7 from the checkout. The demo references are fictional.

```powershell
$dir = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([guid]::NewGuid()))
$file = Join-Path $dir.FullName 'bootstrap.requirements.ldl'
Copy-Item docs/examples/bootstrap.requirements.ldl $file
go run . gherkin $file --strict --scenario F-006-01
go run . gherkin $file --strict --out (Join-Path $dir.FullName 'init.feature') --executor-tag '@cli' --executor-tag '@agent' --executor-tag '@health'
```

The first command prints the feature and one scenario. The second creates
a fresh file and prints a JSON report. It includes the feature ID, relative
path, SHA-256 of the input bytes, all source scenario IDs, generated IDs
and omissions with reasons. Here `F-006-02` is Draft and `F-006-03` is
Retired. An approved scenario outside an explicit selection is marked
`not selected`. The optional executor list requires exactly one matching
feature tag. Supply the values appropriate to the consumer.

Repeat `--scenario ID` for each public ID on a ticket. Omitting this option
selects every approved scenario in source order. The CLI validates the whole
document before selection. Missing, repeated or unapproved requests, empty
exports and invalid records fail before file creation. The relative `path`
controls [workspace output](#generate-and-check-a-workspace). For one file
use `--out`. The [simple rule exporter](cli.md#export-requirement-scenarios)
still accepts prose and the existing translator still uses concrete cases.

## Start small

Run `go run . create bootstrap.requirements.ldl --id F-006 --title 'Bootstrap a project' --dry-run`.
Review the preview, then omit `--dry-run` to create a keyed file. See
[first-file creation](traceability.md#create-the-first-file) for workspace
filters, preview hashes and MCP. An unkeyed file can start this small.

```ton
{
  specVersion = "1.0",
  format = "ldl-requirements-draft/1",
  feature = { id = "F-006", title = "Bootstrap a project" }
}
```

- `feature` carries a stable public `id` and human `title`. Optional fields
  are `path`, `description`, ordered `tags` and shared `background` steps.
- `rules` maps names to requirements. Prefer [basic Gherkin](ton.md#requirement-wording)
  when it fits. Prose is valid. Strict export reads the explicit scenarios.
- `scenarios` holds ordered records with `id`, `title` and `status`. Use
  `description` for prose and `steps` for ordered lines. Each step starts
  with Given, When, Then, And or But followed by a space and its text.
  The exporter preserves repeated steps, When/Then without Given and
  Given/Then without When. No steps are inferred. Drafts can omit steps.
- `cases` holds optional concrete examples. Use a `source` key such as
  `#RQ1` or `#SC1`, optional `args` and exactly one `result` or `error`.
  Another case cannot serve as the source.
- `evidence` and `relationships` are optional arrays. See the [typed link
  examples](traceability.md#record-and-check-relationships) for checking
  cross-file references and tracing impact.

IDs start with an ASCII letter or underscore and continue with letters,
digits, underscores or hyphens. Public feature and scenario IDs are unique
in the document. Supply ordered tags with the leading `@`. An explicit
`@F-006` keeps its position. If absent, the exporter appends the identity
tag. Tags cannot claim another record's identity. Titles and steps use one
line each. Descriptions may contain multiple lines of plain text. Avoid
Gherkin headings in descriptions and step keywords in scenario descriptions.

## Scenario outlines

Give a scenario an `examples` array to export it as a Scenario Outline.
It retains one public ID across all expanded rows. Each table contains
ordered `columns` and `rows`, with an optional `title`. For example, the
following property supplies two inputs for the step `When I open <item>`.

```ton
examples = [
  { title = "Saved items", columns = ["item", "result"],
    rows = [["a|b", "found"], ["missing", "try again"]] }
]
```

The CLI accepts individual columns and cells. This example uses the scratch
copy above. Use a separate copy for the next walkthrough.

```powershell
go run . add $file scenario F-006-05 --title 'Read <item>' --steps 'When I open <item>' --steps 'Then I see <result>' --examples 'Saved items' --example-column item --example-column result --example-row --example-cell 'a|b' --example-cell found --example-row --example-cell missing --example-cell 'try again'
```

Start with `--example-column` for an untitled table. Repeat `--examples TITLE`
to start another table. Each `--example-row` needs exactly one string per
column in order. The exporter escapes pipes, backslashes and LF line breaks.
It rejects duplicate or empty headers, missing rows, uneven widths and
outer padding that the Gherkin reader would strip. Empty cells are valid.
MCP takes the same ordered tables in `properties.examples`. Updates replace
the list. Use `--clear-examples` or MCP `null` to remove it on a Draft.

## Edit and review separately

Continue in the scratch copy above. Each repeated flag supplies one list
element, and an update replaces only the named properties.

```powershell
go run . add $file requirement R2 --text 'Let the user choose a folder.'
go run . add $file scenario F-006-04 --title 'Select a folder' --tags '@local' --steps 'When I choose a folder' --steps 'Then that folder is used'
go run . add $file case folder --source-key SC4 --arg-string 'docs' --result-string 'docs'
go run . get $file scenario SC4
```

On first key allocation the header becomes `1.1`. Local keys use FE for
the feature, RQ for requirements, SC for scenarios, TC for cases, ED for
evidence and RL for relationships.
[Key reissue](editing.md#keys) rewrites local references and retains public
IDs. Scenario and feature IDs cannot be renamed or removed by the editor.

After reviewing the actual bytes, bind a separate approval update to that
revision. Use real review and ticket references in a real project.

```powershell
$reviewed = (Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash.ToLowerInvariant()
go run . update $file scenario SC4 --status Approved --ticket DEMO-2 --approval demo-review-2 --if-sha256 $reviewed
go run . gherkin $file --strict --scenario F-006-04
go run . update $file scenario SC4 --status Draft
go run . update $file scenario SC4 --title 'Choose an existing folder'
```

- Adds start as Draft. Approval needs steps, a ticket, an approval reference
  and the expected digest. A batch cannot approve its own edits.
- Reopen an approved scenario with `--status Draft` alone. This clears the
  approval. Reopen all approved scenarios before editing shared feature fields.
- Use `--status Retired --reason '…'` and optionally `--replacement F-006-01`
  to name an existing active scenario. Retired records retain their public
  IDs. The editor freezes them. Git records prior wording and approvals.
- For archival records, cite a revision and record with `--source`. Leave
  unverified approvals in Draft. If the historical retirement reason is
  missing, use `--reason 'Not recorded'` with the required source citation.
  Supply `--retired-on YYYY-MM-DD` only when the date is known.
- These are editor checks. Direct file edits can bypass transition checks.
  A reference alone does not authenticate a reviewer. An external review
  or trusted revision comparison belongs in the consumer workflow.

For [MCP](editing.md), use `ldl_add` with `kind` set to `scenario`, the
public `id` and properties such as `title`, `tags` and `steps`. Lists are
arrays of strings. Inspect `ldl_get` and `ldl_diff`. Use `ldl_update` with
the current buffer's `ifSha256` argument and separate `status`, `ticket`
and `approval` properties for an approved revision. Run `ldl_validate` and
`ldl_save` before exporting. Unsaved changes stay private to that session.

Step tables, doc strings
and historical approval verification remain outside this profile. Unsupported
fields fail validation. See the [profile tests](../src/cli/requirements_test.go)
for selection, failure and reproducibility checks.

## Generate and check a workspace

Use a [workspace manifest](editing.md#workspace-queries) to scope the
requirements sources. For example, save the following beside your requirements
files as `project.workspace.ldl`. Use a dedicated output folder.

```ton
{
  specVersion = "1.0", format = "ldl-workspace-draft/1",
  folder = ".", recursive = true, include = ["*.requirements.ldl"]
}
```

```sh
ldl gherkin --strict --workspace project.workspace.ldl --out generated
ldl gherkin --strict --workspace project.workspace.ldl --out generated --check
```

All documents must be requirements profiles. Their public IDs must be unique
across the workspace. Each `feature.path` is relative to the output directory.
Without it the input path relative to the manifest changes its final `.ldl`
to `.feature`. Source order is preserved within each file. Repeat `--scenario`
to select IDs across files. Documents without selected approved scenarios
produce no feature. An empty overall selection fails. Use the same selection,
executor tags and optional `--revision` label for generation and checks.

`ldl-gherkin.json` records source digests, selection, omissions, revision
and generated paths and hashes. The offline `--check` is read-only and
rejects missing, stale, changed, obsolete or unexpected feature files.
Other regular files are left alone. A generation refuses local edits and
unknown features. Review obsolete outputs before repeating with `--prune`,
which removes only previously managed features whose bytes still match.
Back up local work before resolving conflicts. A pending manifest marks an
interrupted write. Restore the original inputs and rerun the same command
to finish it. File replacements are individually visible until completion.
