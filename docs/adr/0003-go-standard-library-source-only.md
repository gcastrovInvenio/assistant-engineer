# ADR 0003: Go with the standard library only, shipped as source

- Status: Accepted
- Date: 2026-12-09
- Related requirements: SyR-23, SyR-24, SyR-25, SyR-31

## Context

The user must be able to read and trust what runs on their computer (StR-17, StR-18). Compiled programs cannot be read, and third-party packages enlarge what must be trusted and need downloads.

## Decision

Write the helper in Go using only its standard library. Ship **source code only**. The launcher `launcher/ae` compiles it on the user's machine the first time, with `GOPROXY=off` and `GOTOOLCHAIN=local`, into a cache folder outside the plugin keyed by a hash of the sources. If Go is missing or older than 1.22 the launcher prints a JSON message and exits with 10; the agent explains it in plain words and asks permission before anything is installed.

## Consequences

No downloads, no binary to distrust, reproducible from the source. The first run takes a few seconds and needs Go; that requirement is reported by `doctor` and in the README. Windows uses `launcher/ae.cmd` with the same rules.
