# 0011 Compose an application from existing definitions

**2026-12-12 · Proposed** · [Application profile](../applications.md)

## Context

An application exposes multiple independent entry points. Treating the entire
system as one process or workflow would invent a caller or a lifecycle it lacks.

## Options

A module supplies scope but lacks deployment and experience contracts. A single
graph across all targets can accidentally move server-only dependencies to clients.

## Decision

Use an optional release-level application profile. Reference existing entries
per target. Describe surfaces, journeys, state, interfaces, constraints and
coverage. Resolve separately at trust boundaries. Keep consumer policy local.

## Consequences

An application and a single function can share one release. Publishers must
supply interface and end-to-end evidence to make application-level claims.
A partially extracted application remains useful as an explicitly scoped draft.
