# ADR 0017: A local question page, with questions managed by commands

- Status: Accepted
- Date: 2026-12-14
- Supersedes in part: [ADR 0015](0015-in-chat-form-instead-of-web-page.md) (the form in the chat stays as the fallback)
- Related requirements: StR-15, StR-41, StR-42, SyR-086 to SyR-091, SwR-094 to SwR-108

## Context

The chat form of ADR 0015 shows at most four questions per call and the agent spends context on every round. The author asked for the questions to be answered all together on a clean page, with a comfortable format for each question type, a progress counter, light and dark themes and a loading animation, and with the agent not waiting or polling. The plan and the approved prototypes are in the author's report folder; the decisions D1 to D19 below come from it.

## Decision

- **A page, served locally.** `internal/ui` serves it on `127.0.0.1` with a port the system picks, only while questions are open (D3). It stops after two idle hours (D10).
- **Questions are managed by commands**, not by files the agent edits (D4, D5): `questions add|list|show|update|archive|publish|done|repair` and `answers`. The agent writes a round in a compact text format and every round is validated before it is saved (D16: `queue` and the JSON batch are gone). The store is `.assistantengineer/questions.json`; no database, because the project uses only the Go standard library.
- **Protected store (P1 to P9).** Atomic writes, a `.bak` copy of the last good version, a SHA-256 fingerprint in `state.json`, a tolerant reader that keeps valid questions and sets the rest aside, and a silent repair that never blocks the agent.
- **Waking the agent without polling (D1, D2).** The Stop hook (`hook stop`, timeout 600 s) waits while the page is open and, when the user sends the round, returns a fixed text asking the agent to run `answers --round N`. In Claude Code an MCP server (`assistantengineer mcp`, `claude/channel` capability) also sends a fixed notice. The hook always acts; the channel is an extra, and a duplicate is harmless because `answers` marks the round read. The page is never closed by the hook.
- **Security (S1 to S12).** Loopback only; a one-time token becomes an `HttpOnly; SameSite=Strict` cookie; `Host` and `Origin` checks; POST plus a custom header and JSON only; no CORS; a CSP with `default-src 'self'; frame-ancestors 'none'`; size limits; a fixed list of routes; fixed text in the hook and channel; approvals never go through the page; no answers in logs.
- **Audit.** Only `internal/ui` may import `net/http`, call `net.Listen("tcp", "127.0.0.1:0")` and start its own process (`os.StartProcess`, no `syscall`, no `os/exec` command). Outgoing calls, other addresses and `ListenAndServe` are refused everywhere.
- **Chat fallback.** If the page cannot start, or after three refused rounds, or when the user asks (`questions done --chat`), the agent asks in the chat as before (`next`, `answer set`).
- **Language (D19).** Everything inside the plugin is English; the agent translates the page texts once per project (`ui texts set`).
- **Approvals and the summary stay in the chat** (D6, D7).

## Consequences

- The plugin is no longer "no port". The honest statement is: nothing leaves the computer, and the only port is a local one, opened while questions are open, reachable only from this computer with a one-time link. README, SECURITY.md, `docs/security.md` and `transparency` say so.
- A process outlives the command that started it (the page server). It writes `ui.json` (port, pid, heartbeat and an unused link token) in the project and removes it when it stops.
- Not verified by the author: Windows, macOS, a real Codex desktop app (its hook sandbox, whether the chat is blocked while the hook waits, ports inside the sandbox, the integrated browser) and whether a Claude Code channel is accepted by a given installation. The hook is the guaranteed path.
