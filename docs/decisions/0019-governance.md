# 0019 Keep obligations and recommendations distinct in a governance set

**13 December 2026 · Draft implementation** · [LDL-7](https://devpossible.atlassian.net/browse/LDL-7) · [Plan](../workspace-plan.md)

## Context

The [sales example](../examples/governance.ldl.ton) requires an audit record
for a user edit. It also recommends optimistic concurrency. An agent needs
to see which condition it must satisfy and why it applies.

## Options

Copying both sentences into each operation obscures their source and makes
updates hard to review. A single list of instructions leaves the agent to
infer which ones are mandatory. A new callable operation would give a policy
an execution model it does not need.

## Decision

Try a standalone, versioned [TON profile](../ton.md#governance-records).
Group mandatory policies and advisory guidance by reference. Keep tenets,
doctrines and decisions as context. Select explicit labels and preserve
matching set edges so a shared policy has one body and multiple origins.

## Consequences

The [CLI report](../cli.md#inspect-a-governance-set) can explain declared
obligations offline. Its digest identifies the inspected bytes. Trust,
applicability to actual application operations and observed compliance
require additional evidence. Existing consumer selection is unchanged.
