# 0005 Keep reviewed source and verify it offline

**2026-12-12 · Proposed** · LDL-1 · [Design](../design.md)

## Context

F-001-07 through F-001-09 require fast builds, preserved edits and rollback.

## Options

Generating on every build gives the model authority to change a release. A remote-only cache introduces a build dependency and retention risk.

## Decision

Check in reviewed native source with snapshots, lock and receipt. Run a read-only check on every build. Generate explicitly on adoption or a material input change.

## Consequences

Reviewers see larger diffs. Reverting the change restores exact bytes. A publisher cannot force an update and consumers still need a rollout process.
