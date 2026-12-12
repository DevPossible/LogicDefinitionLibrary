# 0012 Separate the public source from the website

**2026-12-12 · Accepted** · LDL-2

## Context

Teams need a stable source for the library draft, sample contracts and agent skills.
The website and its publishing workflow have a different release schedule.

## Decision

Maintain the source in GitLab and mirror protected branches to
[GitHub](https://github.com/DevPossible/LogicDefinitionLibrary). Treat every
commit reaching a protected branch as public. Keep deployment settings and
site assets in the separate website repository. The website imports reviewed
examples from one exact source commit.

## Consequences

The website can publish independently of the source. A change to a sample
requires a deliberate refresh in the website repository. Run the source
tests before importing it and the site tests before deployment.
