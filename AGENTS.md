# AGENTS.md

Instructions for coding agents (and people) working **on** this repository. They are not the instructions the plugin gives to the agent that uses it; those live in `skills/` and `commands/`.

## What this project is

`assistantengineer` is a Claude Code plugin (also packaged for Codex, see [ADR 0016](docs/adr/0016-codex-packaging.md)) that interviews a non-technical person and produces four reviewed, traceable requirements documents (BRS, StRS, SyRS, SRS) before any code is written. It has two halves:

- **Guidance**: Markdown in `skills/` and `commands/`, plus `hooks/`. It tells the agent how to talk and what to run.
- **Helper**: a Go program in `cmd/` and `internal/` that owns the state and enforces the rules. It prints JSON on standard output. `launcher/ae` compiles and runs it.

Read first: [docs/README.md](docs/README.md) (index), [docs/architecture.md](docs/architecture.md), [docs/adr/README.md](docs/adr/README.md). The requirements are in [docs/requirements/](docs/requirements/); the author's stakeholder requirements (Spanish, authoritative) are in [docs/specs/](docs/specs/).

## Hard rules

1. **Go standard library only.** No third-party import, no `go get`, no `go mod download`. `go.mod` has no `require` lines. `internal/audit` and CI fail on violations.
2. **Source only.** Never commit a compiled program, an archive of one or a vendored binary. `dist/` is ignored.
3. **No outgoing network call**, and **no listener outside `internal/ui`**. Only `internal/ui` may import `net/http`, call `net.Listen("tcp", "127.0.0.1:0")` and start its own process (`os.StartProcess`); it serves the local question page while questions are open ([ADR 0017](docs/adr/0017-local-question-page-with-command-managed-store.md)). Never widen this: no other address, no `ListenAndServe`, no client call. `TestShippedSourceMakesNoOutgoingConnections` and the audit tests enforce it.
4. **Language policy.** Everything in the repository is English, including prompts, checklists, templates and docs, except `docs/specs/*.es.md` and the four documents in `docs/requirements/` (StRS, SyRS, SRS and the test list), which are the author's Spanish originals: they are the authority, and when code and document disagree the code changes, not the document, unless the author says otherwise. Text for the user is written by the agent at run time in the user's language. The machine keys `Trace:` and `Acceptance:` stay English.
5. **Neutral names.** No standard's name or number in the plugin name, command names, folders or file names (R-07). Write all text in our own words; never paste text from a standard.
6. **Secrets are reported by place, never by value**, in code, logs, tests and docs.
7. **Do not weaken a gate to make a test pass.** The gate, approval and `done` rules in `internal/gate` and `internal/cli` are the product.
8. **Plain language toward the user.** Anything the helper tells the agent to say must be short, one idea at a time, without unexplained jargon.

## Commands

```
make check        # format, vet, tests, audit, plugin validation: run before every commit
make test         # go test -count=1 ./...
make audit        # no outgoing network calls, no binaries
make validate     # claude plugin validate . (needs the Claude Code CLI)
make sums         # rewrite SHA256SUMS (only when releasing)
sh launcher/ae doctor  # what the launcher sees on this computer
```

## Where things are

| Path | What |
|---|---|
| `cmd/assistantengineer` | `main`, calls `internal/cli` |
| `internal/state` | project state, budgets, atomic writes |
| `internal/gate`, `checklists/` | checklists, attestations, approval |
| `internal/reqdoc` | parser, linter, traceability |
| `internal/diagram`, `internal/export` | drawing and DOCX / ODT / Markdown writers |
| `internal/questions`, `internal/form`, `internal/ui`, `internal/mcp` | question rounds and their protected store, the page templates, the local page server, the channel notice |
| `internal/board`, `internal/security` | traffic-light board and security report |
| `internal/audit`, `internal/doctor` | verification and environment checks |
| `internal/conformance` | tests about the project itself |
| `templates/` | the four document templates |
| `skills/`, `commands/`, `hooks/` | guidance for the agent |
| `.claude-plugin/`, `.codex-plugin/`, `.agents/` | packaging for Claude Code and for Codex (same version in all; a test keeps them equal) |
| `docs/` | documentation, ADRs, requirements |

## How to change things

- **New or changed behaviour**: change the requirement first (`docs/requirements/SRS.md`, and SyRS if the system level changes), then the code, then the proof row in [docs/testing.md](docs/testing.md). `TestEverySoftwareRequirementHasAProof` and `TestOwnTraceabilityHasNoGaps` fail otherwise. Number new requirements after the last one; never renumber.
- **A decision that is hard to reverse**: add an ADR (`docs/adr/template.md`).
- **A new command**: register it in `internal/cli/cli.go`, add it to `help`, test it through `cli.Main`, and mention it in `docs/user-guide.md` if the user sees it.
- **A new checklist item**: edit `checklists/<phase>.json`; `auto` items need code in `internal/gate`, `agent` items need a plain wording the agent can attest with a note.
- **A new refusal in the helper**: it must carry a `fix` (what the agent does next); the message is never shown to the user.
- **Version bumps** only through `scripts/release.sh`.

## Style

`gofmt`, short functions, errors returned with context, no global state outside `internal/cli`. Tests sit next to the code; name the test after the behaviour and put `// SwR-NN` on tests that prove a requirement. Commit messages follow Conventional Commits (`feat:`, `fix:`, `docs:`, `test:`, `chore:`).

## Before you finish a task

Run `make check`. If a requirement changed, regenerate the matrix with `go run ./cmd/assistantengineer --dir docs trace --md` and update [docs/traceability.md](docs/traceability.md) only when the change affects it. State plainly what you did not verify (for example the Windows launcher).
