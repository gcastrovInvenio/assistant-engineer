# Software Requirements Specification: assistantengineer

2026-12-09 · Version 0.1 · Derived from [SyRS.md](SyRS.md)

> What the helper program, the skills and the packaging must do, precisely enough to build and to test. Every requirement traces to a system requirement and has Given / When / Then criteria. The test that proves each one is listed in [docs/testing.md](../testing.md) and enforced by `internal/conformance`.

## 1. Glossary

| Term | Meaning |
| --- | --- |
| Phase | One of BRS, StRS, SyRS, SRS. |
| Gate | The checklist plus approval that closes a phase. |
| Helper | The Go program compiled on the user's computer. |
| Interface | The local web page served by the helper. |
| Assumption | A value proposed to the user, shown, and approved or corrected by them. |

## 2. State, phases and approval

- **SwR-01** (Must) The software shall store the project state in `.assistantengineer/state.json` using an atomic write and keep the previous version as a backup.
  - Trace: SyR-10, SyR-28
  - Acceptance:
    - Given a state file that was corrupted, when it is loaded, then the backup is used and the earlier answers are intact.
- **SwR-02** (Must) The software shall resume at the first unanswered queued question with all earlier answers unchanged.
  - Trace: SyR-10
  - Acceptance:
    - Given a session closed after the first of two questions, when the project is reopened, then the next question is the second and the first answer is present.
- **SwR-03** (Should) The software shall report the phase, the questions asked, the budget, the questions remaining and the next actions in the `status` command.
  - Trace: SyR-11
  - Acceptance:
    - Given an initialised project, when `status` runs, then the result lists the phase, the asked and remaining counts and at least one next action.
- **SwR-04** (Must) The software shall refuse to open a phase whose predecessor is not approved.
  - Trace: SyR-39
  - Acceptance:
    - Given the StRS is not approved, when the SyRS is requested for approval, then the command fails and the SyRS stays locked.
- **SwR-05** (Must) The software shall approve a phase only when it is awaiting approval, its checklist still passes and the user's own words are recorded.
  - Trace: SyR-39, SyR-15
  - Acceptance:
    - Given a phase awaiting approval, when approval is attempted without a quote, then it is refused.
    - Given a phase that is not awaiting approval, when approval is attempted, then it is refused.
- **SwR-06** (Must) The software shall fail the gate of a document that contains a pending marker in any supported language.
  - Trace: SyR-39
  - Acceptance:
    - Given a requirement that says `to be defined` or `por definir`, when the gate is checked, then it fails and names the line.
- **SwR-07** (Must) The software shall accept an attestation of a judgement item only with a known item id, a pass or fail verdict and, for a pass, a note.
  - Trace: SyR-16
  - Acceptance:
    - Given a pass verdict without a note, when it is attested, then it is refused.
    - Given an item that is checked automatically, when it is attested, then it is refused.

## 3. Interview

- **SwR-08** (Must) The software shall classify the project size with the rules of 6 months or more or 3 signals for large, more than 3 and under 6 months for medium and otherwise small.
  - Trace: SyR-06
  - Acceptance:
    - Given 5.9 months and one signal, when classified, then the size is medium.
    - Given 1 month and three signals, when classified, then the size is large.
- **SwR-09** (Must) The software shall refuse a batch of new questions larger than the remaining budget of an interview phase.
  - Trace: SyR-05, SyR-09
  - Acceptance:
    - Given a small project, when a batch of eight new questions is queued, then it is refused and the message explains the budget.
- **SwR-10** (Must) The software shall not count assumptions against the question budget.
  - Trace: SyR-09
  - Acceptance:
    - Given seven answered questions and one assumption, when the budget is read, then asked is seven and remaining is zero.
- **SwR-11** (Must) The software shall validate each answer against its question type and reject values outside the options, the scale or the length limit.
  - Trace: SyR-07
  - Acceptance:
    - Given a scale of 1 to 5, when 6 is submitted, then it is rejected.
    - Given a short answer of 301 characters, when it is submitted, then it is rejected.
- **SwR-12** (Must) The software shall reject a question marked technical that lacks an analogy or a reason.
  - Trace: SyR-08
  - Acceptance:
    - Given a technical question without an analogy, when it is queued, then it is refused.
- **SwR-13** (Must) The software shall store a delegated answer with no value, let the agent record a value marked as assumption, and fail the gate while a delegation has no value.
  - Trace: SyR-12
  - Acceptance:
    - Given a delegated question, when the agent records a value with the assumption flag, then the answer source becomes assumption and the value is stored.
- **SwR-14** (Must) The software shall show the interface texts supplied in the language overlay instead of the English defaults.
  - Trace: SyR-03, SyR-04
  - Acceptance:
    - Given an overlay with a translated label, when the interface session is read, then the translated label is returned.
- **SwR-15** (Must) The skills shall instruct the agent to explain one idea at a time with an example from the user's project, the reason beside it and more detail only on request.
  - Trace: SyR-13
  - Acceptance:
    - Given the plain-language skill, when it is read, then it contains the rules of one idea at a time, short first, the user's own example and the reason next to the explanation.
- **SwR-16** (Must) The software shall show a sensitive-data warning with the size classification when personal data is declared.
  - Trace: SyR-26
  - Acceptance:
    - Given a classification with sensitive data, when it runs, then the result contains a warning that recommends importing the user's data-protection document.

## 4. Documents and traceability

- **SwR-17** (Must) The software shall read requirements written in both the `**ID** (priority)` and the `**ID (priority):**` styles with their Trace and Acceptance lines.
  - Trace: SyR-40
  - Acceptance:
    - Given a requirement in each style, when parsed, then the id, priority, trace and text are read.
- **SwR-18** (Must) The software shall report a trace to a requirement that does not exist or that is not exactly one level above.
  - Trace: SyR-40
  - Acceptance:
    - Given a SyR that traces to a BR, when linted, then the error says the trace skips a level.
    - Given a trace to an unknown id, when linted, then the error names the id.
- **SwR-19** (Must) The software shall report a requirement with no requirement below it once the next document exists.
  - Trace: SyR-40
  - Acceptance:
    - Given a BR with no StR tracing to it, when coverage is checked, then that BR is reported.
- **SwR-20** (Must) The software shall report a software requirement that has no acceptance criteria.
  - Trace: SyR-18
  - Acceptance:
    - Given a SwR without an Acceptance block, when linted, then the error is missing-acceptance.
- **SwR-21** (Must) The software shall embed a template for each of the four documents.
  - Trace: SyR-14
  - Acceptance:
    - Given the compiled helper, when a template is requested, then its text is printed without reading any file.
- **SwR-22** (Must) The skills shall instruct the agent to generate the SyRS and the SRS from the approved documents, to ask only for a missing decision described by its results, and to end by asking whether the user reviewed and approves.
  - Trace: SyR-14, SyR-15
  - Acceptance:
    - Given the derive-specs skill, when it is read, then it states no new interview, options described by results and the final review question.
- **SwR-23** (Must) The software shall include in the BRS checklist an item requiring permission before searching a reference product and a section of how it works, what is adapted and what is discarded.
  - Trace: SyR-17
  - Acceptance:
    - Given the BRS checklist, when listed, then it contains the reference-products item.

## 5. Local interface

- **SwR-24** (Must) The software shall listen only on 127.0.0.1.
  - Trace: SyR-23
  - Acceptance:
    - Given a running interface, when its address is read, then the host is 127.0.0.1.
- **SwR-25** (Must) The software shall answer 403 to every request that lacks the session cookie, including the page, the scripts and the API.
  - Trace: SyR-23
  - Acceptance:
    - Given a request without the cookie, when it asks for the page or any API route, then the status is 403.
- **SwR-26** (Must) The software shall reject requests with a foreign Host, a foreign Origin, a missing X-AE header or a wrong method on mutating routes.
  - Trace: SyR-23
  - Acceptance:
    - Given a request with Host evil.example, when it is sent, then the status is 403.
- **SwR-27** (Must) The software shall serve every page with a content security policy that allows only its own scripts and styles and no external address.
  - Trace: SyR-23, SyR-32
  - Acceptance:
    - Given the page, when its headers are read, then the policy starts with default-src none and contains no http address.
- **SwR-28** (Must) The software shall store each answer in the project state when it is submitted and return the outcome to the agent when the user finishes.
  - Trace: SyR-33
  - Acceptance:
    - Given two questions, when the user answers one and delegates the other and finishes, then the outcome is complete and both answers are in the state.
- **SwR-29** (Must) The software shall report the interface as closed, with the answers kept and the remaining questions listed, when its heartbeat stops before the end.
  - Trace: SyR-34
  - Acceptance:
    - Given three of seven questions answered, when the page stops sending heartbeats, then the outcome is closed and the three answers are in the state.
- **SwR-30** (Must) The software shall report that the page was never opened when no page loads within the load timeout.
  - Trace: SyR-34
  - Acceptance:
    - Given no browser opens the link, when the timeout passes, then the outcome is ui_not_loaded with a plain message.
- **SwR-31** (Must) The software shall switch to chat mode on request of the user while keeping every answer.
  - Trace: SyR-35
  - Acceptance:
    - Given an answered question, when the user chooses the chat, then the outcome is switch_to_chat, the mode is chat and the answer is kept.
- **SwR-32** (Must) The software shall not open the interface while the project is in chat mode.
  - Trace: SyR-35
  - Acceptance:
    - Given chat mode, when `ask` runs, then it exits with code 7 and opens nothing.
- **SwR-33** (Must) The interface shall use only its own files, adapt to light and dark, work with the keyboard and show one question at a time with progress.
  - Trace: SyR-32
  - Acceptance:
    - Given the files of the interface, when they are inspected, then no external address is referenced, a dark scheme exists and every input has a label.
- **SwR-34** (Must) The software shall wait for the user as a separate local process that makes no model request, so the agent runs it in the background and the chat stays free.
  - Trace: SyR-38
  - Acceptance:
    - Given the main skill, when it is read, then it instructs running the interface in the background without polling.

- **SwR-63** (Should) The interface shall offer a board page and a security page next to the questions, both reading the same data as the chat versions.
  - Trace: SyR-30, SyR-36, SyR-37
  - Acceptance:
    - Given an open interface session, when the board and security routes are requested with the session code, then each returns its report.

## 6. Results, board and security report

- **SwR-35** (Must) The software shall compute, for each stakeholder need, a status of pass, fail or pending from the tests of the software requirements below it.
  - Trace: SyR-36, SyR-19
  - Acceptance:
    - Given one passing and one failing test under different needs, when the board is built, then the first need passes and the second fails.
- **SwR-36** (Must) The software shall mark a need pending when no test covers it.
  - Trace: SyR-36
  - Acceptance:
    - Given a need with no test, when the board is built, then its status is pending and the product is not finished.
- **SwR-37** (Must) The software shall refuse to record a failing test without a plain-language explanation, and refuse a test that covers an unknown requirement.
  - Trace: SyR-22
  - Acceptance:
    - Given a failing test without an explanation, when results are recorded, then they are refused.
- **SwR-38** (Must) The software shall refuse the `done` command while any test fails or any software requirement has no passing test.
  - Trace: SyR-18
  - Acceptance:
    - Given a failing test, when `done` runs, then it fails.
    - Given every test passing, when `done` runs, then the phase becomes done.
- **SwR-39** (Must) The software shall report a secret found in code only by file, line and kind, never by value.
  - Trace: SyR-37
  - Acceptance:
    - Given a key written in a source file, when the report is produced, then the file and line are present and the value appears nowhere in the report.
- **SwR-40** (Must) The software shall report every risk it cannot check automatically as pending until the agent attests it with a note.
  - Trace: SyR-37
  - Acceptance:
    - Given a project with personal data, when the report is produced, then access control, input checks and personal data handling are pending.
- **SwR-41** (Must) The software shall ignore obvious placeholders and settings read from the environment, and shall flag a settings file that is not ignored by version control.
  - Trace: SyR-37
  - Acceptance:
    - Given a placeholder key and an ignored .env file, when scanned, then secrets are covered.
    - Given a .env file that is not ignored, when scanned, then it is an issue.
- **SwR-42** (Must) The software shall tell the agent, when the product is finished, to ask the user whether they want to see the results.
  - Trace: SyR-20
  - Acceptance:
    - Given a finished product, when `done` succeeds, then its result contains the instruction to ask about showing the results.

## 7. Diagrams and export

- **SwR-43** (Must) The software shall draw a diagram from the text format into a well-formed SVG and a PNG, handling long jumps and loops.
  - Trace: SyR-21
  - Acceptance:
    - Given a diagram with a skipping edge and a loop, when drawn, then the SVG is well-formed XML and the PNG decodes.
    - Given invalid text, when parsed, then it is rejected with a line number.
- **SwR-44** (Must) The software shall draw Latin letters with accents in the PNG and report the characters it cannot draw.
  - Trace: SyR-21
  - Acceptance:
    - Given Spanish text with accents, when drawn, then no character is reported unsupported.
    - Given Japanese text, when drawn, then the unsupported characters are reported.
- **SwR-45** (Must) The software shall export a document to DOCX with headings, lists, tables and its diagrams embedded as images.
  - Trace: SyR-21
  - Acceptance:
    - Given a document with a diagram block, when exported to DOCX, then the package is well-formed and contains the image.
- **SwR-46** (Must) The software shall export a document to ODT with the mimetype entry first and uncompressed, nested lists and embedded diagrams.
  - Trace: SyR-21
  - Acceptance:
    - Given a document, when exported to ODT, then the first entry is mimetype, stored, and the XML parts are well-formed.
- **SwR-47** (Must) The software shall export a document to Markdown with each diagram block replaced by an image file.
  - Trace: SyR-21
  - Acceptance:
    - Given a document with a diagram block, when exported to Markdown, then the block is replaced by an image link and the image exists.
- **SwR-48** (Must) The software shall write Markdown with a warning when DOCX or ODT cannot be written, keeping all content.
  - Trace: SyR-28
  - Acceptance:
    - Given a DOCX that cannot be created, when exported, then Markdown is written, the result says fallback and a warning is present.
- **SwR-49** (Must) The software shall never download an image; web addresses in documents are reported and skipped.
  - Trace: SyR-23
  - Acceptance:
    - Given an image with a web address, when exported, then a warning is reported and nothing is fetched.

## 8. Trust, packaging and environment

- **SwR-50** (Must) The software shall flag in its own source any outgoing network call, any listener not bound to 127.0.0.1:0, any non-standard import and any program started outside the allow-list.
  - Trace: SyR-23, SyR-24
  - Acceptance:
    - Given source that calls an outside address, when scanned, then the finding names the file, line and rule.
    - Given the shipped source, when scanned, then there are no findings.
- **SwR-51** (Must) The software shall flag any compiled program or unexpected executable file in the plugin folder.
  - Trace: SyR-25
  - Acceptance:
    - Given a file that starts with an executable header, when scanned, then it is flagged.
    - Given the shipped plugin, when scanned, then nothing is flagged.
- **SwR-52** (Must) The software shall compute SHA-256 fingerprints of every source file and report changed, extra and missing files against the published list.
  - Trace: SyR-24
  - Acceptance:
    - Given a fingerprint list and a modified file, when verified, then the modified file is reported.
- **SwR-53** (Should) The software shall provide `transparency` and `verify` commands that print what it writes and the results of the checks.
  - Trace: SyR-24, SyR-27
  - Acceptance:
    - Given the commands, when run, then transparency lists written files and states there is no network use, and verify reports network, binaries and fingerprints.
- **SwR-54** (Must) The launcher shall compile the helper offline from the source into a cache folder outside the plugin and then run it.
  - Trace: SyR-25
  - Acceptance:
    - Given Go is installed, when the launcher runs, then the helper is built with the network disabled for Go and its output is returned.
- **SwR-55** (Must) The launcher shall print a JSON message and exit with code 10 when Go is missing, without installing anything.
  - Trace: SyR-31
  - Acceptance:
    - Given a computer without Go, when the launcher runs, then the output has status missing_go and the exit code is 10.
- **SwR-56** (Must) The software shall report in `doctor` whether the project folder is writable and a browser opener exists, with a plain explanation of each failure.
  - Trace: SyR-31
  - Acceptance:
    - Given a read-only project folder, when doctor runs, then the check fails with a plain explanation.
- **SwR-57** (Must) The program version shall equal the version in the plugin and marketplace manifests.
  - Trace: SyR-01
  - Acceptance:
    - Given the manifests, when compared, then the three versions are equal.
- **SwR-58** (Must) The plugin package shall pass `claude plugin validate`.
  - Trace: SyR-01, SyR-02
  - Acceptance:
    - Given the package, when validated, then the result is a pass.
- **SwR-59** (Must) The software shall meet the speed targets of the system requirement on a typical laptop.
  - Trace: SyR-29
  - Acceptance:
    - Given a built helper, when state is written and read, then it takes under 100 ms; when a diagram is drawn, under 1 s; when a document is exported, under 5 s.
- **SwR-60** (Must) The session-start hook shall stay silent outside a project and remind the agent inside one.
  - Trace: SyR-10
  - Acceptance:
    - Given a folder without state, when the hook runs, then it prints nothing.
    - Given a folder with state, when the hook runs, then it prints a reminder in the hook output format.
- **SwR-61** (Should) The software shall answer an unknown command with a usage error and list the commands in `help`.
  - Trace: SyR-02
  - Acceptance:
    - Given an unknown command, when run, then the exit code is the usage code.
- **SwR-62** (Must) The software shall carry the sizing, interview and translation guidance in skills so the agent gives the user the language and interface choices and the answers "you decide for me".
  - Trace: SyR-03, SyR-12
  - Acceptance:
    - Given the main skill, when it is read, then it asks the language first and offers interface or chat.
