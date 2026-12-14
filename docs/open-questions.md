# Open questions and known gaps

Things that are not decided or not verified. Remove an item when it is resolved and say how in the changelog.

## Needs the maintainer

1. **Security contact.** `SECURITY.md` asks for a private advisory on the repository or a message to the maintainer, without an address. Add the preferred channel.
2. **Name check.** `assistantengineer` was chosen to avoid any standard's name (R-07). Confirm that it is free as a marketplace name.
3. **BRS.** The author wrote the StRS, SyRS and SRS (77 software requirements); there is no BRS for the plugin itself. Their numbers (timeouts, limits, speed) are implemented as written. The test list `docs/requirements/tests.json` is derived from `docs/testing.md`.

## Not verified

4. **Windows.** `launcher/ae.cmd` has never been run.
5. **macOS.** Not tested at all: the maintainer has no macOS machine and CI runs on Linux only. A trial run of CI on macOS failed in the `cli` and `ui` test binaries with `dyld: missing LC_UUID load command` (the linker of that runner image, with cgo on); it was not investigated. The launcher builds with `CGO_ENABLED=0`, which most likely avoids it, but that is unconfirmed.
6. **Word and LibreOffice.** DOCX and ODT well-formedness is tested; opening them in the real applications is not.
7. **The agent following the skills.** Cannot be unit tested. A manual walk-through with Claude Code on a small idea (candle shop, clinic, school) should be recorded as a release check.
8. **`claude plugin validate`** passes locally where the CLI exists; CI does not install the CLI.

## Design choices that may change

9. **Languages of the pending-marker list.** English, Spanish, French and German phrases (and a Portuguese "a definir") are recognised. Other languages rely on the judgement items of the checklists.
10. **Diagram fonts.** The built-in bitmap font draws Latin letters with accents only. Other scripts are reported, not drawn.
11. **Hosts other than Claude Code.** Codex is packaged from its documentation but untried ([ADR 0016](adr/0016-codex-packaging.md), [platforms.md](platforms.md)); OpenCode and Antigravity are not written. The manual walk-through of item 7 should be repeated in Codex.
12. **Signing.** Releases are fingerprinted (`SHA256SUMS`) but not cryptographically signed. Add signed tags when the maintainer has a key.
6. **Question page in Codex and on other systems.** The Codex Stop hook, the integrated browser, a local port inside the Codex sandbox, the detached page process on Windows and macOS, and the Claude Code channel were written from documentation and never run on those systems (see `docs/platforms.md`). The plan to review them is in the author's report folder.
