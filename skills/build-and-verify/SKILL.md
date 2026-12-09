---
name: build-and-verify
description: How to build the product from the approved documents, prove each requirement with tests, explain failures in plain words, show the board and the security report, and decide when the product is finished. Use after all four documents are approved and the user asks to build.
---

# Build and verify

Only start when `status` shows `phase: "build"` (all four documents approved). If not, go back to the phase that is open.

## Building

1. Read the four documents. They are your complete context: decisions, assumptions, priorities. If something needed is missing, ask the user (plain words) instead of guessing.
2. Build in the user's project folder with the technology chosen in the SyRS. Work in small steps, most important (*Must*) first.
3. For **each `SwR-` requirement** write automated tests from its Given/When/Then criteria, **before or with** the code. Use the language's normal test tool. One test may cover several requirements; every requirement needs at least one passing test.
4. Run the tests. Keep going until they pass or you are blocked.

## Recording results

Write the results as JSON and record them:

```json
{"tests": [
  {"id": "T-01", "name": "A visitor can pay for a candle", "covers": ["SwR-01"], "status": "pass"},
  {"id": "T-02", "name": "A paid order shows up in the owner's list", "covers": ["SwR-02"], "status": "fail",
   "explain": "After paying, the order does not appear in the owner's list yet."}
]}
```

`sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" results record --file results.json`

- `status`: `pass`, `fail` or `pending`.
- A failing test **must** have `explain`: what is happening, in plain words, no jargon, in the user's language.
- `covers` must name existing `SwR-` (or higher) ids. Re-record after every test run.

## The product is not finished while a test fails

- Never say "done" while any test fails or any requirement has no passing test. `done` refuses in that case.
- When a test fails, tell the user in plain words: what is happening, that the product is **not finished yet**, and what you will do next. Use a diagram or image when it makes it clearer (`diagrams`). Then fix and re-run. Do not hide failures, delete tests to make them pass, or weaken criteria without telling the user.
- If a requirement turns out to be wrong, go back to the documents with the user; do not silently drift.

## Security and privacy report

1. Run `security scan`. It looks for passwords/keys written in code (reports file and line, **never the value**), `.env` hygiene, unencrypted addresses, tests, and it lists what it cannot check as **pending**.
2. Read the code for the risks that need judgement (`access-control`, `input-checks`, `error-messages`, `logs-no-secrets`, `personal-data-handling`, `backups`) and record honestly: `security attest --id <risk> --status covered|pending|issue --note "what I looked at"`. If you did not look, leave it pending. Anything you could not review stays **pending**, never covered.
3. Fix `issue` items that you can; tell the user about the rest. If a key was found in code: move it to the environment, tell the user to treat it as exposed and replace it. Never print its value.
4. Translate the item titles and notes into the user's language with `i18n set` when the report will be shown.

## Finishing

1. `done` succeeds only when the four documents are approved and all tests pass.
2. Then **ask**: "Do you want to see the results?" If yes:
   - interface mode: `show board` (and `show security`) in the background; the page opens a traffic-light board (each thing they asked for → its test and status: works / does not work / not checked) and the plain-language security report;
   - chat mode: `board --text` and `security scan --text`.
3. Also **run the product** and show them it working when that makes sense (open the page, run the command), and say what to try.
4. Offer the document package (`export all --format docx`) for whoever reviews their product.
