# ADR 0004: Answer questions in a local web page

- Status: Superseded by [ADR 0015](0015-in-chat-form-instead-of-web-page.md)
- Date: 2026-12-09
- Related requirements: SyR-23, SyR-32, SyR-34, SyR-35

## Context

Typing answers in a chat is tiring for non-technical people; choices, scales and points are easier in a form (StR-04). A page opened from the helper must not expose the project to other programs or sites.

## Decision

The helper starts a small web server on `127.0.0.1` with a random port and shows one question at a time. Every request needs a session cookie that is set only by a one-time link; requests with a foreign `Host` or `Origin`, or without the `X-AE` header, are refused; a strict content security policy allows only the page's own files; the page has no external resource. The user can switch to the chat at any time without losing answers.

## Consequences

A friendlier form with a small, auditable attack surface. A closed tab, a page that never loaded and a switch to chat are reported as distinct outcomes so the agent can react.
