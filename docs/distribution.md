# Distribute and reference LDL releases

**Unreleased CLI · experimental** · LDL-1 · [Decision 0022](decisions/0022-distribution.md) · [CLI](cli.md)

Publish a release as a plain folder. Point a project at it through a named
feed. Pin the documents you need, then check for and review updates. No
registry service is involved and nothing is archived or extracted.

| Term | Meaning |
| --- | --- |
| Release folder | A folder of `.ldl` files and anything that travels with them, such as a library skill. |
| Release index | An optional `release.ldl` at the folder root listing every file and its SHA-256. |
| Feed | A named location: a local folder or file, a UNC folder or file, or a Git repository at a tag. |
| Reference | One document the project pins by SHA-256, with the feed, source path, Git commit and release it came from. |

## Publish a release

```sh
ldl release index pricing --id acme/pricing --version 2.1.0 --apply
ldl release check pricing --previous '\\files.example\ldl\acme\pricing\2.0.0'
ldl release publish pricing --to '\\files.example\ldl' --apply
```

`release index` lists every regular file in the folder except hidden
entries and `node_modules`. Each LDL document records its `id`, `version`
and pinned dependencies when it has them. The membership digest uses the
same ordered path and digest pairs as a [bundle](composition.md). Without
`--apply` the command prints the index it would write.

`release check` fails when `release.ldl` no longer matches the folder. With
`--previous` it compares each member with the earlier release, matched by
document identity or path, and fails when a version is too small.

| Change in a function document | Minimum bump |
| --- | --- |
| A case changes its arguments, result or error. A case, rule or member is removed. The signature, required resources or access change. | Major |
| A case, rule, member or dependency is added. | Minor |
| Only comments or metadata change. | Patch |

A changed dependency pin requires the bump of that dependency, and a
downgrade requires the bump the upgrade would have needed. Rule wording,
changed calls and other profiles are listed for review because no tool can
classify them.
Before 1.0.0 a minor increase satisfies a required major bump. Unchanged
bytes must keep their version, and changed bytes need a higher one. For a
Git release, pass `--previous git+URL --ref v2.0.0`, adding `--subpath` when
the release is a folder in the repository.

`release publish` checks the index again and copies the folder to
`FEED/owner/name/version` in one rename. It never replaces a published
version. To publish through Git, commit the folder and tag `vX.Y.Z`. A tag
prefix such as `pricing/v2.1.0` lets one repository hold several releases.

## Add feeds

```sh
ldl project feed add acme '\\files.example\ldl' --apply
ldl project feed add rules git+https://git.example/rules.git --subpath pricing --apply
ldl project feed add acme git+https://git.example/acme-ldl.git --user --apply
ldl project feed list
```

The first two commands change `project.ldl`. A relative path, including a
relative `git+` repository path, is resolved from the manifest directory.
`--user` stores a personal override instead,
which replaces a project feed of the same name on this machine. Overrides
live in `ldl/feeds.ldl` under the operating system's user configuration
folder. Set `LDL_FEEDS` to another file, for example in CI where the UNC
share is unreachable. The pins prove that both locations serve the same
bytes. Keep override files and credentials out of source control.

Git feeds need `git` on the path and use its existing credentials. The CLI
keeps a bare mirror per repository under the user cache folder, or under
`LDL_CACHE` when set. It refuses prompts and transports other than file,
git, HTTP(S) and SSH.

## Pin documents

```sh
ldl project reference add acme --select acme/pricing/2.1.0/pricing/discount.ldl
ldl project reference add acme --select acme/pricing/2.1.0/pricing/discount.ldl --apply
ldl project reference add ../shared/tax.ldl --feed tax --apply
ldl project reference add acme --browse
```

Choose documents with repeated `--select PATH` (a file, a folder prefix or
`owner/name@X.Y.Z`), with `--all`, or in the [library browser](cli.md#import-a-library)
with `--browse`. A feed that names one file needs no selection. Give a
location and `--feed NAME` to add the feed and its references together.
For a Git feed, `--ref` picks a tag or branch. Without one the CLI uses the
feed's `ref` or the highest `vX.Y.Z` tag. A location given with `--feed`
fails when an override of that name would replace it.

The CLI follows each selected document's pinned dependencies through the
same feed revision and adds them, naming the document that needs each one.
Use `--no-deps` to list missing dependencies instead. A dependency the
project already pins at another version stops the command.

A file inside the manifest directory is pinned where it is. Anything else
is copied under `--dir` (default `ldl`) as `ldl/FEED/PATH`, so builds never
read a feed. Copies are marked `"copied": true`. The CLI replaces or
deletes only those, so a file pinned in place stays the project's own even
after an override points the feed elsewhere. A file already at the copy
path with the same bytes is pinned without the mark, and different bytes
stop the command. A feed inside the project never offers the manifest or
the copy folder. When the file belongs to a release, every member of that
release is checked against its index first, and the reference records the
release and the index digest. A release index can sit above the feed root,
for example when a feed points at one folder of a release. Compare the
printed digest with the publisher's announcement on the first fetch, or
require it with `--release-sha256 HASH`. The CLI does not check signatures.

Every change previews by default. `--apply` checks all destinations, copies
new files, then replaces the manifest only if nobody changed it meanwhile.
A failure removes the files it copied. `--json` prints the same plan for an
agent.

## The manifest

The first `--apply` creates `project.ldl` or upgrades an existing
`ldl-consumer-draft/1` manifest. The upgrade renames `sources` to
`references`, including author checks after the root object, and keeps
everything else in the file. The CLI still reads unchanged `/1` manifests.

```ton
{
  specVersion = "1.0",
  format = "ldl-consumer-draft/2",
  target = "pricing",
  roots = ["acme/discount@2.1.0#discount"],
  feeds = {
    "acme": { "path": "\\\\files.example\\ldl" }
  },
  references = [
    {
      "id": "acme/discount",
      "version": "2.1.0",
      "path": "ldl/acme/acme/pricing/2.1.0/pricing/discount.ldl",
      "sha256": "…",
      "feed": "acme",
      "source": "acme/pricing/2.1.0/pricing/discount.ldl",
      "release": "acme/pricing@2.1.0",
      "releaseSha256": "…",
      "copied": true
    }
  ]
}
```

`target` and `roots` are optional in `/2`. Without them `ldl validate`
checks every pin and reports the count. With them `validate`, `plan`,
`resolve` and `translate` work as before. Every reference is checked, and
function drafts with an identity join the graph. Git references also store
`ref` and the resolved `commit`. The manifest is the lock for references.
A keyed manifest must be changed with the editing commands.

## Check for updates

```sh
ldl project reference outdated
ldl project reference outdated --fail-on major
ldl project reference update acme/discount
ldl project reference update acme/discount --apply
ldl project reference verify
```

`outdated` looks for a higher version of each document in its feed. For a
Git feed it reads the newest tag after the pinned one with the same prefix.
A pinned branch offers its new commit when the document changed there.
Each row shows the bump from comparing the pinned bytes with the candidate,
and whether a root selects the document. An unselected document cannot
change generated code. A moved tag or a document the feed no longer serves
is an error; name a new target with `--to` or `--ref` to move past it. `--fail-on` makes the command fail at that bump or above.

`update` previews the change for one reference or all of them, listing
added, removed and changed cases. `--to X.Y.Z` picks a document version in
a path feed or a tag version in a Git feed, and `--ref` names a tag or
branch in a Git feed. Apply replaces the copy, updates matching roots and
checks that the selection still resolves. It never regenerates code. Update
the dependencies a new version needs in the same command, or add missing
ones first. A reference another reference still pins at its current
version is refused until both move together.

`verify` reads the feeds. It confirms each local file, that each tag still
resolves to the pinned commit (a branch may move on), that the feed serves the pinned bytes and
that the release index is unchanged. `ldl validate` checks only local pins
and never reads a feed. Neither does `plan`, `resolve`, `translate` or
`verify --locked --offline`.

`list` shows each reference with its source and what requires it.
`remove` refuses a document another reference or a root still needs. It
deletes a copy only when its bytes still match the pin, skips a copy that
is already gone and leaves files pinned in place. `feed remove` refuses a feed that references still use.

## Limits

- Exact pins still conflict across versions of one dependency. See
  [decision 0004](decisions/0004-resolution.md).
- Version comparison is automatic only for `ldl-draft/1` function documents.
- Signature checking, OCI feeds and MCP tools for these commands are not
  implemented.
- `LibraryImport` still copies files without pinning them.
