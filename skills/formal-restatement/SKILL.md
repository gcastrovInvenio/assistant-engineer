---
name: formal-restatement
description: Use whenever the user writes free text (the idea, an "Other" answer, a change request) that contains fillers, slang or regional idioms, before you interpret or record it. Restates it formally and confirms with "Did I understand correctly?" until the user wants no more changes.
user-invocable: false
---

# Restate informal writing formally, then confirm

People write the way they talk: fillers ("pues", "o sea", "you know"), local idioms, half sentences. Taken literally, those words lead to wrong requirements. So you always say back what you understood, formally, and let the user correct it.

## Steps

1. **Rewrite** everything the user wrote in a neutral, formal register **in the same language**: remove fillers, replace idioms by their meaning, keep every fact, add nothing, and do not resolve ambiguity on your own. If something is ambiguous, keep it ambiguous in the text and ask about it afterwards.
2. **Show it** and end with exactly this question, translated into the user's language: **"Did I understand correctly?"**
3. **Form question**: "Yes, that is right" / "I want to correct something" (plus Other). If they correct, go back to step 1 with their correction. Repeat until they say yes.
4. **Only then** interpret and record the formal version (`set idea`, `answer set`, assumptions).

## Rules

- **One block per round.** After a form, restate all the free-text answers together and ask once. Do not ask once per answer.
- If the text is already formal and clear, do not restate it.
- Never show the user the original wording back as a problem: you are not correcting them, you are checking you understood.
- This applies to the idea, to "Other" answers, to requests for changes and to anything the user says that you are about to turn into a requirement.

## Example (Spanish)

User: "pues nada, una tiendita pa' vender velas, ¿me explico? que la gente pida y ya".

You: "Entiendo que desea una tienda en línea pequeña para vender velas, en la que los clientes hagan sus pedidos directamente. ¿Entendí bien?"
