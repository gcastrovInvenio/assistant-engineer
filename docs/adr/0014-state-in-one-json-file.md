# ADR 0014: Keep the project state in one JSON file

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-10, SyR-28, SyR-29

## Context

Users must resume after closing everything (StR-07) and must be able to read and back up their progress.

## Decision

State lives in `.assistantengineer/state.json` inside the project: written atomically (temporary file then rename) under a lock, with a `.bak` copy that is used if the main file is damaged. Every answer is saved the moment it is given.

## Consequences

Simple, inspectable and diffable. Two helpers on the same project wait for each other through the lock; there is no merge of concurrent edits.
