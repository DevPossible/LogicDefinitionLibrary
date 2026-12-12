# 0006 Separate organizational scope from callable behavior

**2026-12-12 · Proposed** · LDL-1 · F-002 · [Definitions](../definitions.md)

## Context

A consumer needs a small function that may invoke one step of a workflow. Another
consumer needs only a local calculation from the same domain. The former must discover
its provider requirements and the latter should remain usable offline.

## Options

A strict workflow → process → function hierarchy rules out the first use case.
A flat collection of operations loses the author's guidance about scope and test intent.
Resolving a whole namespace would impose unrelated provider requirements.

## Decision

Use a domain for names and external resources for required capabilities. Functions,
processes and workflow steps share an operation contract. A process returns one final
answer per invocation. A workflow instance advances one step per command and exposes
the resulting state. Either can use asynchronous execution.

Resolve calls from the selected entries. Carry effects
and provider constraints along each path. Keep release-wide constraints unconditional.

## Consequences

The same operation can be generated idiomatically in several languages. A function can
have an expensive or effectful implementation, so tools must show its inherited effects.
Authors have to specify control flow and error handling separately from the call list.
Valid workflow transition loops are independent of the acyclic dependency graph.
The host must preserve workflow state across calls and handle definition upgrades.
