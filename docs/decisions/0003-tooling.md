# 0003 Separate agent judgment from repeatable checks

**2026-12-12 · Proposed** · LDL-1 · [Design](../design.md)

## Context

F-001-07, F-001-10 and F-001-11 require offline verification and independent grading.

## Options

An agent-only workflow is hard to replay offline. A complete compiler needs a formal language before we have evidence for one.

## Decision

Specify deterministic resolution and verification independent of the model. Prototype them behind a small cross-platform CLI and keep authoring and native generation in two skills.

## Consequences

A build needs a pinned verifier. Alternative implementations can share conformance fixtures. Language, distribution and final command syntax remain open.
