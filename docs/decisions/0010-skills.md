# 0010 Publish a discovery skill and derive acceptance features

**2026-12-12 · Proposed** · LDL-1 · F-005 · F-006 · [Walkthrough](../enterprise.md)

## Context

A development agent must find relevant enterprise rules and apply only the selected
ones. Existing applications also contain candidate rules that need independent review.

## Options

Embedding all rules in every prompt increases context and obscures versioning.
Asking the implementing model to invent tests can reproduce its own misunderstandings.
Maintaining a separate hand-written feature suite for each target invites drift.

## Decision

Generate a library-specific discovery skill from the publisher catalog. Keep extraction
separate and label its outputs Draft. Make the consumer manifest authoritative for
selection. Translate the pinned cases deterministically into Gherkin and a matching
implementation brief. Keep native step adapters under consumer ownership.

## Consequences

A consumer can review changes before generation and verify derived artifacts offline.
The publisher must maintain stable case IDs. The host must supply real step bindings
and an independent policy check wherever adoption is mandatory.
