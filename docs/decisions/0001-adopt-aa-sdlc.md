# 0001: This repository adopts the AA-SDLC framework

**Date:** 2026-12-12 | **Status:** accepted | **Ticket:** none

## Context

The repository was initialised with `aa init` on 2026-12-12. AA-SDLC is opinionated
(https://aasdlc.com); adopting it means accepting its opinions, which are listed in the
framework's README, and running its steps through the agent commands it installs.

## Options

- **A. Adopt the framework.** Chosen.
- **B. Do not.** Then this folder, the project config, and the installed commands are removed.

## Decision

Option A. The project config, the conventional folders, the root script stubs, and this
decision record sequence were laid down by `aa init`. The next step is
`/aa-fw-health` then `/aa-fw-init` in the agent.

## Consequences

- Every significant decision from here on is the next numbered record in this folder (O-18).
- Every unit of work anchors on a ticket in the one configured ticket project (O-03, O-09).
- The root scripts are the contract for building, testing, and packaging (O-06).
