# System Requirements Specification: assistantengineer

2026-12-09 · Version 0.1 · Derived from [StRS v0.2](StRS.md) (Spanish, authoritative)

> What the whole system (plugin + helper program + local interface) must do and how well. Each requirement traces to a stakeholder requirement (`StR-`). The software requirements in [SRS.md](SRS.md) trace to these.

## 1. Purpose and scope

assistantengineer is a Claude Code plugin made of Markdown skills and a helper program written in Go. The skills guide the agent; the helper does everything mechanical and verifiable. In version 1 the host is Claude Code. The system does not write the user's product, does not certify legal compliance and contains no country-specific law.

## 2. System overview

```diagram
title: How the parts fit together
direction: LR
user: User | answers questions and approves each phase
agent: Coding agent | follows the skills and writes the documents
helper: Helper program | keeps progress, runs the checks, draws diagrams, exports
ui: Local page | opens only on this computer to ask and to show results
user -> ui: answers
user -> agent: chat
agent -> helper: commands
helper -> ui: serves
ui -> helper: answers
```

Decisions behind this layout are recorded in [docs/adr](../adr/README.md).

## 3. Platform and packaging

- **SyR-01** (Must) The system shall be distributed as a Claude Code plugin whose package passes the plugin validator of the host.
  - Trace: StR-01
- **SyR-02** (Must) The system shall keep its logic in a host-independent helper program and Markdown skills, so that adapters for other agent hosts only add thin wrappers.
  - Trace: StR-01

## 4. Language

- **SyR-03** (Must) The system shall ask the user for a language before any other question of a session, store it in the project state, and have every user-facing text written in it.
  - Trace: StR-02
- **SyR-04** (Must) The system shall contain its own prompts, checklists, templates and internal instructions in English only, and shall let the agent supply the fixed texts of the interface in the user's language through an overlay file.
  - Trace: StR-02

## 5. Interview

- **SyR-05** (Must) The system shall limit the questions of each interview phase (BRS and StRS) to 7 for a small project, 10 for a medium one and 20 at most for a large one.
  - Trace: StR-03
- **SyR-06** (Must) The system shall classify a project as large when it lasts 6 months or more or meets 3 or more of the five signals, as medium when it lasts more than 3 and less than 6 months, and as small otherwise, and shall let the user confirm or correct the result.
  - Trace: StR-03
- **SyR-07** (Must) The system shall accept answers only in the forms single choice, multiple choice, scale, points, short text (300 characters at most) or approval of an assumption.
  - Trace: StR-04
- **SyR-08** (Must) The system shall refuse a question that contains a technical term unless it carries an analogy and a sentence on why the decision matters.
  - Trace: StR-05
- **SyR-09** (Must) The system shall present everything beyond the question budget, and everything not crucial, as assumptions that the user approves or corrects, and shall never block a phase because the budget is used up.
  - Trace: StR-06, StR-03
- **SyR-10** (Must) The system shall save every answer as it is given in the project folder and shall resume at the first unanswered question in a later session, and the session-start hook shall remind the agent when a project is in progress.
  - Trace: StR-07
- **SyR-11** (Should) The system shall report the current phase, the questions asked, the budget and the questions remaining.
  - Trace: StR-08
- **SyR-12** (Must) The system shall let the user delegate any question to the agent, shall record the agent's chosen value as a visible assumption and shall not close the phase while a delegation has no value.
  - Trace: StR-22
- **SyR-13** (Must) The system shall instruct the agent, through a skill, to explain one idea at a time, with an example from the user's own project, with the reason next to the explanation and with more detail only on request.
  - Trace: StR-32

## 6. Generated documents and context

- **SyR-14** (Must) The system shall provide templates for the four documents and shall let the agent generate the SyRS and the SRS from the approved BRS and StRS, asking the user only for a missing decision and describing each option by its results.
  - Trace: StR-30
- **SyR-15** (Must) The system shall require, after the SyRS and the SRS are written, that the agent asks the user whether they reviewed them and want to approve them or ask for changes, and shall accept approval only from the user's own words.
  - Trace: StR-30
- **SyR-16** (Must) The system shall deliver to the building agent a context made only of documents whose phase checklist passed and which the user approved, including the decisions and assumptions.
  - Trace: StR-09
- **SyR-17** (Must) The system shall require, for each reference product, that permission to search was asked first and that the document has a section on how it works there, what is adapted and what is discarded.
  - Trace: StR-10
- **SyR-18** (Must) The system shall require Given / When / Then acceptance criteria for every software requirement, a test for each of them, and shall refuse to mark the product finished while any test fails or is missing.
  - Trace: StR-11, StR-19
- **SyR-19** (Should) The system shall let the user check in plain language that what was built matches what they asked for, by showing each need with the status of its tests.
  - Trace: StR-12
- **SyR-20** (Must) The system shall make the agent ask, when the product is finished, whether the user wants to see the results, and show them if the user accepts.
  - Trace: StR-13
- **SyR-21** (Must) The system shall export every document as DOCX (default), ODT or Markdown, with diagrams that the system draws itself on the user's computer, also when the user answered in the chat.
  - Trace: StR-14
- **SyR-22** (Must) The system shall require that a failing test is recorded with an explanation in plain language and shall show that explanation and the "not finished" state to the user.
  - Trace: StR-23

## 7. Trust and security

- **SyR-23** (Must) The system shall make no outgoing network connection, shall listen only on the loopback address, and shall reject every request that lacks the session code or has a foreign host or origin.
  - Trace: StR-15
- **SyR-24** (Must) The system shall let anyone verify it without trusting it: readable source, a command that scans the source for network use and compiled programs, and published SHA-256 fingerprints of every file.
  - Trace: StR-16
- **SyR-25** (Must) The system shall ship only readable source with no compiled program, and shall build its helper on the user's computer from that source without downloading anything.
  - Trace: StR-17
- **SyR-26** (Must) The system shall warn the user when the project involves personal data and shall recommend importing the data-protection document of their country, without including any law text.
  - Trace: StR-18
- **SyR-27** (Should) The system shall show, before the user starts, which files it writes and where, what it reads and that it does not connect to any server.
  - Trace: StR-16

## 8. Quality of the plugin

- **SyR-28** (Must) The system shall never lose the user's progress when a component fails, shall recover the state from a backup, and shall fall back to Markdown when DOCX or ODT cannot be written.
  - Trace: StR-19
- **SyR-29** (Must) The system shall complete its own operations within fixed limits: a state read or write in under 100 ms, a diagram in under 1 s and a document export in under 5 s, on a typical laptop once the helper is built.
  - Trace: StR-20
- **SyR-30** (Must) The system shall be designed first for people without technical training, with a visual interface, a traffic-light board and a plain-language security report as its distinguishing features.
  - Trace: StR-21
- **SyR-31** (Must) The system shall detect a missing or too old Go toolchain (minimum version 1.22), report it in a machine-readable way so the agent can explain it in plain words, and install nothing without the user's permission.
  - Trace: StR-31

## 9. Local interface

- **SyR-32** (Must) The system shall offer a minimalist and accessible local web page for answering questions and for viewing diagrams, test results and reports, using no external resource.
  - Trace: StR-24
- **SyR-33** (Must) The system shall let the agent open the interface itself and receive the answers when the user finishes, without the user copying anything into the chat.
  - Trace: StR-25
- **SyR-34** (Must) The system shall detect that the interface never loaded or was closed before the end, keep the answers already given and tell the agent so it can offer to continue in the interface or in the chat.
  - Trace: StR-26
- **SyR-35** (Must) The system shall let the user choose between interface and chat and change at any time without losing answers, and shall not open the interface while the user is in chat mode.
  - Trace: StR-27
- **SyR-36** (Must) The system shall show a traffic-light board that relates each thing the user asked for with its tests and a status of works, does not work or not checked yet.
  - Trace: StR-28
- **SyR-37** (Must) The system shall produce a plain-language report of the security and privacy risks covered and pending, shall never print the value of a secret it finds, and shall list what it could not check as pending.
  - Trace: StR-29
- **SyR-38** (Must) The system shall let the user keep using the chat while the interface waits, and shall make no request to the model while it waits.
  - Trace: StR-33

## 10. Process control

- **SyR-39** (Must) The system shall keep each later phase locked until the previous one has a passing checklist, no pending markers and the explicit approval of the user.
  - Trace: StR-09
- **SyR-40** (Must) The system shall check that every requirement traces to an existing requirement one level above and is covered by a requirement one level below.
  - Trace: StR-09
