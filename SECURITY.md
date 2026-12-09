# Security statement

*In plain words. The longer, technical version is in [docs/security.md](docs/security.md).*

## What the plugin does

- It writes files **only inside the folder of your project** (`.assistantengineer/` and `requirements/`) and a compiled copy of its helper in your cache folder. `/assistantengineer:transparency` lists them before you start.
- It reads **only files inside your project folder**. The security report reads your source to look for secrets; it reports the file and the line, **never the secret itself**.
- It **never connects to any server**. There is no code in it that can. While you answer questions in the browser, its helper listens on `127.0.0.1` (your own computer only) on a random port, and rejects every request that does not carry a one-time code.
- It ships **no compiled programs**. Everything is readable source. The helper is compiled on your computer, the first time you use it, with the Go toolchain, offline.

## Which files it writes

Only inside your project folder: `.assistantengineer/` (your progress, a backup of it, the answers you gave, the security notes and the helper program built on your computer) and `requirements/` (the four documents, the diagrams, the exports and the list of tests). Nothing is written anywhere else. The `transparency` command lists this exactly.

## What it cannot control

Your coding agent (Claude Code or another) sends your conversation to its own model provider. This plugin cannot see or limit that. If that matters for your project, check your agent's settings and policies.

## Check it yourself

```
/assistantengineer:verify
```

It scans the source for network calls, looks for hidden compiled programs and compares every file with the fingerprints (`SHA256SUMS`) published with the release. You can also run the same checks from a terminal: `make audit`.

## Reporting a problem

Please open a private security advisory on the repository, or write to the maintainer. Include the version (`/assistantengineer:status` or `version`) and what you saw. Do not include real passwords or personal data.

## Supported versions

Only the latest release receives fixes while the project is below 1.0.
