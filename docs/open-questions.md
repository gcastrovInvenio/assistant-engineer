# Open questions and known gaps

Things that are not decided or not verified. Remove an item when it is resolved and say how in the changelog.

## Needs the maintainer

1. **Security contact.** `SECURITY.md` asks for a private advisory on the repository or a message to the maintainer, without an address. Add the preferred channel.
2. **Name check.** `assistantengineer` was chosen to avoid any standard's name (R-07). Confirm that it is free as a marketplace name.
3. **BRS, SyRS and SRS.** Only the StRS v0.2 was written by the author. The SyRS and the SRS in `docs/requirements/` were derived from it for this repository and there is no BRS for the plugin itself. Review them, especially the numbers (speed limits, timeouts, question budgets) that came from the StRS and the design document versus those chosen during derivation (see the "Decisions" section of the SyRS).

## Not verified

4. **Windows.** `launcher/ae.cmd` has never been run.
5. **macOS.** Not tested at all: the maintainer has no macOS machine and CI runs on Linux only. A trial run of CI on macOS failed in the `cli` and `ui` test binaries with `dyld: missing LC_UUID load command` (the linker of that runner image, with cgo on); it was not investigated. The launcher builds with `CGO_ENABLED=0`, which most likely avoids it, but that is unconfirmed.
6. **Word and LibreOffice.** DOCX and ODT well-formedness is tested; opening them in the real applications is not.
7. **The agent following the skills.** Cannot be unit tested. A manual walk-through with Claude Code on a small idea (candle shop, clinic, school) should be recorded as a release check.
8. **`claude plugin validate`** passes locally where the CLI exists; CI does not install the CLI.

## Design choices that may change

9. **Languages of the pending-marker list.** English, Spanish, French and German phrases (and a Portuguese "a definir") are recognised. Other languages rely on the judgement items of the checklists.
10. **Diagram fonts.** The built-in bitmap font draws Latin letters with accents only. Other scripts are reported, not drawn.
11. **Hosts other than Claude Code.** A wrapper is not written; see [platforms.md](platforms.md).
12. **Signing.** Releases are fingerprinted (`SHA256SUMS`) but not cryptographically signed. Add signed tags when the maintainer has a key.
