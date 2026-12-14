# Architecture

## Two halves

```diagram
user: User | answers in the chat
agent: Coding agent | follows the skills
skills: Skills and commands | guidance in Markdown
helper: Helper program | state, rules, files
files: Project folder | .assistantengineer and requirements
user -> agent: talks
agent -> skills: reads
agent -> helper: runs ae
helper -> files: reads and writes
```

The **guidance half** (`skills/`, `commands/`, `hooks/`) is prose that the agent follows. The **helper half** (`cmd/`, `internal/`) holds every rule that must not depend on the agent remembering it. See [ADR 0002](adr/0002-skills-plus-host-independent-helper.md).

## Launch

`launcher/ae` (POSIX) and `launcher/ae.cmd` (Windows) check for Go 1.22+, compute a hash of the sources, compile into `$AE_CACHE_DIR` (default `~/.cache/assistantengineer/<hash>`) with the network off, and `exec` the program. Exit 10 means Go is missing or too old and 11 that the build failed; both print JSON ([ADR 0003](adr/0003-go-standard-library-source-only.md)).

## Packages

| Package | Responsibility | Depends on |
|---|---|---|
| `cli` | Parses a command, calls the packages, prints JSON, maps outcomes to exit codes | all below |
| `state` | `state.json`: language, size, answers, phases, signals; budgets; atomic write with lock and backup | - |
| `sizing` | Small, medium or large from duration and signals | `state` types |
| `reqdoc` | Parse requirement Markdown, lint, pending markers, trace matrix, coverage | - |
| `gate` | Checklists (`checklists/*.json`), attestations, request and approval of a phase | `state`, `reqdoc` |
| `ui` | Loopback server, session cookie, answer collection, outcomes; files from `web/` | `state`, `board`, `security` |
| `diagram` | DSL → layout → SVG and PNG | - |
| `export` | DOCX, ODT, Markdown writers; renders `diagram` blocks | `diagram`, `reqdoc` |
| `board` | Pass / fail / pending per stakeholder need from recorded test results | `reqdoc` |
| `security` | Secret scan by place, pending risks, personal-data note | - |
| `audit` | Scan the source for network use and binaries; verify `SHA256SUMS` | stdlib `go/ast` |
| `doctor` | Environment checks with plain explanations | - |
| `conformance` | Tests about the project itself | `reqdoc` |

`assets.go` embeds `checklists/`, `web/` and `templates/` so the compiled helper is self-contained.

## Data

```
<project>/
  .assistantengineer/
    state.json        progress (+ state.json.bak, state.lock)
    results.json      test results for the board
    security.json     reviewer attestations for the security report
  requirements/
    BRS.md StRS.md SyRS.md SRS.md
    diagrams/         generated SVG and PNG
    export/           DOCX, ODT, Markdown
```

## Phase machine

```diagram
brs: BRS | interview
strs: StRS | interview
syrs: SyRS | derived
srs: SRS | derived
build: Build | tests and board
done: Done | all tests pass
brs -> strs: approved
strs -> syrs: approved
syrs -> srs: approved
srs -> build: approved
build -> done: tests pass
```

A phase is `locked`, `open`, `awaiting-approval` or `approved`. Only `approve`, with the user's quote and a passing re-check, moves to the next one ([ADR 0006](adr/0006-gates-need-checks-attestations-and-approval.md)).

## Asking questions

The agent prepares the whole batch of one document, `questions add` validates and stores it, and the agent shows it to the user (a local page, or a form in the chat when the page is unavailable). `next` gives the unanswered ones and `answer set` records each reply as it arrives, so a half-finished form resumes at the next question ([ADR 0015](adr/0015-in-chat-form-instead-of-web-page.md)). The six sizing questions (ids `size-*`) are free; interview questions are accepted only after the size is confirmed.

## Conventions

- Every command prints one JSON document on standard output; diagnostics go to standard error.
- Exit codes: 0 ok, 1 failed, 2 usage, 3 needs authorization, 4 language not chosen, 5 condition not met, 6 internal error, 10 no Go or too old, 11 build failed.
- Every refusal carries a `fix`: what the agent must do next. Messages are for the agent, never for the user.
- Requirement identifiers are `BR-`, `StR-`, `SyR-`, `SwR-` followed by digits; other identifiers such as `R-07` are ignored by the parser.
