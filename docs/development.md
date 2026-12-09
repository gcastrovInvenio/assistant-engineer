# Development

## Setup

You need Go 1.22 or newer, `make` and a POSIX shell. Nothing else: there are no dependencies to install.

```bash
git clone https://github.com/gcastrovInvenio/assistant-engineer.git
cd assistant-engineer
make check
```

The repository uses git's SHA-256 object format (`git rev-parse --show-object-format` prints `sha256`); clone it with a recent git (2.42 or newer). The workflows therefore use `actions/checkout@v6`; version 4 creates a SHA-1 repository and cannot fetch from this one. The Claude Code CLI is optional; with it, `make check` also runs `claude plugin validate .`. To try the plugin in a project:

```bash
claude --plugin-dir /path/to/assistantengineer
```

The first call of the helper compiles it into `~/.cache/assistantengineer/<hash>`. Set `AE_CACHE_DIR` to use another folder. Run the helper directly while developing:

```bash
go run ./cmd/assistantengineer --dir /path/to/project status
```

Environment variables: `AE_NO_OPEN=1` never opens a browser; `AE_CACHE_DIR` the build cache; `AE_ROOT` the plugin root (set by the launcher).

## Rules to remember

The hard rules are in [AGENTS.md](../AGENTS.md): standard library only, source only, no outgoing connections, English in the repository, neutral names. `.claude/settings.json` denies `go get`, `go install`, `go mod download`, `curl` and `wget` for agents working here.

## Fingerprints while developing

`SHA256SUMS` is rewritten only by `make sums` (called by `scripts/release.sh`). Between releases, `verify` reports every file you edited as "changed"; that is expected and does not fail the tests, which look only at network use and binaries. Never edit `SHA256SUMS` by hand.

## Changing behaviour

1. Change or add the requirement in [SRS.md](requirements/SRS.md) (and in the SyRS when the system level changes). Number new requirements after the last one.
2. Write the test first or next to the code. Mark it `// SwR-NN`.
3. Add or update the row in [testing.md](testing.md).
4. Run `make check`.
5. Add a line under `Unreleased` in [CHANGELOG.md](../CHANGELOG.md).
6. If the change is a hard-to-reverse choice, add an [ADR](adr/template.md).

`TestEverySoftwareRequirementHasAProof` and `TestOwnTraceabilityHasNoGaps` keep the documents and the tests in step.

## Writing skills

A skill is a folder `skills/<name>/SKILL.md` with front matter `name` (equal to the folder) and `description` (when to use it). Keep it short, imperative and in English. Everything that must never be skipped belongs in the helper, not in a skill. Commands in `commands/*.md` only point the agent to a skill.

## Working on the interface

The page is three files in `web/` embedded at build time (`assets.go`). No framework, no external resource, no inline script or style (the content security policy forbids them). Test it through `internal/ui/server_test.go`, which drives the server with HTTP requests, and by hand:

```bash
go run ./cmd/assistantengineer --dir /tmp/demo show board --no-open
```

Open the printed link in a browser. Check light and dark, keyboard-only use and a narrow window.

## Diagrams and exports

`internal/diagram` and `internal/export` are plain Go with golden-style assertions on structure (well-formed XML, mimetype first in ODT, images embedded). To look at the result, export to DOCX or ODT and open it in a word processor; this is not automated.

## Debugging the launcher

`sh -x launcher/ae version` shows each step; the build log is `$AE_CACHE_DIR/<hash>/build.log`. Exit 10 means Go is missing or too old; 11 means the build failed.
