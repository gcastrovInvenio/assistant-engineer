# Platforms

## Agent hosts

| Host | State |
|---|---|
| Claude Code | Supported in version 0.1. Plugin with skills, commands and a session-start hook |
| OpenCode | Planned. Needs a thin wrapper that exposes the same skills and runs `sh launcher/ae` (see [ADR 0002](adr/0002-skills-plus-host-independent-helper.md)) |
| Codex | Later |

## Operating systems

| System | Launcher | State |
|---|---|---|
| Linux | `launcher/ae` | Developed and tested here |
| macOS | `launcher/ae` | **Not tested.** The code is portable and the launcher is plain POSIX `sh`, but neither CI nor the author has run it on macOS (see [open-questions.md](open-questions.md)) |
| Windows | `launcher/ae.cmd` | Written, **not run on Windows yet**. Needs the same Go 1.22+ and the same rules |

The helper compiles on Linux, macOS and Windows with the standard library only. Opening the browser uses `xdg-open`, `open` or `rundll32`; when none is available `doctor` says so and the link is shown for the user to open or they answer in the chat.

## Requirements on the user's computer

- Go 1.22 or newer (checked by the launcher; exit 10 with a JSON message when missing or older).
- A POSIX `sh` (Linux, macOS) or `cmd.exe` (Windows).
- Write access to the project folder and to the cache folder.
- A browser for the interface; otherwise the chat works.

## Word processors

DOCX and ODT are written by the plugin itself. They are checked for well-formed structure; they were not opened in Word, LibreOffice or Google Docs by the author. If a file does not open, use the Markdown export and report it.
