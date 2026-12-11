#!/bin/sh
# Runs when a Claude Code session starts. If this folder has an
# assistantengineer project in progress, it reminds the agent so the user can
# resume. It stays silent in every other folder and never builds anything.
# The project may be here or in a folder just below (each project has its own).
found=0
for f in .assistantengineer/state.json */.assistantengineer/state.json; do
  [ -f "$f" ] && found=1
done
[ "$found" = 1 ] || exit 0
[ -n "${CLAUDE_PLUGIN_ROOT:-}" ] || exit 0
sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" hook session-start 2>/dev/null || true
