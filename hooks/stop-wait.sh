#!/bin/sh
# Runs when the agent ends its turn (Claude Code or Codex). If the user has a
# question page open, it waits here until they send the answers and then asks
# the agent to read them. It stays silent in every other folder, never builds
# anything and never closes the page.
found=0
for f in .assistantengineer/questions.json */.assistantengineer/questions.json; do
  [ -f "$f" ] && found=1
done
[ "$found" = 1 ] || exit 0
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/.." 2>/dev/null && pwd) || exit 0
[ -f "$ROOT/launcher/ae" ] || exit 0
sh "$ROOT/launcher/ae" hook stop 2>/dev/null || true
