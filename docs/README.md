# Documentation

| Document | For whom | What it holds |
|---|---|---|
| [user-guide.md](user-guide.md) | Users | A session from start to finished product, in plain words |
| [architecture.md](architecture.md) | Contributors | The two halves, the packages, the data and the control flow |
| [security.md](security.md) | Users, auditors | Threats considered, controls, limits |
| [publishing.md](publishing.md) | Maintainers | How a version is made, checked, tagged and distributed |
| [development.md](development.md) | Contributors | Setting up, daily commands, how to add things |
| [testing.md](testing.md) | Contributors | Test levels and the requirement-to-proof table |
| [platforms.md](platforms.md) | Users, contributors | Supported systems and hosts |
| [traceability.md](traceability.md) | Reviewers | The chain StR → SyR → SwR, generated from the requirements |
| [open-questions.md](open-questions.md) | Maintainers | What is still undecided or unverified |
| [adr/](adr/README.md) | Contributors | Architecture decision records |
| [requirements/](requirements/) | Everyone | StRS (author's Spanish original), SyRS and SRS of this plugin |
| [specs/](specs/) | Everyone | The author's original specifications (Spanish): intent, StRS v0.2, design v2 |

## Source of truth

1. The author's **StRS v0.2** (`specs/StRS-assistantengineer-v0.2.es.md`, copied unchanged to `requirements/StRS.md`) is authoritative.
2. The SyRS and the SRS were **derived from it** for this repository, because only the StRS existed. They are ours to change when the code and the need change, always keeping the chain StR → SyR → SwR intact.
3. The code and the tests follow the SRS. [testing.md](testing.md) shows the proof of each requirement.
