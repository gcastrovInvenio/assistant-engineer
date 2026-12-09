# assistantengineer

A Claude Code plugin that turns an idea into **reviewed, traceable requirements documents before any code is written**. It is made for people who direct software projects without being technical: it asks few, short questions in your own language, explains every technical word with an example from your project, and does not let a phase close until the document is complete and you have approved it.

The documents follow a recognised structure in four steps:

| Step | Document | Answers |
|---|---|---|
| 1 | BRS (business) | Why does this project exist? |
| 2 | StRS (stakeholders) | What does each person who uses or is affected by it need? |
| 3 | SyRS (system) | What must the system as a whole do, and how well? |
| 4 | SRS (software) | What exactly must the software do, and how will we test it? |

Every requirement points to the one above it (`BR → StR → SyR → SwR`) and every software requirement has a test written as *Given / When / Then*. After the four approvals, the plugin guides the building of the product and shows a **traffic-light board** that relates each thing you asked for with its tests. A product is never called finished while a test fails.

## Install

You need [Claude Code](https://claude.com/claude-code) and the free [Go](https://go.dev/dl/) toolchain, version 1.22 or newer (used once to build the plugin's helper on your computer; nothing is downloaded while building). If Go is missing the plugin tells you in plain words and asks before installing anything.

In Claude Code, add this repository as a marketplace and install the plugin:

```
/plugin marketplace add gcastrovInvenio/assistant-engineer
/plugin install assistantengineer@assistantengineer
```

To try it without installing, from a clone of this repository:

```bash
claude --plugin-dir .
```

## Use

Open Claude Code in the folder of your project and run:

```
/assistantengineer:start a shop that sells candles online
```

| Command | What it does |
|---|---|
| `/assistantengineer:start [idea]` | Start or resume the interview |
| `/assistantengineer:status` | Where you are: phase, questions left, approvals |
| `/assistantengineer:show` | The traffic-light board and the security and privacy report |
| `/assistantengineer:export` | DOCX (default), ODT or Markdown, with diagrams |
| `/assistantengineer:build` | Build the product from the approved requirements and test it |
| `/assistantengineer:transparency` | Exactly which files the plugin writes and what it reads |
| `/assistantengineer:verify` | Check the plugin yourself: no network use, no compiled programs, file fingerprints |

You answer in a small web page opened on your own computer, or in the chat if you prefer; you can switch at any time and nothing is lost. Your progress is saved after every answer in `.assistantengineer/` inside your project, so you can stop and come back. The documents are written to `requirements/`.

More: [user guide](docs/user-guide.md).

## Privacy and trust

- It never connects to any server. While you answer in the browser, a helper listens on `127.0.0.1` (your computer only) and rejects any request without a one-time code.
- It ships **readable source only**, no compiled programs, and uses only Go's standard library. You can audit it with `/assistantengineer:verify`.
- It cannot control what your coding agent sends to its own model provider.

Details: [SECURITY.md](SECURITY.md) and [docs/security.md](docs/security.md).

## For contributors

```bash
make check      # format, vet, tests, audit, plugin validation
```

Start with [AGENTS.md](AGENTS.md) and the [documentation index](docs/README.md). The project's own requirements, written with the process it implements, are in [docs/requirements](docs/requirements/); the reasons behind the main choices are in [docs/adr](docs/adr/README.md). How releases are made: [docs/publishing.md](docs/publishing.md).

## Licence

MIT, see [LICENSE](LICENSE). Credits for the inspiration of the document templates are in [NOTICE](NOTICE).
