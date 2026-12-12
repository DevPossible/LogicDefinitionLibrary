# 0009 Preserve the meaning of data and in-flight work

**2026-12-12 · Proposed** · LDL-1 · F-003 · [Definitions](../definitions.md)

## Context

One runtime may resume a workflow started by another. A provider can deliver a fact
twice or lose a response after a successful write. Releases can change during a wait.

## Options

Host-local inferred types make cross-runtime state ambiguous. Replaying every command
against the latest version can repeat effects or lose a valid transition. Requiring an
LDL runtime would force every application to share a persistence technology.

## Decision

Specify portable types, versioned events and operation failure semantics. Preserve
instance identity, state revision, definition and dependency pins separately. Require
stable command and delivery identities, explicit migration and documented compensation
where applicable. The consuming application provides durable storage and transport.

## Consequences

Hosts must demonstrate safe replay, compatibility and recovery. Event consumers can
select a payload contract independently of the producer. A conformance suite must
test interrupted and repeated operations alongside successful outcomes.
