# Publishing

The plugin is distributed **as source in a git repository that is also a Claude Code marketplace**. There is no package registry, no binary and no installer ([ADR 0012](adr/0012-git-marketplace-with-semver-and-checksums.md)).

## What users get

```bash
claude plugin install assistantengineer --marketplace gcastrovInvenio/assistant-engineer
```

Claude Code 2.1.292 or newer. The same works inside a session as `/plugin install assistantengineer --marketplace gcastrovInvenio/assistant-engineer`.

`.claude-plugin/marketplace.json` lists one plugin with `"source": "./"`, so the repository root is the plugin. Marketplaces from third parties do not auto-update by default: users run `claude plugin update assistantengineer@assistantengineer` (or enable auto-update in `/plugin`, Marketplaces tab). The plugin version in `plugin.json` decides what counts as new.

To pin a release, add the marketplace at a tag first (`claude plugin marketplace add gcastrovInvenio/assistant-engineer#v0.1.0`) and then install from it. Not yet tested: whether `--marketplace` accepts the `#tag` form directly. The helper is compiled on first use on each user's machine (Go 1.22+ required, offline).

## Codex

`.agents/plugins/marketplace.json` lists the same plugin with `"source": {"source": "local", "path": "./"}`, and `.codex-plugin/plugin.json` is its manifest (same name and version; `TestCodexManifestsAreWellFormed` keeps them equal and `scripts/release.sh` bumps all three). Users add the repository with `codex plugin marketplace add gcastrovInvenio/assistant-engineer` and install from `/plugins`. This was written from Codex's documentation and not tried. Plugins that bundle hooks are not eligible for Codex's public directory; remove `hooks` from `.codex-plugin/plugin.json` before applying there. See [platforms.md](platforms.md).

## Where Claude Code and claude.ai differ

The launcher lives in `launcher/`, not `bin/`: the plugin validator warns that claude.ai refuses plugins with files in `bin/`, while Claude Code accepts them. With `launcher/` the same package can later be offered on claude.ai. `claude plugin validate .` still prints one harmless warning: `CLAUDE.md` at the root is for contributors to this repository and is not loaded as plugin context. The manifest declares `"network": {"hosts": []}` because the plugin reaches no host.

## Versioning

Semantic Versioning: `MAJOR.MINOR.PATCH`.

- MAJOR: a change that breaks projects already in progress (state format, command contract, requirement identifiers).
- MINOR: new behaviour that is backward compatible.
- PATCH: fixes and wording.

The version lives in four places that must be equal: `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`, `.codex-plugin/plugin.json` and `Version` in `internal/cli/cli.go`. `TestVersionMatchesPluginManifest` fails when they differ. Only `scripts/release.sh` changes them.

## Making a release

1. Be on `main` with a clean tree and a `## [X.Y.Z] - Unreleased` heading at the top of [CHANGELOG.md](../CHANGELOG.md) describing the changes.
2. Run:

   ```bash
   scripts/release.sh X.Y.Z
   ```

   It bumps the three versions, dates the changelog entry, writes `SHA256SUMS` (`make sums`), runs `make release-check` (format, vet, tests, audit, plugin validation, fingerprint verification), commits `chore(release): vX.Y.Z` and creates the annotated tag `vX.Y.Z`. It does **not** push.
3. Review the commit and the tag, then push both:

   ```bash
   git push && git push origin vX.Y.Z
   ```

4. The `release` workflow runs on the tag: it checks that the tag equals the manifest version, repeats the checks including `verify`, and signs `SHA256SUMS` with a build-provenance attestation (Sigstore, via GitHub), and creates the GitHub release with `SHA256SUMS` attached and the changelog as notes. Only the release job has write permissions; the checks run read-only.

Anyone can check that a downloaded `SHA256SUMS` was produced by this repository's workflow:

```bash
gh attestation verify SHA256SUMS --repo gcastrovInvenio/assistant-engineer
```

## What is in the repository at a tag

Only readable source and text: `*.go`, `go.mod`, `launcher/ae`, `launcher/ae.cmd`, Markdown, JSON, `templates/*`, `checklists/*`, one PNG icon and `SHA256SUMS`. `TestShippedSourceHasNoBinaries` and the `verify` command refuse anything else.

## Verifying a release as a user

```
/assistantengineer:verify
```

or `sh launcher/ae verify` in a terminal. It reports network use in the source, executable files that should not be there, and every file that differs from `SHA256SUMS`, is missing from it or is extra.

## Continuous integration

`.github/workflows/ci.yml` runs on every push to `main` and every pull request, on Linux: formatting, vet, tests, the audit, and a check that the launcher builds the helper offline. Plugin validation (`claude plugin validate .`) runs in `make check` where the Claude Code CLI is installed.

## Other hosts

The helper has no dependency on Claude Code. A wrapper for another host needs only its own manifest and a way to run `sh launcher/ae`. Nothing for other hosts is published yet; see [platforms.md](platforms.md).

## Before the first public release

See [open-questions.md](open-questions.md): the maintainer contact in `SECURITY.md`, and a manual run on Windows and macOS (neither is covered by CI).

## Linting of this repository

`.github/workflows/lint.yml` runs in parallel with `ci.yml` and before every release: `scripts/check-source-only`, golangci-lint (`.golangci.yml`: govet, staticcheck, errcheck, ineffassign, unused, gosec), ShellCheck, actionlint and Biome (`biome.json`). Actions are pinned by commit; downloaded tools by version and SHA-256. None is added to `go.mod` or stored in the repository. On pull requests only new issues are reported. The target is 60 seconds or less with a warm cache; measure the first five runs. `make lint` runs whatever is installed locally and skips the rest.
