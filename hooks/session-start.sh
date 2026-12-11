#!/bin/sh
# Runs when an agent session starts (Claude Code or Codex). If this folder has
# an assistantengineer project in progress, it reminds the agent so the user
# can resume. It stays silent in every other folder and never builds anything.
# The project may be here or in a folder just below (each project has its own).
# The plugin folder comes from this script's own location, so no variable of
# the host is needed.
found=0
for f in .assistantengineer/state.json */.assistantengineer/state.json; do
  [ -f "$f" ] && found=1
done
[ "$found" = 1 ] || exit 0
ROOT=$(CDPATH='' cd -- "$(dirname -- "$0")/.." 2>/dev/null && pwd) || exit 0
[ -f "$ROOT/launcher/ae" ] || exit 0
sh "$ROOT/launcher/ae" hook session-start 2>/dev/null || true
