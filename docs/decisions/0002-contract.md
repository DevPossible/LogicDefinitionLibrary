# 0002 Publish a behavioral contract

**2026-12-12 · Proposed** · LDL-1 · [Design](../design.md)

## Context

F-001-01 and F-001-02 require useful behavior in applications with different runtimes.

## Options

A shared binary constrains the runtime. Source templates multiply authoring work per language. Prose alone leaves edge cases unobservable.

## Decision

Try one UTF-8 JSON release document with explicit rules, stable IDs, errors, data-only vectors, exact dependencies and limitations. Distribute via an existing repository first.

## Consequences

Readers need a small parser. Publishers must clarify contradictions. Finite vectors underdetermine behavior, so independent probes and review remain essential.
