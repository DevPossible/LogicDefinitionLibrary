---
name: ldl-publish
description: Author or revise a Logic Definition Library from policy or a reviewed extraction draft. Use for defining portable rules, tests, dependencies and a versioned LDL release candidate.
---

# Prepare a Logic Definition Library

Identify the intended consumers, owner, inputs and observable outcomes. Start
from the user's policy or reviewed extraction. Keep inferred constraints in a
decision list with their evidence until the owner resolves them. Record the
difference between draft cases and approved requirements.

## Write requirements as Gherkin where practical

Prefer one basic Gherkin scenario per requirement. Keep the stable rule
ID. Within its text, put each step on its own line. Start with `Given`
for context, `When` for one action and `Then` for an observable outcome.
Use `And` or `But` for related conditions or outcomes. For example,

```gherkin
Given a saved review at revision 3
When a reviewer submits an edit based on revision 2
Then the edit is rejected as stale
And the saved review stays at revision 3
```

This is a strong authoring preference. Accept prose, partial steps and
other wording. Never fail validation or block publication over style.
Keep the meaning, source links and concrete cases intact. Do not invent
missing behavior just to make a scenario. Generate feature files
mechanically from recognized steps and keep linked tests for every style.

## Draft a feature or human process

For a requirements file, use `ldl create FILE.ldl --id ID --title TITLE --dry-run`
or `ldl_create` in a writable MCP folder. Check the destination and document
before creation. For MCP, repeat with `apply` and the preview hash as
`ifSha256`. Keep feature and scenario IDs stable. Preserve Background, tags
and step order. Give each optional concrete case an explicit non-test source.

Keep scenarios in Draft until reviewed. Reopen approved wording before
editing it. Bind a separate approval to the reviewed digest, ticket and
approval reference. Retain retired IDs. Cite the historical source if the
retirement reason is `Not recorded`. Never invent review evidence.
Check typed links with `ldl_links` in the full scope. Save before using
`ldl gherkin FILE --strict` for approved scenarios or `ldl markdown FILE`
for review across all statuses.

## Define behavior

Give each operation, rule and case a stable ID. Specify units, precision,
rounding, ordering, nullability, validation precedence and the effect of a
failure. Declare each transitive call and resource permission. For stateful
flows capture the starting state, ordered observations, retry and recovery.
For a UI, describe user intent, information, available actions, transitions
and accessibility needs. Leave platform layout to the implementing agent.

Write a case for every rule. Cover boundaries, competing failures and
forbidden effects. Trace cases to evidence. If source tests exist, read
their assertions, fixtures and helpers directly. Explain mismatches and
missing coverage. Never silently promote observed behavior to policy.

## Check a local pure function

Start every LDL document with `specVersion = "1.0"` without entity keys
or `specVersion = "1.1"` with `entityKeys`. Keep this first property
separate from the publisher's release version.
For the CLI subset, write one UTF-8 `.ldl` object per function with `format`
`ldl-draft/1`, lowercase `owner/name` as `id`, exact `version`, `license`,
`operation` in the form `name(arg) -> type`, a `rules` map from IDs to
requirements and a `cases` array. Each case needs `id`, `args`, a link to an
existing source entry and exactly one of `result` or `error`. Use `rule` for
an existing rule ID in a draft without keys. In keyed drafts, use `source`
with a key such as `#RQ1`, `#OP1` or `#DP1`. Use only one link per function
case. Operation and dependency tests do not count toward rule coverage.
Use one CLI flag per property and preview edits with `--dry-run`. Preserve
assigned keys. Reissue only on explicit request after reviewing the mapping.
Declare `dependencies` with `id`,
`version` and `as` and reference each alias in `calls` as `alias.function`.
Use empty arrays for unused collections, including `requires` and `access`.
Keep stateful operations and UX descriptions in separate reviewed drafts.

Make a `project.ldl` review manifest with `format` `ldl-consumer-draft/1`,
`target`, qualified `roots` such as `owner/name@X.Y.Z#function` and
`sources`. Pin every source with `id`, `version`, relative `path` and the
lowercase `sha256` of its final bytes, including comments and schemas.
Use `//` to explain why a boundary matters. Put the actual requirement in
`rules` and cover it in `cases`. Append TON checks such as
`#! { /cases/*/args = array(count(1)) }` only when true for every case.
Run `ldl read FILE` to check each document before pinning it. Run `ldl validate` and `ldl plan`.
Run `ldl explain owner/name` for a shared dependency to identify every
affected root before revising a rule. Translate into a fresh directory and compare the generated cases with the
policy. Check native behavior separately. Try a deliberate rule violation
in an isolated test and confirm the corresponding assertion fails.

## Publish reusable guidance

Ask which rules apply unconditionally and which depend on an action,
resource or surface. Separate enduring tenets and product doctrines from
mandatory policies, advisory guidance and the decisions behind them.
Group referenced records in a named set in an `ldl-governance-draft/1`
library. Keep it Draft until reviewed. Preserve accepted decision text,
number, date and ticket. Record a targeted amendment or clarification with
its scope in a new decision. Reserve supersession for a full replacement.

Inspect the draft with `ldl get FILE policy ID`. Use `ldl add` or
`ldl update` with separate property flags and `--dry-run`. For a design
session, start `ldl mcp --file FILE --stdio`, use `ldl_get` and stage
`ldl_add` or `ldl_update`. Review `ldl_diff` and `ldl_validate` before
`ldl_save`. Recheck saved bytes with `ldl explain SET --governance FILE`.
Repeat with `--scope userEdits` for the audit example.

Pin the final ID, version, path and SHA-256 in the consumer's reviewed
governance request. Use `ldl plan --governance REQUEST` to inspect each
inherited policy and `ldl validate --governance REQUEST` to check declared
coverage. Identify the consumer responsible for grants, exceptions and
independent evidence. Never grant an exception on the consumer's behalf.

## Hand off the candidate

Report changed behavior, compatible targets, remaining decisions, coverage
and redistribution terms. Include the versioned documents, acceptance
cases, pins and upgrade or rollback instructions. Exclude private evidence
and secrets. Respect the project's release approvals and publish only when
authorized. Preserve published versions and record exactly what was tested.

Release a plain folder. Give every changed document a higher version and
keep unchanged documents at theirs. Run
`ldl release index FOLDER --id owner/name --version X.Y.Z` and review the
preview before adding `--apply`. Run `ldl release check FOLDER --previous LOCATION`
against the last published release and resolve every reported problem.
Changed or removed cases and signatures need a major bump. Added cases or
operations need a minor bump. Review reported wording changes yourself.
Never lower a version to pass the check.

Publish to a folder or UNC feed with `ldl release publish FOLDER --to FEED`
and `--apply` once authorized. For Git, commit the folder and tag `vX.Y.Z`.
Report the index SHA-256 so consumers can compare it on first fetch. Never
replace or retag a published version.
