# ADR 0015: Ask questions as a form in the chat, not in a web page

- Status: Accepted
- Date: 2026-12-11
- Supersedes: [ADR 0004](0004-local-web-page-for-answers.md) and [ADR 0005](0005-background-wait-without-polling.md)
- Related requirements: StR-24, StR-25, StR-27, StR-33

## Context

The first real use showed that the local web page works against the agent: the agent has to wait for a separate process, the page did not always carry every question the agent had decided to ask, answers had to be confirmed again in the chat, and the plugin needed a port, a session code and a browser opener. A form inside the chat gives the same easy answers (options, "Other" for free text) and the agent receives them directly.

## Decision

- There is no web page, no server and no listener. `internal/ui` and `web/` are removed; the only way to answer is the chat.
- The agent thinks of every question of a document first, queues the whole batch (`queue`), and asks it as a form with the host's option-question tool. One round per document (BRS, then StRS).
- The agent has nothing to wait for in the background, so ADR 0005 no longer applies.
- `internal/audit` now refuses `net/http` and any `net.Listen` anywhere in the source.

## Consequences

- Simpler and safer: nothing is opened on the computer; the plugin declares no network and no port.
- Pictures (diagrams) cannot be shown inside a form; they remain in the documents and in explanations.
- Projects created with an older version keep working; `mode` is always `chat`.
