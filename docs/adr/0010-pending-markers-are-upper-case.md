# ADR 0010: Pending markers: upper-case words only

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-39

## Context

The gate must block documents with open points, but the Spanish word "todo" (everything) is common and quoted examples of markers appear in documents about the checks themselves.

## Decision

Only the upper-case words `TBD`, `TBC`, `TODO` and `FIXME`, plus phrases such as "to be decided", "por definir", "à définir" and "noch festzulegen" (matched in any case), `???` and `[?]`, count as markers. Text inside inline code spans and fenced blocks is ignored.

## Consequences

Fewer false alarms in Spanish documents. A bare `tbd` written in lower case is not detected, nor are phrases in languages not on the list; the judgement items of the checklists cover those cases.
