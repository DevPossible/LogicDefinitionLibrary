# 0015 Trace assertions to conditions and ordered observations

**2026-12-12 · Proposed** · LDL-1 · [Behavioral contracts](../behavioral-contracts.md)

## Context

Replaying thousands of generated examples can still miss an upstream assertion.
Two clients can end with the same empty list after deleting different items.
A final result alone hides both gaps.

## Options

Copying test code ties the consumer to one runtime. Deriving policy from
reference outputs can preserve a defect. Repeating scenarios independently in
each adapter makes omissions hard to see.

## Decision

F-008-01 through 03 give behavioral constraints and ordered validations IDs,
timing and failure semantics. F-009-01 through 04 require an inventory of
source assertions, explicit dispositions and reverse coverage of requirements.
F-010-01 through 04 use shared ordered steps, fixture identities, intermediate
assertions and named lifecycle boundaries. Keep these records on the existing
definitions, cases and profiles. The eight definition kinds stay unchanged.

## Consequences

The translator must preserve case and step identities, including negative
expectations. Native adapters map actions and report observations independently.
Owners must review inferred rules and conflicts. Consumers can replay selected
cases without importing the publisher's test framework. The portable encoding
and generic runner remain proposals.
