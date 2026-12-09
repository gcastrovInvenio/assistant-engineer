---
description: Show the traffic-light board of what you asked for, or the security and privacy report
argument-hint: "[board|security]"
---

Show the user the results. Argument: $ARGUMENTS (default: board).

If the user answers in the interface, run `sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" show board` (or `show security`) in the background and tell them it opened in their browser. If they answer in the chat, run `board --text` or `security scan --text` and explain the result in plain words in their language. Pending items mean "not checked", never "fine".
