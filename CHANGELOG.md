# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [0.1.0] - Unreleased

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
