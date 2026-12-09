# ADR 0006: Phase gates need checks, attestations and the user's approval

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-39, SyR-40

## Context

A phase that the agent can approve by itself is not a control. Some checks are mechanical (pending markers, missing traces); others need judgement (is the problem stated clearly?).

## Decision

Each phase has a checklist of **automatic** items run by the helper and **judgement** items the agent must attest with a pass or fail and a note. `gate request` needs everything to pass. `gate approve` needs the phase to be awaiting approval, the checks to pass again at that moment and a quote of the user's own words. Phases cannot be skipped. Any pending marker (TBD, TODO, "por definir" and the like) fails the gate.

## Consequences

The next phase opens only with a real approval and a document without open points. The cost is some ceremony; the agent is told in the skills to keep it invisible to the user.
