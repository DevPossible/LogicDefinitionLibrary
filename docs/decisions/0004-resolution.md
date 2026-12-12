# 0004 Keep the dependency graph authoritative

**2026-12-12 · Proposed** · LDL-1 · [Design](../design.md)

## Context

F-001-03 through F-001-06 require diagnostics through diamonds and native dependencies.

## Options

Concatenating descriptions loses ownership. Independent per-root resolution can miss collisions. General range solving adds choices to the pilot.

## Decision

Resolve exact versions together per target. Retain edges and provenance. Generate a combined or per-node view from the same lock. Intersect allowed target tuples before synthesis.

## Consequences

An upgrade can require coordinated changes to several roots. The resolver can explain why a target is excluded, and a large graph need not fit in one prompt.
