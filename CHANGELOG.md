# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [0.2.0] - Unreleased

### Changed

- **BREAKING:** the local web page is gone. Questions are asked as a form in the chat, one round per document ([ADR 0015](docs/adr/0015-in-chat-form-instead-of-web-page.md)). The commands `ask`, `show`, `i18n` and `set mode` are removed and the plugin opens no port.
- **BREAKING:** only `/assistantengineer:start` is visible; status, export, board, report, transparency, verify and build are asked for in the user's own words (the skills are hidden from the menu).
- The six sizing questions (`size-*`) no longer count against the question budget, and interview questions need a confirmed size. This fixes a budget check that could never pass.
- Only the six ids `size-months`, `size-users`, `size-architecture`, `size-sensitive-data`, `size-legal` and `size-manual-labor` are free; any other `size-` id is refused. Answering an interview question before the size is confirmed is refused with `size-not-confirmed`. Projects saved by an older version keep their answers and tolerate the questions already asked, but no more.
- `board --text` and `report --text` require `results accept` once the product is finished (as the old `show` did).
- Every refusal of the helper carries a `fix` for the agent; the agent never shows internal messages to the user.
- Documents have no approval fields and no "to be approved" marks; assumptions and approvals are asked in the chat after a short summary.

### Added

- **Local question page** ([ADR 0017](docs/adr/0017-local-question-page-with-command-managed-store.md)): every round is answered together on a page served on `127.0.0.1`, with a template per question type, a progress counter, light and dark themes and a loading animation. New commands `questions add|list|show|update|archive|publish|done|repair`, `answers`, `ui serve`, `ui texts get|set`, `hook stop` and `mcp`; the protected store `.assistantengineer/questions.json`; a Stop hook and, in Claude Code, a channel notice. The chat form stays as the fallback. **Breaking:** `queue` and the JSON batch are gone; the plugin now opens one local port while questions are open.
- Codex support, from the same source: `.codex-plugin/plugin.json`, the catalogue `.agents/plugins/marketplace.json` and `hooks/codex-hooks.json` ([ADR 0016](docs/adr/0016-codex-packaging.md)). Written from Codex's public documentation; **not yet tried in an installed Codex**.
- The skills find the launcher from their own location (`<root>`) instead of only `${CLAUDE_PLUGIN_ROOT}`, and the session-start note prints the launcher's path.
- The launcher compiles the helper with Go's cache, temporary folder, module folder and usage counters inside `.assistantengineer/bin/scratch/` (removed afterwards) and with `-buildvcs=false`, so the first build writes nothing in the home folder; it no longer starts Go when the compiled helper already exists.
- `init --name` creates the project in its own snake_case folder; `status` and the session hook find projects in subfolders.
- Skill `formal-restatement`: informal writing is restated formally and confirmed with "Did I understand correctly?".
- Usage section in the README: `/assistantengineer:start` and `/goal Realiza el proyecto de acuerdo a los documentos.`

## [0.1.0] - 2026-12-09

First version, built from the stakeholder requirements StRS v0.2.

### Added

- Guided interview for the BRS and the StRS, with question budgets by project size, assumptions and delegation.
- Generation of the SyRS and the SRS from the approved documents.
- Phase gates: mechanical checks, attested judgement items, pending-marker rule, explicit user approval, no phase skipped.
- Requirement parser, linter and traceability matrix (`BR-` → `StR-` → `SyR-` → `SwR-`).
- Local web interface (loopback only, one-time session code) with question flow, traffic-light board and security report.
- Chat mode and switching between interface and chat without losing answers.
- Own diagram engine (SVG and PNG, no external library) and DOCX / ODT / Markdown export with Markdown fallback.
- Security report that never prints secret values.
- Documentation, architecture decision records, `AGENTS.md`, the project's own SyRS and SRS, a requirement-to-test table checked by `internal/conformance`, and the release process (marketplace, SemVer tags, `SHA256SUMS`, CI and release workflows).
- Source-only distribution, compiled on the user's computer; `verify` command (network scan, binary scan, SHA-256 fingerprints).
- Claude Code plugin packaging, commands, skills and a session-start hook.
