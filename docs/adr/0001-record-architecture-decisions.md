# ADR 0001: Record architecture decisions

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-24

## Context

The project has many choices that are not visible in the code (why Go, why a local web page, why source-only). Contributors and users who audit the plugin need the reasons, not only the result.

## Decision

Every choice that is hard to reverse or that a newcomer would question gets a short record in `docs/adr/`, numbered in order, using the template in [template.md](template.md). A record is never edited to change its meaning: a later record supersedes it and the old one is marked `Superseded by`.

## Consequences

Reasons survive turnover and can be reviewed in a pull request. The cost is a few minutes per decision.
