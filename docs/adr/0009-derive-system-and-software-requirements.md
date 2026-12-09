# ADR 0009: Derive SyRS and SRS without a second interview

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-14, SyR-15, SyR-16

## Context

Non-technical users cannot answer system or software questions, and asking them again wastes their time (StR-08).

## Decision

After the BRS and StRS are approved the agent generates the SyRS and the SRS from them, takes sensible defaults itself and records each as a visible decision with its reason, and asks only for a missing decision described by its results. It ends by asking whether the user reviewed and approves. Every requirement traces one level up; every software requirement has Given/When/Then criteria.

## Consequences

The interview stays short. The user approves documents they did not write, which is why decisions are listed and why the chain BR → StR → SyR → SwR is checked by `trace --check`.
