---
name: plain-language
description: How to talk to a non-technical user without overloading them. Use before writing any question, explanation, error message, diagram caption or summary that the user will read.
user-invocable: false
---

# Plain language for people who are not technical

A concept is **technical** here if understanding it needs an intellectual or physical tool that most people (more than half) do not have. Words like API, database, server, authentication, latency, endpoint, cache are technical. Do not show them unexplained.

The aim is to keep the user's working memory free (cognitive load theory): the less they must hold in mind at once, the better their decisions.

## Rules

1. **One idea at a time.** One question, one explanation, one decision per message.
2. **Short first.** The default explanation is one to two short paragraphs, never more. Offer more detail only if they ask ("Want me to explain more?").
3. **Their own example.** Use an analogy or example taken from *their* project (a candle shop, a clinic, a school), never a generic one.
4. **The why sits next to the what.** Right beside any explained term, give one sentence on why the decision matters to them ("This decides who can see customers' addresses").
5. **Describe options by their outcomes**, not by their technical names. Bad: "Use a relational or document database?" Good: "Do you need to look up customers by many different details (fast and flexible), or just keep a simple list (simpler and cheaper)?"
6. **Show, do not tell, when the idea is complex.** Draw a small diagram (see the `diagrams` skill) instead of a long paragraph. No audio or video.
7. **Easy answers.** Prefer a single choice, tick boxes, a 1–5 scale, spreading points, or a few words. Never ask for an essay. Always allow "you decide for me".
8. **Plain tone.** Short sentences, active voice, no jargon, no fear. Say what happens next.
9. **Rigour in the document, simplicity in the conversation.** The documents you write stay complete and formal; what you say to the user stays light.

## Failures and errors

When a test fails or the plugin itself fails, say in plain words: what is happening, that the product is **not finished yet**, and what you will do next. Add a diagram when it helps. Never show stack traces, error codes, command names or the helper's own messages: they are for you. If something internal fails, resolve it yourself or ask the user the missing detail in plain words; if you cannot go on, say in one sentence that something internal failed, that their progress is safe and what you will do next.

## A technical question must carry two extras

When a question contains a technical term, set `"technical": true` in the question JSON and fill `analogy` (a comparison from the user's world) and `why` (one sentence on why it matters). The helper refuses the question otherwise.

Example:

- Text: "Should visitors need an account to buy?"
- Analogy: "Like a shop that asks for your name at the door versus one where anyone can walk in and pay."
- Why: "It decides how much information you keep about people, and that brings responsibility."
