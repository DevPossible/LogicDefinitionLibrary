# Combine LDL documents

**CLI 0.10.0** · [CLI](cli.md) · [Editing](editing.md)

Use a bundle to transport exact files, a merge to create a new editable
library, or [resolution](selection.md) to select what a consumer adopts.
To share a release that others pin and update, publish a plain folder to a
[feed](distribution.md) instead.
These examples run from the repository root with a fresh output directory
or file for each command.

## Transport the original documents

```powershell
ldl bundle docs/examples/discount.ldl docs/examples/round.ldl docs/examples/discount.consumer.ldl --out pricing.bundle.ldl
ldl plan --bundle pricing.bundle.ldl --manifest discount.consumer.ldl
ldl translate --bundle pricing.bundle.ldl --manifest discount.consumer.ldl --out generated
ldl verify --bundle pricing.bundle.ldl --manifest discount.consumer.ldl --out generated --locked --offline
ldl unbundle pricing.bundle.ldl --out originals
```

The [bundle profile](../src/cli/schemas/bundle.ton) stores each member's
relative path, SHA-256 and original bytes encoded in base64. The membership
digest covers the ordered path and digest pairs. Compare the bundle hash
with an independently reviewed value when verifying its origin. Members
keep their own specification versions, identities, schemas, comments and
pins. The container has no entity keys and uses spec 1.0.

By default member names are basenames. Supply `--root DIR` to preserve a
subdirectory tree. Input order does not affect output. Nested bundles,
hidden paths, traversal, filename collisions including case differences and
file/directory conflicts fail validation. Extraction stages all members
before publishing a fresh directory. Include the manifest and all its
sources. With `--bundle`, the manifest defaults to `project.ldl` inside the
bundle and source lookups stay inside it. An absent pin fails resolution.

## Create an editable library

```powershell
ldl merge docs/examples/discount.ldl docs/examples/round.ldl --domain pricing --id example/pricing --version 1.0.0 --out pricing.ldl
ldl read pricing.ldl
ldl list pricing.ldl --kind function
```

`--domain` promotes pure operations to named functions. The pinned call from
`discount` to `nearest` becomes local. Simple author checks on rules and
cases move to their qualified paths. Resolve name conflicts or unsupported
checks in the source drafts first. The domain output uses the structural
reader. Use the bundle to reproduce the original consumer plan.

Omit `--domain` to combine compatible versioned drafts of the same profile.
They must agree on metadata, license, author schema and any shared operation
or domain signature. Distinct definitions, rules, cases and governance
records retain their identifiers. Equal records are included once. Arrays
preserve first occurrence in input order. Conflicting identities, versions,
aliases, bodies or mandatory resource constraints require explicit changes
before retrying. Move inline types to a shared explicit schema before merging.

Choose a fresh library identity and output path. A merge formats new TON
and records source identities and SHA-256 values in header comments.
Keep originals for their author comments and formatting. When any input
uses keys, the new file uses spec 1.1. The CLI allocates keys in input and
creation order, rewrites local references and returns the mapping for each
source. Retired keys stay behind with their original documents. All-unkeyed
inputs produce spec 1.0. The candidate is validated before publication.
Bundle and merge outputs require a filesystem supporting hard links.
No command changes existing consumer pins or replaces an input.
