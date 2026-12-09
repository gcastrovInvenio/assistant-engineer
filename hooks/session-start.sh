#!/bin/sh
# Runs when a Claude Code session starts. If this folder has an
# assistantengineer project in progress, it reminds the agent so the user can
# resume. It stays silent in every other folder and never builds anything.
[ -f ".assistantengineer/state.json" ] || exit 0
[ -n "${CLAUDE_PLUGIN_ROOT:-}" ] || exit 0
sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" hook session-start 2>/dev/null || true
