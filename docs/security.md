# Security and privacy

The short version for users is in [SECURITY.md](../SECURITY.md). This page is the technical one.

## Assets and who could harm them

| Asset | Threat | Control |
|---|---|---|
| The user's project files and answers | Another program or a web page on the same computer reaches them through the plugin | The plugin opens no port and serves no page; it only reads and writes files in the project folder |
| The user's computer | Code in the plugin downloads or runs something | Source only, standard library only, no outgoing connections, scanned by `internal/audit` on every test run |
| The user's trust | A changed copy of the plugin | `SHA256SUMS` published with each release, compared by `verify` |
| Secrets in the user's code | The security report leaks them | Reported by file, line and kind, never by value |
| The user's decisions | The agent approves a phase on its own | Approval needs the phase to be awaiting approval, a passing re-check and the user's own quote |

## No network, by construction and by test

`internal/audit` parses the Go source and reports any use of `net/http` clients, `net.Dial`, `os/exec` (the helper starts no program at all; the launcher compiles it), and any listener at all. `TestShippedSourceMakesNoOutgoingConnections` runs it on the real source, so a change that adds a connection fails the tests and CI.

The helper starts no program. `transparency` lists what the launcher uses (the Go compiler).

## What is written and read

`transparency` prints the list. In short: `.assistantengineer/` and `requirements/` in the project, and the compiled helper in the cache folder. It reads only inside the project folder, and the security scan skips `.git`, `node_modules`, `vendor` and binary files.

## Secrets

The scan looks for well-known token formats, private key headers and assignments of long random-looking values to names such as `password`, `secret`, `token` and `api_key`. It ignores placeholders (`changeme`, `your-...`, `xxx`) and values read from the environment. An environment file that is not listed in `.gitignore` is reported. Findings carry `file`, `line` and `kind`. Anything that cannot be checked automatically (dependency vulnerabilities, access control, backups, personal data handling) is **pending** until the agent attests it with a note.

## Limits that must be said aloud

- The plugin cannot see or restrict what the coding agent sends to its model provider.
- The scan is a helper, not an audit of the product built with it.
- The fingerprints prove that files match the release; they do not prove the release is trustworthy.
- Go itself and the operating system are trusted.

## Reporting a vulnerability

See [SECURITY.md](../SECURITY.md).
