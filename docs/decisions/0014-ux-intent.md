# 0014 Describe UX intent on user-facing surfaces

**2026-12-12 · Proposed** · LDL-1 · F-007 · [Designer brief](../ux-intent.md)

## Context

The [application profile](0011-application.md) lists states and journeys.
“Offer retry” alone leaves a designer guessing which review to request
and what must stay hidden while the request runs.

## Options

Copying the original control tree binds a port to the old platform. A prose
brief alone makes it hard to trace actions to cases. A new callable definition
would give the experience an execution model that the application already owns.

## Decision

Attach an optional UX brief to a surface. Capture audience, purpose,
information priority, relationships and actions. Link actions to journeys
and existing interfaces. The consuming agent chooses the native interaction
design using local conventions. Keep implementation details out of the LDL.

## Consequences

F-007-01 separates observations from intent during extraction. F-007-02 carries
the brief into the client plan while preserving the server boundary. F-007-03
checks recovery across different designs. F-007-04 keeps operation-only
consumers independent. Qualitative design goals still need human review.
Independent packaging of reusable UX briefs remains an open question.
