# ADR 0005: Wait for the user in a separate process

- Status: Superseded by [ADR 0015](0015-in-chat-form-instead-of-web-page.md)
- Date: 2026-12-09
- Related requirements: SyR-33, SyR-38

## Context

While the user answers, an agent that keeps asking "are you done?" burns the user's model quota and may time out (StR-19).

## Decision

The agent runs `ask` as a background command. The helper waits locally, makes no model request and exits when the user finishes, closes the page, switches to chat or the timeout passes. The agent is woken by that exit and reads the outcome (`complete`, `closed`, `ui_not_loaded`, `switch_to_chat`, `timeout`).

## Consequences

Waiting costs nothing. The outcome codes become part of the helper's public contract and are covered by tests.
