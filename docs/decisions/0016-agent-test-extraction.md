# 0016 Have the LLM extract tests directly

**2026-12-12 · Proposed** · LDL-1 · F-009-05 and F-009-06 · [Test evidence](0015-test-evidence.md)

## Context

The pilot used separate readers for two test formats. Each reader depended
on the source syntax. Even a small change to a helper could alter what an
assertion means without changing its call site.

## Decision

The LLM running [the extraction skill](../../skills/ldl-extract/SKILL.md)
reads tests, fixtures, helpers and requirements together. It writes draft
cases and trace links directly. New frameworks need no dedicated importer.
Missing tests lead to proposed cases. Missing evidence stays explicit.

## Consequences

Review the inventory and diff against the original sources. The agent can
miss assertions or misinterpret a matcher. A local checker can flag broken
links and changes to pinned data, but cannot establish completeness from
the agent's own inventory. Use independent discovery or execution evidence
where available. Routine builds replay reviewed inputs without an LLM.
