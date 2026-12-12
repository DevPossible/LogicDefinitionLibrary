# 0013 Name the consumer subset Resolved LDL

**2026-12-12 · Proposed** · LDL-1 · LDL-2

## Context

An application may use just one operation from several large libraries. Reviewers
need to see which rules and tests reach a particular target and why.

## Decision

Call the publisher's complete versioned contract a **Published LDL**. The application
manifest requests entry points and describes the target and bindings. For each
target the resolver derives a **Resolved LDL** containing the selected behavior and
its reachable dependencies. Preserve qualified IDs, source digests, dependency paths,
rules, cases, constraints and resource access. Keep the original releases intact.

The lockfile records the exact inputs and edges needed to reproduce the selection.
The translator uses the compatible Resolved LDL to produce an implementation brief
and Gherkin scenarios. The application owns the native implementation and adapters.

## Consequences

A reviewer can trace a required dependency back to the request and a generated
scenario back to its publisher case. A conflict stops adoption before code generation.
The [dashboard pilot](../selection.md) previews selection. The serialized format and
whether the resolver persists an intermediate file remain open.
