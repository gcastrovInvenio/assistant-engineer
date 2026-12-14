# User guide

For people who direct a software project without being technical. Nothing here needs programming knowledge.

## Before you start

- Open your coding agent (Claude Code or Codex) in the folder where your projects live. The plugin creates a folder for the new project inside it, named after the project in `snake_case` (for example `mi_tienda_de_velas`).
- Install the plugin (see the [README](../README.md)). It needs the free tool **Go** once, to build its helper on your computer. If it is missing, the plugin explains why and asks before installing anything.
- Want to know what the plugin does to your computer? Ask the assistant in your own words ("what files do you write?").

## The only command

Write `/assistantengineer:start`. Everything else you ask for in your own words in the chat. When the four documents are approved, build the product with:

```text
/goal Realiza el proyecto de acuerdo a los documentos.
```

## A session

1. **Language.** The first question is always which language you want. Everything you read from then on is in it.
2. **How to answer.** Always in the chat, as a short form: you pick options, and "Other" lets you write. If you write informally, the assistant restates it formally and asks "Did I understand correctly?" until you are happy.
3. **Your idea.** The project name and the idea in one sentence. The project folder is created now.
4. **Business interview (BRS).** A handful of short questions: why the project exists, who benefits, what success looks like. The number depends on the size of the project: 7 for a small one, 10 for a medium one, up to 20 for a large one. The plugin proposes the size and you confirm or correct it. The sizing questions do not count. All the questions of a document come in one round, and nothing you answered is asked again. Anything beyond the limit is told to you as an **assumption** you confirm or change in the chat, and you can always answer "you decide for me".
5. **Needs interview (StRS).** The same, about each kind of person who uses or is affected by the product.
6. **Technical documents (SyRS, SRS).** You are **not** interviewed again. The agent writes them from your answers, lists the decisions it took and why, and asks only when it truly needs a choice, described by what each option means for you.
7. **Approval.** You do not need to read the documents. After each one the assistant summarises it in the chat and asks whether you approve it or want changes. Nothing moves on without your explicit yes.
8. **Building and testing.** The agent builds the product from the approved documents and records test results. A product is never called finished while a test fails; if one fails you are told in plain words what is not working yet.
9. **Results.** When it is finished you are asked whether you want to see the results: the traffic-light board (works / does not work / not checked yet, for each thing you asked) and the security and privacy report.

## If you stop

Your answers are saved as you give them in `.assistantengineer/` inside your project. Open your agent in the folder that contains your project and run `/assistantengineer:start` (in Codex, invoke the `assistantengineer` skill, for example `$assistantengineer`): it finds the project and resumes at the next unanswered question.

## Your documents

They are written to `requirements/` in your project. Ask the assistant to export them ("pásamelo a Word") to get Word (`.docx`, default), OpenDocument (`.odt`) or Markdown, with the diagrams included. Web images are never downloaded.

## Words you will see

| Word | Meaning |
|---|---|
| Phase | One document and its interview: BRS, StRS, SyRS, SRS |
| Gate | The check a document must pass, and your approval, before the next phase opens |
| Assumption | Something the agent decided so as not to ask you; you can correct it |
| Traceability | Every requirement points to the need behind it, so nothing is built without a reason |
| Pending | Not checked yet. It never means "fine" |

## Privacy

The plugin never connects to the internet. Your questions open on a page in your browser that only your own computer can reach; the assistant shows you its link and the page closes itself when the questions are over. It cannot control what your coding agent sends to its own provider; if that matters, check your agent's settings. If your project handles personal data you will be warned and advised to import the data-protection rules that apply in your country; the plugin does not write law itself.

## When something goes wrong

- *"Go is not installed"*: say yes to installing it, or install it yourself from go.dev and try again.
- *Something seems broken*: ask "where are we?". Your progress is safe in `.assistantengineer/`.

## The README of your project

When the build is finished, the agent writes a `README.md` in your project folder. Its title is centred and written in words ("Neurodivergent Ultimate Agent", not a code name). It says what the product is for, who needs it, what works (only what passed its tests), how to run it and where the requirements are. It links only to files that exist. If a README already exists, the agent asks before replacing it. If the way to run it or the licence has not been confirmed, the file says so and the agent asks you.

## Code quality checks

Before the product is called finished the agent proposes an automatic code check (a "linter", a spell checker for code). You may say no; your answer is recorded. A minimal automatic-checks workflow for GitHub is available as `template ci`.
