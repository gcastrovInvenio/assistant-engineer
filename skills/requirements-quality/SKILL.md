---
name: requirements-quality
description: The quality criteria for requirements and how to run a phase checklist (gate): the eight characteristics of a good requirement, verification versus validation, Given/When/Then criteria, pending markers and traceability. Use before closing any phase and whenever you write or review a requirement.
---

# Requirement quality and phase gates

## Format of a requirement

Every requirement is a bullet that starts with a bold identifier. Keep these tokens in English in every language:

```
- **SwR-012** (Must) The software shall <one capability>.
  - Trace: SyR-003
  - Acceptance:
    - Given <situation>, when <action>, then <observable result>.
```

| Document | Prefix | `Trace:` points to |
| --- | --- | --- |
| BRS | `BR-` | (nothing: it is the root) |
| StRS | `StR-` | a `BR-` |
| SyRS | `SyR-` | a `StR-` |
| SRS | `SwR-` | a `SyR-` |

Priority in parentheses: *Must* (no version 1 without it) or *Should* (important, can wait), in the user's language. A requirement may trace to more than one parent. Every requirement of a level must be covered by at least one requirement of the next level once that document exists. Run `trace --check` to see gaps.

## The eight characteristics

Judge each requirement against these. They are your attestation material.

1. **Necessary** – remove it and a real need is left unmet.
2. **Unambiguous** – only one reading is possible; no "fast", "easy", "etc.", "and/or", "if possible".
3. **Complete** – it stands alone; nothing needed is in a note elsewhere.
4. **Singular** – it states one capability (split sentences that hide "and").
5. **Feasible** – it can be met with the available time, money and technology.
6. **Verifiable** – a test or an observation can show it was met; numbers and units are written.
7. **Correct** – it faithfully reflects what the person actually needs.
8. **Conforming** – it follows the template and the format above.

Also check across the document: **consistent** (no contradictions, same word = same meaning), **traceable** (to a higher need), and **no solution disguised as a need** in the BRS and StRS.

## Verification versus validation

- **Verification:** are the requirements well written? You and `lint` do this.
- **Validation:** do they describe what the user really needs? Only the user can say. Show them the document in plain words and ask. Never skip it.

## Pending markers

"To be defined", "por resolver", TBD, `???` and similar are tolerated while drafting only. The gate **fails** while any is left. Resolve it by asking, or turn it into an explicit, user-approved assumption. If the user's language has expressions the helper does not know, register them: `set pending-marker "<expression>"`.

## Acceptance criteria

Every SRS requirement has Given / When / Then criteria, each checkable by an automated test or an observable result. Cover the happy path and at least one failure path. Never write "works correctly".

## Running a gate

1. `lint <phase>` (or `gate check <phase>`) shows mechanical problems: missing priority, missing trace, unknown target, missing acceptance, pending markers, template fields never filled, duplicate ids, vague words (warnings).
2. `gate list <phase>` shows the checklist. Items of kind `auto` are computed. Items of kind `agent` need **your honest judgement**: read the document, then `gate attest <phase> <item> pass --note "what I checked"` or `fail`. A pass without a note is refused. Do not attest what you did not check.
3. Anything failing → ask targeted follow-up questions (budget!) or make an assumption → revise → check again. The next phase stays locked.
4. All green → `gate request <phase>` → the user reviews and approves → `gate approve <phase> --quote "<their words>"`.

If you change a document after attesting, re-run the check; a new attestation after a request cancels the pending approval.

## Architecture topics (SyRS and SRS)

The checklists cover: security, privacy, performance, database/data design, real-time or asynchronous behaviour, and the kind of API. Personal data triggers extra items: collection, purpose, retention, access control, deletion.
