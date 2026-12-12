# 0008 Generate from explicit consumer entry points

**2026-12-12 · Proposed** · LDL-1 · F-004 · [Design](../selection.md)

## Context

A consumer selecting one report should avoid unrelated writers and service dependencies.

## Options

Generating every export defeats selective adoption. Discovering roots only by scanning
application code misses external commands and dynamically registered event handlers.

## Decision

Use a reviewed root list per target. Resolve all reachable behavior and contracts while
retaining release-wide obligations. Keep full provenance separate from the fingerprint
of selected generation inputs. Reuse reviewed bytes only after both checks succeed.

## Consequences

The manifest must name dynamic entries. The plan can explain why each member and
binding is needed. A new release can require review without requiring new source.
