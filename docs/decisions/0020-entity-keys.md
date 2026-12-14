# 0020 Give each named entry a persistent local key

**13 December 2026 · Draft implementation** · [LDL-7](https://devpossible.atlassian.net/browse/LDL-7) · [Plan](../workspace-plan.md)

## Context

Inserting a requirement above the first one should leave existing tests
attached to the same behavior. Tests can also document a dependency,
operation or validation before an author identifies a particular rule.

## Decision

Keep existing IDs for consumers. Store a document-local `entityKeys` map
from a two-letter prefix and positive counter to a kind and owner-qualified
ID. Allocate in creation order within each kind. A deleted key maps to
`-` until explicit reissue. Reserve `#RQ1` and corresponding typed tokens
for references in authored text. See the [key table](../editing.md#keys).

Require a [specification header](../ton.md#specification-versions) as the
first property. Version 1.0 identifies an unkeyed document. Version 1.1
identifies a keyed document. First allocation changes both the registry
and header in the same validated edit.

Every test must link to a source entry. Reject unresolved links and tests
that cite another test as their source. Evaluate rule coverage separately.

## Consequences

An old draft has no creation history, so initialize it in file order.
Ordinary operations preserve keys. Reissue deliberately restarts each
counter in source order and rewrites all recognized local tokens with one
mapping. Review the mapping against the original byte digest. Coordinate
external links and consumer pins separately. Merging two independent
registries will require a mapping per input.
