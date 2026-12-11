---
name: diagrams
description: How to draw the small flow diagrams that explain a system or a failure to non-technical readers, using the plugin's own diagram text format (no external library or service). Use whenever a picture would explain faster than a paragraph.
user-invocable: false
---

# Diagrams

The helper draws diagrams itself, on the user's computer, as SVG and PNG. No Mermaid, no web service. They work in every mode and are embedded in DOCX, ODT and Markdown exports.

## Format

```diagram
title: How an order travels
direction: LR
cust: Customer | places the order and pays
shop: Shop | prepares the candle
cust -> shop: order
shop -> cust: confirmation
```

- `title:` optional. `direction:` `LR` (left to right, default) or `TB` (top to bottom).
- A node: `id: Label | note`. The note is a short "why this part matters", in the user's language. Ids are letters, digits, `_`, `-`, `.`.
- An edge: `a -> b: label` (label optional, a few words). Loops are allowed and are drawn below.
- At most 40 nodes; aim for 4 to 8.
- Plain Latin text with accents (á, ñ, ü, ¿) is drawn in the PNG. Characters outside that (for example Chinese or Arabic) appear as `?` in the PNG and DOCX/ODT (the SVG keeps them); the helper warns you when this happens.

## Use them

- **In a document:** write a fenced block tagged `diagram` (as above) inside the Markdown. Export renders it into DOCX, ODT or Markdown automatically, also when the user answered in the chat.
- **In a question:** the form cannot show pictures. Describe the idea in one short sentence; use diagrams in the documents and in the explanations you give in the chat.
- **As files:** `diagram --file flow.txt --out requirements/diagrams/flow` writes `flow.svg` and `flow.png` and returns a Markdown image link.

## When to draw

- A concept with more than two moving parts (who talks to whom).
- The overall flow of the system, and why each step matters.
- A failure: what happened, where it broke, what happens next.
- Never decorate. If a sentence is clearer, use the sentence.
