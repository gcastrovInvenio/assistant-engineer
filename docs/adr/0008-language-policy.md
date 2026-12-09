# ADR 0008: English inside, the user's language outside

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-03, SyR-04

## Context

The plugin must be maintainable by an international team and usable in any language (StR-02).

## Decision

Everything shipped in the plugin (prompts, checklists, templates, instructions) is English. Everything the user reads is written by the agent in the user's chosen language, which is the first question of every session. Fixed interface texts are supplied by the agent through an overlay file `.assistantengineer/i18n.json`. The machine keys `Trace:` and `Acceptance:` stay in English in every language so tools can read them; pending-marker words are checked in several languages.

## Consequences

One source of truth for prompts. A new language needs no code change. Quality in a language depends on the model.
