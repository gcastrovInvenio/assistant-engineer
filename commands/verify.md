---
description: Check the plugin yourself: no network use in the source, no compiled programs, file fingerprints
---

Run `sh "${CLAUDE_PLUGIN_ROOT}/launcher/ae" verify`. Explain the result to the user in plain words: whether the source makes any outgoing connection (it must not), whether any compiled program is hidden in it (none must be), and whether the files match the fingerprints published with this version. If `fingerprints.checked` is false, say that this copy has no published fingerprints to compare with. If anything failed, say which file and recommend not using the plugin until it is understood.
