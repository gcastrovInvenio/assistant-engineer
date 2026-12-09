# ADR 0011: Report secrets by place, never by value

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-26, SyR-36, SyR-37

## Context

The security report is shown to the user and may be shared; it must not become a leak (StR-12).

## Decision

The scan reports file, line and kind of a possible secret and never its value. Obvious placeholders and settings read from the environment are ignored; an environment file that is not ignored by version control is flagged. Every risk that cannot be checked automatically is reported as **pending** until the agent attests it with evidence. The board shows pass, fail or pending per stakeholder need, and `done` is refused while a test fails.

## Consequences

An honest report: unknown is never shown as safe. The scan is a helper, not an audit of the product.
