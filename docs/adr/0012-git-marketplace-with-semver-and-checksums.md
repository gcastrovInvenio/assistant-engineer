# ADR 0012: Publish as a git marketplace with SemVer tags and checksums

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-24, SyR-25

## Context

Users install plugins from a marketplace and want to verify what they received (StR-18). Maintainers need a release that cannot silently diverge.

## Decision

The repository is itself a Claude Code marketplace (`.claude-plugin/marketplace.json`). Releases are tags `vX.Y.Z` made by `scripts/release.sh`, which bumps the versions in both manifests and in the helper, rewrites the changelog, refreshes `SHA256SUMS`, runs every check and tags without pushing. The release workflow repeats the checks, publishes `SHA256SUMS` with the release and refuses a tag that does not match the manifests. The helper's `verify` command compares the installed files with those fingerprints.

## Consequences

Anyone can reproduce and check a release. Fingerprints protect against accidental or later tampering; they do not replace trust in the maintainer. See [publishing](../publishing.md).
