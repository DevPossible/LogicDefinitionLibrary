# 0007 Share resource names and declare access at the point of use

**2026-12-12 · Proposed** · LDL-1 · F-003 · [Design](../selection.md)

## Context

A module can contain a local formatter, a reader and a writer. A consumer needs to
know exactly which database operations a selected function can cause.

## Options

Module-wide grants hide the distinction between readers and writers. Repeating a
complete resource description on each function creates conflicting copies.

## Decision

Share resource references in optional modules. Reserve module requirements for
unconditional bindings. Declare direct operations on each function, process and
workflow step. Derive effective use from reachable calls. Separate caller access from
provider effects and apply the consumer's policy to both.

## Consequences

Pure members can remain usable offline. Authors must enumerate even predicate reads.
The host still enforces permissions and must supply evidence for indirect effects.
