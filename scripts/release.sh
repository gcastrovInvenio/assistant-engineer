#!/bin/sh
# Prepare a release: bump the version everywhere, refresh the fingerprints,
# run every check and create the tag. It does not push: pushing is yours.
#
# usage: scripts/release.sh 0.2.0
set -eu

[ $# -eq 1 ] || { echo "usage: $0 X.Y.Z" >&2; exit 2; }
V="$1"
case "$V" in [0-9]*.[0-9]*.[0-9]*) ;; *) echo "version must look like 1.2.3" >&2; exit 2 ;; esac

cd "$(dirname "$0")/.."
[ -z "$(git status --porcelain)" ] || { echo "the working tree must be clean" >&2; exit 1; }

sed -i.bak -E "s/(\"version\": *\")[0-9]+\.[0-9]+\.[0-9]+/\1$V/" .claude-plugin/plugin.json .claude-plugin/marketplace.json .codex-plugin/plugin.json
sed -i.bak -E "s/(const Version = \")[0-9]+\.[0-9]+\.[0-9]+/\1$V/" internal/cli/cli.go
sed -i.bak -E "s/^## \[[0-9.]+\] - Unreleased/## [$V] - $(date +%Y-%m-%d)/" CHANGELOG.md
find . -name '*.bak' -delete

make sums
make release-check

git add -A
git commit -m "chore(release): v$V"
git tag -a "v$V" -m "assistantengineer v$V"
echo "Created tag v$V. Review it, then: git push && git push origin v$V"
