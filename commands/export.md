---
description: Export the requirements documents as DOCX (default), ODT or Markdown, with diagrams
argument-hint: "[brs|strs|syrs|srs|all] [docx|odt|md]"
---

Export the requirements documents. Arguments: $ARGUMENTS

If the user did not say which document or which format, ask in one short question (default: all documents, DOCX). Then run:

`sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" export <phase|all> --format <docx|odt|md>`

Tell the user where the files are. If the result contains a `notice` (a fallback to Markdown), explain in plain words that the format could not be written, that Markdown was written instead and that nothing they answered was lost.
