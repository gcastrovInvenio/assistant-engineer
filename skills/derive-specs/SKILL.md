---
name: derive-specs
description: How to generate the SyRS and the SRS from the approved BRS and StRS without interviewing the user again, asking only when a decision is truly missing, and ending with the user's review and approval. Use after the StRS is approved.
---

# Generating the SyRS and the SRS

Both documents come from the approved BRS and StRS. **Do not run another interview.** The user's time is the scarcest resource.

## Method

1. Read `requirements/BRS.md` and `requirements/StRS.md` completely, plus `status` for the size and the answers (`status`).
2. Run `generate syrs` (or `generate srs`): it returns the template and the approved requirements of the level above, and no questions. It refuses until the previous phase is approved.
3. **SyRS** (the whole system): for each `StR-` write one or more `SyR-` requirements that say what the system must do and how well. Cover, as the checklist demands: functions, performance and capacity (with numbers), security, privacy and personal data, data (storage, copies, change over time), real-time versus asynchronous behaviour, interfaces and integrations (kind of API and who uses it). Decide sensible defaults yourself and record each as a decision (table "Decisions") with its reason. Every `SyR-` has `Trace:` to a `StR-`.
4. **SRS** (the software): for each `SyR-` write `SwR-` requirements, one capability each, with `Acceptance:` in Given/When/Then (happy path and at least one failure path). Add a glossary, data and interfaces, a test plan (every `SwR-` has at least one test) and a "context for the building agent" section.
5. Add diagrams that explain the flow and why each part matters, for a non-developer (see `diagrams`).
6. `lint`, `trace --check`, `check`, attest honestly, fix, repeat.

## When a decision is missing

Ask only if you cannot choose a reasonable default **and** the choice changes what the user gets (cost, privacy, who can do what, how fast). Then:

- Explain the situation in two or three short sentences with an analogy from their project (see `plain-language`).
- Offer **options described by their results**, not by technical names: "Everyone sees the same list immediately (needs the shop to be online all the time), or each person sees their own copy that updates a few minutes later (works with a bad connection)."
- Put the choice to the user in the chat as an easy pick; the interview budget does not apply, so keep it to one to three questions.
- Record every decision, including the defaults you chose yourself, with `decision add --description ... --options '[{"name":"..","outcome":".."}]' --chosen NAME --reason ...`; each option needs its outcome in plain words. They also go into the document.

## Sensitive data

If `signals.sensitiveData` is true: the SyRS must contain privacy requirements (what is collected, why, retention, who can access, deletion) and security controls; the SRS must turn them into testable requirements. Remind the user to import their country's data-protection document; do not write law yourself.

## Reference products

Carry the sections "how it works in X / adapted / discarded" down into the SyRS and SRS as concrete requirements.

## End of the phase

After both gates pass, ask the user in plain words:

> "Both documents are ready. Did you review them, and do you want to approve them, or ask for changes?"

Offer to export them first (`export syrs --format docx`, `export srs --format docx`) or to show a short summary. Only their explicit yes allows `approve`. Approve `syrs` and then `srs` (each needs its own quote). If they ask for changes, revise, re-run the gates and ask again.
