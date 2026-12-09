# ADR 0002: Skills for guidance, a host-independent helper for rules

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-01, SyR-02

## Context

The plugin must work first in Claude Code and later in other agent hosts (StR-01). Guidance for the agent is prose; rules that must never be skipped (phase order, budgets, approval) cannot depend on the agent remembering them.

## Decision

Split the product in two. Markdown **skills and commands** tell the agent how to behave. A **helper program** (`assistantengineer`, called through `launcher/ae`) owns the state and enforces the rules: it refuses a locked phase, an oversized question batch, an approval without the user's words. The helper speaks JSON on standard output and has no dependency on the host.

## Consequences

Other hosts only need thin wrappers around the same helper. Rules are testable with ordinary tests. The agent still decides how to word things, so the skills stay short and the helper refuses the steps that matter.
