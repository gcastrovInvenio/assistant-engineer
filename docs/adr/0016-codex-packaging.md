# ADR 0016: One repository, two packaging layers (Claude Code and Codex)

- Status: Accepted
- Date: 2026-12-12
- Related requirements: SyR-002, SyR-083, SyR-084, SyR-085

## Context

Codex became a target host (StR-01). Its plugins bundle skills, hooks and MCP servers, but no slash commands. Its sandbox lets a command write only inside the workspace and temporary folders, with no network by default. These facts come from the public Codex documentation: the plugin was **not** tried in an installed Codex, so every Codex-specific choice below is unverified until someone does.

## Decision

- One repository and one copy of `skills/`, `launcher/`, `checklists/`, `templates/` and the Go helper. Only packaging files differ: `.claude-plugin/` for Claude Code, `.codex-plugin/plugin.json` and `.agents/plugins/marketplace.json` for Codex. The core does not change (ADR 0002).
- The Codex manifest uses the `.codex-plugin/plugin.json` location, which Codex still reads as a compatibility fallback next to the newer root `plugin.json`. It declares no MCP server, no app and no host.
- There is no second entry point. In Claude Code the user types `/assistantengineer:start`; in Codex the user invokes the `assistantengineer` skill (for example with `$assistantengineer` and the idea in the same message). Both start with the same "Start or resume" steps.
- Skills do not rely on a host variable. `<root>` is the folder two levels above the skill's own `SKILL.md`; `${CLAUDE_PLUGIN_ROOT}` is named only as the equivalent in Claude Code. The session-start note also prints the launcher path as a second source.
- Questions use the host's option tool when there is one and a numbered list otherwise; the skill names Claude Code's tool and says to use the equivalent elsewhere.
- The launcher keeps everything Go writes while compiling (build cache, temporary files, module folder, usage counters) in a scratch folder under `.assistantengineer/bin/`, removed after the build, so the first build does not write to the user's home folder, which Codex's default sandbox would refuse or ask about.
- The session-start hook for Codex lives in its own file, `hooks/codex-hooks.json`, referenced from the Codex manifest and using `${PLUGIN_ROOT}`. The shell script finds the launcher from its own location. The hook is optional: resuming works without it, because the skill starts with `status`.

## Consequences

- Codex users must trust the hook in `/hooks`. Codex's documentation says plugins that bundle hooks are not eligible for its public directory: publishing there means removing `hooks` from the Codex manifest.
- Skill names such as `interview` or `diagrams` are generic. If Codex does not scope skills by plugin, they could collide with the user's own; renaming them would also change the Claude Code guidance.
- The catalogue entry uses `"path": "./"` (the repository root is the plugin), as in the Claude Code catalogue. If Codex refuses that, the fix is to point the entry to a sub-folder or a `git-subdir` source.
- Four tests keep the two layers in step (versions, no network, neutral guidance, launcher writes, hook file).
