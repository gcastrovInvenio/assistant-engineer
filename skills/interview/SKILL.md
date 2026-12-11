---
name: interview
description: How to run the BRS and StRS question rounds: question budget, question types, assumptions, delegation, reference products ("like X"), and the JSON format of a batch. Use when preparing questions for the user.
user-invocable: false
---

# Interviewing for the BRS and the StRS

Only these two phases interview the user. SyRS and SRS are generated (see `derive-specs`). Read `plain-language` first.

## Budget

| Project size | Questions per phase |
| --- | --- |
| small | 7 |
| medium | 10 |
| large | 15 to 20 at most |

- The language, the project name and the one-sentence idea are **setup**, not questions. The six sizing questions (ids starting with `size-`) are free too.
- Until the size is confirmed the helper accepts only the sizing questions (`size-months`, `size-users`, `size-architecture`, `size-sensitive-data`, `size-legal`, `size-manual-labor`). Interview questions come after `confirm size`.
- When the budget is reached and doubts remain, **do not ask more**: write them as assumptions (`type: "assumption"` items are free) and put each to the user in the chat ("Is this right?") before the document is written. The phase is never blocked by this.
- **One round per document.** Think of every question and assumption of the document first, queue them together, ask them all as one form (see the `assistantengineer` skill), and never ask again what has an answer (`answer list`).
- Ask only what is **crucial for the architecture** or cannot be guessed. Everything else is an assumption.
- Check `status` → `questions` for what remains.

## Sizing questions (open the BRS)

Ask them early, in plain words, as easy choices. They feed `classify`:

1. How long do you expect this to take? (months; a rough range is fine) → `--months`
2. How many people will use it? (just me / a few dozen / hundreds / more than 1000) → `--signals users-over-1000`
3. Where will it live? Does it need a dedicated server, real-time data, outside services that need special approval, or cloud services? → `--signals complex-architecture --architecture-reasons ...`
4. Will it keep personal or sensitive data (names, emails, health, payments)? → `--signals sensitive-data`
5. Does it involve legal steps (contracts, permits, regulated rules)? → `--signals legal-processes`
6. Does it need people doing manual work (deliveries, support desks, moderation)? → `--signals manual-labor`

The rules: **large** if it lasts 6 months or more, or meets 3 or more signals; **medium** if it lasts more than 3 and less than 6 months (and under 3 signals); **small** if 3 months or less and under 3 signals. Always explain the result and the reasons, and let the user confirm or correct it.

If sensitive data is involved: warn the user, recommend importing the data-protection document that applies in their country, and never write law text yourself.

## What each phase must learn

- **BRS** (why the project exists): the problem and who has it, the goal, success measures (observable, with a number), scope in and out, who benefits or is affected, constraints and risks, reference products.
- **StRS** (what the people involved need): stakeholders and what matters to each, the target user's profile, the main scenario, needs (not solutions), constraints, validation criteria for the riskiest needs.

## Question types (always answerable without writing much)

| type | use for | needs |
| --- | --- | --- |
| `single` | choose one | `options` (2 or more) |
| `multi` | tick all that apply | `options` |
| `scale` | how much / how important (default 1–5) | optional `min`, `max`, `lowLabel`, `highLabel` |
| `points` | split a fixed number of points between options (priorities) | `options`, `points` (default 10) |
| `short` | a few words (300 characters at most) | optional `required` |
| `assumption` | a statement the user approves or corrects | `text` is the statement |

Add `why` and `analogy` when the question has a technical term (and set `technical: true`). Add a `diagram` (diagram text, see `diagrams`) when a picture explains faster.

## Batch format

```json
{
  "phase": "brs",
  "title": "Why this project exists",
  "questions": [
    {"id": "brs-duration", "text": "How long do you expect this to take?", "type": "single",
     "options": [{"value": "le3", "label": "3 months or less"}, {"value": "3to6", "label": "Between 3 and 6 months"}, {"value": "ge6", "label": "6 months or more"}]},
    {"id": "brs-assume-1", "type": "assumption", "text": "Visitors can browse without creating an account."}
  ]
}
```

- Ids are unique across the whole project; use a phase prefix.
- Write `text`, `label`, `why`, `analogy` in the **user's language**.
- Ask as a form in the chat: `queue --file batch.json`, then present the unanswered questions (`next`) in calls of up to four and record each reply with `answer set`.
- Free-text replies go through `formal-restatement` before you interpret them.

## Delegation

The user can answer "you decide for me" on any question. You then choose a sensible value and record it with `answer set --id <id> --value <json> --delegated`, and tell the user what you chose. It appears in the document as an assumption the user can correct. The gate fails while a delegation has no value.

## Reference products ("like X")

When the user says a function should work "like X":

1. **Ask permission** before looking anything up: "Do you want me to look up how X does this on the web? Only the name of X will be searched, nothing about you or your project." Wait for a yes.
2. If yes, look only for how the feature works. If no, ask the user to describe it and write it down as they say.
3. Add a section to the document: **how it works in X**, **what is adapted** to this project, **what is discarded**. Mark what came from outside. Copy no text from third parties; describe in your own words.

## After the answers

Write the document in the user's language from `template brs|strs`. Put every assumption in it. Use `requirements-quality` to check it.
