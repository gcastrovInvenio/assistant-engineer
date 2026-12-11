# Platforms

## Agent hosts

| Host | State |
|---|---|
| Claude Code | Supported in version 0.1. Plugin with skills, commands and a session-start hook |
| OpenCode | Planned. Needs a thin wrapper that exposes the same skills and runs `sh launcher/ae` (see [ADR 0002](adr/0002-skills-plus-host-independent-helper.md)) |
| Codex | Packaged in 0.2 from the same source ([ADR 0016](adr/0016-codex-packaging.md)), written from its public documentation. **Not tried in an installed Codex yet** |

## Operating systems

| System | Launcher | State |
|---|---|---|
| Linux | `launcher/ae` | Developed and tested here |
| macOS | `launcher/ae` | **Not tested.** The code is portable and the launcher is plain POSIX `sh`, but neither CI nor the author has run it on macOS (see [open-questions.md](open-questions.md)) |
| Windows | `launcher/ae.cmd` | Written, **not run on Windows yet**. Needs the same Go 1.22+ and the same rules |

The helper compiles on Linux, macOS and Windows with the standard library only. ## Requirements on the user's computer

- Go 1.22 or newer (checked by the launcher; exit 10 with a JSON message when missing or older).
- A POSIX `sh` (Linux, macOS) or `cmd.exe` (Windows).
- Write access to the project folder and to the cache folder.

## Word processors

DOCX and ODT are written by the plugin itself. They are checked for well-formed structure; they were not opened in Word, LibreOffice or Google Docs by the author. If a file does not open, use the Markdown export and report it.

## Codex

| What | Claude Code | Codex |
|---|---|---|
| Package files | `.claude-plugin/` | `.codex-plugin/plugin.json` and the catalogue `.agents/plugins/marketplace.json` |
| Install | `/plugin marketplace add gcastrovInvenio/assistant-engineer`, then `/plugin install` | `codex plugin marketplace add gcastrovInvenio/assistant-engineer`, then `/plugins` inside `codex` |
| Start | command `/assistantengineer:start` | no plugin commands: invoke the skill, for example `$assistantengineer` followed by the idea |
| Plugin folder in the skills | `${CLAUDE_PLUGIN_ROOT}` | the folder two levels above the skill's `SKILL.md` (Codex defines `PLUGIN_ROOT` only for hooks) |
| Questions as a form | `AskUserQuestion` | the host's option tool if it has one; otherwise a numbered list |
| Session-start hook | `hooks/hooks.json` | `hooks/codex-hooks.json`; the user must approve it in `/hooks`. Optional: resuming works without it |
| Sandbox | asks for permission per command | by default writes only inside the workspace, no network: the launcher keeps every build file inside `.assistantengineer/bin/` |

Nothing in this table was run in a Codex installation: it follows Codex's published documentation. Things to confirm the first time someone has Codex: that the catalogue entry with `"path": "./"` is accepted, that the model sees the path of the skill (so it can work out `<root>`), what the option tool is called, and whether the plugin's hook loads in the command-line version. Codex's documentation says plugins that bundle hooks are not eligible for its public directory; to publish there, remove `hooks` from `.codex-plugin/plugin.json`.
