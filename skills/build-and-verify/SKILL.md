---
name: build-and-verify
description: How to build the product from the approved documents, prove each requirement with tests, explain failures in plain words, show the board and the security report, and decide when the product is finished. Use after all four documents are approved and the user asks to build, or writes /goal (or the equivalent sentence) to carry out the project.
user-invocable: false
---

# Build and verify

`<root>` is the plugin folder defined in the `assistantengineer` skill (two levels above its `SKILL.md`; `${CLAUDE_PLUGIN_ROOT}` in Claude Code).

Only start when `status` shows `phase: "build"` (all four documents approved). If not, say **once**, in one sentence, which document still needs the user's approval, ask for it with a form question (summary in the chat, then approve / I want changes) and go back to that phase. Build inside the project folder (`projectDir`) and pass `--dir <projectDir>` to every helper command.

## Building

1. Read the four documents. They are your complete context: decisions, assumptions, priorities. If something needed is missing, ask the user (plain words) instead of guessing.
2. Build in the user's project folder with the technology chosen in the SyRS. Work in small steps, most important (*Must*) first.
3. For **each `SwR-` requirement** write automated tests from its Given/When/Then criteria, **before or with** the code. Use the language's normal test tool. One test may cover several requirements; every requirement needs at least one passing test.
4. Run the tests. Keep going until they pass or you are blocked.

## Recording results

Start the build with `build` (it returns the one context you need: requirements, decisions, assumptions and priorities).

List the tests once in `requirements/tests.json` (each one with the `SwR-` it covers); the software refuses to approve the SRS while a requirement has no test:

```json
{"tests": [
  {"id": "T-01", "name": "A visitor can pay for a candle", "covers": ["SwR-001"]},
  {"id": "T-02", "name": "A paid order shows up in the owner's list", "covers": ["SwR-002"]}
]}
```

After each test run record every result, one by one:

`sh "<root>/launcher/ae" board record --test T-02 --result fail --plain "After paying, the order does not appear in the owner's list yet."`

- `--result`: `pass` or `fail`; a test without a result is `pending`.
- A failing test **must** have `--plain`: what is happening, in plain words, no jargon, in the user's language.
- `covers` must name existing `SwR-` ids. Record again after every test run.

## Code quality (linting)

Before the build, propose linting to the user as a decision with an analogy ("like a spell checker for code") and record it: `decision add --topic lint ...` (`--chosen none` records a refusal; never skip it silently). If accepted, configure a linter that meets these properties and run it before calling the build good: finishes in 60 seconds or less with a warm cache, installs in seconds, needs no network once installed, can check only new changes in pull requests, has a short default rule set where each rule can be justified in one sentence, reports file and line in plain words, has a pinned version, and has a free licence with active maintenance. Do not hard-code a tool: check these properties for the language of the project. `template ci` gives a minimal workflow (cache slot, cancelling concurrency, lint in parallel with tests). `done` refuses while there is neither a linter configuration nor a recorded refusal.

## The product is not finished while a test fails

- Never say "done" while any test fails or any requirement has no passing test. `done` refuses in that case.
- When a test fails, tell the user in plain words: what is happening, that the product is **not finished yet**, and what you will do next. Use a diagram or image when it makes it clearer (`diagrams`). Then fix and re-run. Do not hide failures, delete tests to make them pass, or weaken criteria without telling the user.
- If a requirement turns out to be wrong, go back to the documents with the user; do not silently drift.

## Security and privacy report

1. Run `report`. It looks for passwords/keys written in code (reports file and line, **never the value**), `.env` hygiene, unencrypted addresses, tests, and it lists what it cannot check as **pending**.
2. Read the code for the risks that need judgement (`access-control`, `input-checks`, `error-messages`, `logs-no-secrets`, `personal-data-handling`, `backups`) and record honestly: `report attest --id <risk> --status covered|pending|issue --note "what I looked at"`. If you did not look, leave it pending. Anything you could not review stays **pending**, never covered.
3. Fix `issue` items that you can; tell the user about the rest. If a key was found in code: move it to the environment, tell the user to treat it as exposed and replace it. Never print its value.
4. Explain the report to the user in their language and in plain words.

## Finishing

1. `done` succeeds only when the four documents are approved and all tests pass.
2. Then **ask** with a form question: "Do you want to see the results?" Record their answer with `results accept --quote "<their words>"`; `board --text` and `report --text` refuse to run before that. If yes, run both and explain them in the chat: the traffic-light board (each thing they asked for → its test and status: works / does not work / not checked) and the plain-language security report.
3. Also **run the product** and show them it working when that makes sense (open the page, run the command), and say what to try.
4. Write the project README with `readme [--run "<how you verified it runs>"] [--license NAME]`. It uses only the approved documents and passing tests, never overwrites an existing README (ask the user first, then `--overwrite`), and leaves a placeholder for anything not confirmed: ask the user and run it again. Translate its fixed headings if the language is not English or Spanish.
5. Offer the document package (`export all --format docx`) for whoever reviews their product.
