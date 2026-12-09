# Traceability

The chain from the author's stakeholder needs (StR) to the system requirements (SyR) to the software requirements (SwR), and from each software requirement to its proof in [testing.md](testing.md).

This table is generated; regenerate it after changing a requirement:

```bash
go run ./cmd/assistantengineer --dir docs trace --md
```

`internal/conformance` fails when a requirement has nothing below it (`TestOwnTraceabilityHasNoGaps`). The StRS is the author's original and carries no `Trace:` lines because there is no BRS, so the "Traces to" column of the StR rows is empty by design.

| ID | Text | Traces to | Covered by |
|---|---|---|---|
| StR-01 | El usuario necesita usar el plugin en la herramienta que ya usa. Versión 1: Claude Code. D… |  | SyR-01, SyR-02 |
| StR-02 | El usuario necesita que todo lo que el agente le escriba esté en su idioma. (Diseño v2) |  | SyR-03, SyR-04 |
| StR-03 | El usuario necesita responder pocas preguntas en cada fase de entrevista (BRS y StRS), aju… |  | SyR-05, SyR-06, SyR-09 |
| StR-04 | El usuario necesita responder sin escribir textos largos: opción única, casillas, escala, … |  | SyR-07 |
| StR-05 | El usuario necesita preguntas directas y sin tecnicismos. Si un término técnico es inevita… |  | SyR-08 |
| StR-06 | El usuario necesita que solo se le pregunte lo crucial para la arquitectura; el resto se l… |  | SyR-09 |
| StR-07 | El usuario necesita pausar y retomar la entrevista en otra sesión sin perder respuestas. (… |  | SyR-10 |
| StR-08 | El usuario necesita saber en qué fase está y cuántas preguntas faltan. (Tolerancia) |  | SyR-11 |
| StR-22 | El usuario necesita poder delegar una pregunta al agente; la respuesta elegida queda como … |  | SyR-12 |
| StR-30 | El usuario necesita que el agente genere la SyRS y la SRS a partir del BRS y la StRS aprob… |  | SyR-14, SyR-15 |
| StR-32 | El usuario necesita explicaciones que no lo saturen: una idea a la vez, con un ejemplo o u… |  | SyR-13 |
| StR-09 | El agente anfitrión necesita un contexto completo y aprobado (requisitos, decisiones, supo… |  | SyR-16, SyR-39, SyR-40 |
| StR-10 | Cuando el usuario pide que una función se parezca a la de otro producto, necesita un apart… |  | SyR-17 |
| StR-11 | El usuario necesita que cada funcionalidad tenga criterios de aceptación Given-When-Then y… |  | SyR-18 |
| StR-12 | El usuario necesita comprobar en lenguaje llano que lo construido coincide con lo que pidi… |  | SyR-19 |
| StR-13 | Cuando el agente termina de construir el producto que el usuario pidió, el usuario necesit… |  | SyR-20 |
| StR-14 | El usuario necesita los documentos en DOCX (por defecto), ODT o Markdown, con diagramas qu… |  | SyR-21 |
| StR-23 | Si una prueba falla, el usuario necesita una explicación simple de qué ocurre y de que el … |  | SyR-22 |
| StR-15 | El usuario necesita la garantía de que el plugin no envía su información fuera de su equip… |  | SyR-23 |
| StR-16 | El usuario necesita poder comprobar por sí mismo, o mediante alguien de confianza, que el … |  | SyR-24, SyR-27 |
| StR-17 | Las plataformas necesitan que el plugin no contenga ejecutables y pase sus filtros de segu… |  | SyR-25 |
| StR-18 | Si el proyecto usa datos personales, el usuario necesita una advertencia y la sugerencia d… |  | SyR-26 |
| StR-19 | El usuario necesita que cada funcionalidad cumpla lo que pidió; una funcionalidad que no l… |  | SyR-18, SyR-28 |
| StR-20 | El usuario necesita que el plugin responda rápido; sus propias operaciones no deben sentir… |  | SyR-29 |
| StR-21 | El usuario necesita algo distinto a lo que ya existe: pensado primero para no técnicos, si… |  | SyR-30 |
| StR-31 | Si a su equipo le falta algo para usar el plugin (R-08), el usuario necesita que el agente… |  | SyR-31 |
| StR-24 | El usuario necesita una interfaz visual moderna, minimalista y simple donde responder cada… |  | SyR-32 |
| StR-25 | El usuario necesita que el agente abra esa interfaz por sí mismo y recoja las respuestas a… |  | SyR-33 |
| StR-26 | Si la interfaz no carga o el usuario la cierra sin responder todo, el usuario necesita que… |  | SyR-34 |
| StR-27 | El usuario necesita poder elegir si responde en la interfaz o en el chat, y cambiar de una… |  | SyR-35 |
| StR-28 | El usuario necesita ver en la interfaz un tablero tipo semáforo que relacione cada cosa qu… |  | SyR-36 |
| StR-29 | Al terminar, el usuario necesita ver en la interfaz un informe en lenguaje llano de qué ri… |  | SyR-37 |
| StR-33 | Mientras la interfaz espera sus respuestas, el usuario necesita poder seguir usando el cha… |  | SyR-38 |
| StR-03 | *Dado* un proyecto clasificado como pequeño, *cuando* termina la fase, *entonces* el usuar… |  | SyR-05, SyR-06, SyR-09 |
| StR-03 | *Dado* que la fase alcanzó el número de preguntas de su tamaño, *cuando* aún quedan dudas,… |  | SyR-05, SyR-06, SyR-09 |
| StR-04 | *Dado* cualquier pregunta del plugin, *cuando* se muestra, *entonces* puede responderse el… |  | SyR-07 |
| StR-05 | *Dada* una pregunta con un término técnico, *cuando* se muestra, *entonces* incluye una an… |  | SyR-08 |
| StR-07 | *Dado* que el usuario cerró la sesión en la pregunta 4 de la StRS, *cuando* la reabre, *en… |  | SyR-10 |
| StR-10 | *Dado* que el usuario dice que una función debe ser "como en X", *cuando* se genera el doc… |  | SyR-17 |
| StR-10 | *Dado* que hace falta información externa sobre un producto de referencia, *cuando* el age… |  | SyR-17 |
| StR-11 | *Dada* una funcionalidad del SRS, *cuando* el agente la construye, *entonces* existen prue… |  | SyR-18 |
| StR-13 | *Dado* que el agente terminó de construir el producto que el usuario pidió, *cuando* el us… |  | SyR-20 |
| StR-14 | *Dado* que el usuario respondió todo en el chat, *cuando* exporta un documento a DOCX u OD… |  | SyR-21 |
| StR-15 | *Dada* una versión publicada del plugin, *cuando* se analiza su código y se ejecuta, *ento… |  | SyR-23 |
| StR-19 | *Dado* que falla la exportación a DOCX, *cuando* el usuario pide el documento, *entonces* … |  | SyR-18, SyR-28 |
| StR-22 | *Dado* que el usuario delega una pregunta, *cuando* el agente responde por él, *entonces* … |  | SyR-12 |
| StR-23 | *Dado* que una prueba falla, *cuando* se informa al usuario, *entonces* recibe una explica… |  | SyR-22 |
| StR-25 | *Dado* que el agente llega a una pregunta, *cuando* abre la interfaz y el usuario responde… |  | SyR-33 |
| StR-26 | *Dado* que el usuario cierra la interfaz tras responder 3 de 7 preguntas, *cuando* el agen… |  | SyR-34 |
| StR-26 | *Dado* que la interfaz no carga, *cuando* el agente lo detecta, *entonces* informa al usua… |  | SyR-34 |
| StR-27 | *Dado* que el usuario eligió responder en el chat, *cuando* llega una pregunta, *entonces*… |  | SyR-35 |
| StR-27 | *Dado* que el usuario está respondiendo en la interfaz, *cuando* elige seguir en el chat, … |  | SyR-35 |
| StR-28 | *Dado* un producto con funcionalidades probadas, *cuando* el usuario abre el tablero, *ent… |  | SyR-36 |
| StR-29 | *Dado* que el producto se terminó, *cuando* el usuario abre el informe de seguridad, *ento… |  | SyR-37 |
| StR-29 | *Dado* que se encontró una clave escrita en el código, *cuando* se muestra el informe, *en… |  | SyR-37 |
| StR-30 | *Dados* un BRS y una StRS aprobados, *cuando* el agente genera la SyRS y la SRS, *entonces… |  | SyR-14, SyR-15 |
| StR-30 | *Dado* que el agente terminó la SyRS y la SRS, *cuando* el usuario las revisa, *entonces* … |  | SyR-14, SyR-15 |
| StR-31 | *Dado* que al equipo del usuario le falta Go, *cuando* inicia el plugin, *entonces* el age… |  | SyR-31 |
| StR-33 | *Dado* que la interfaz está abierta esperando respuestas, *cuando* el usuario escribe en e… |  | SyR-38 |
| SyR-01 | The system shall be distributed as a Claude Code plugin whose package passes the plugin va… | StR-01 | SwR-57, SwR-58 |
| SyR-02 | The system shall keep its logic in a host-independent helper program and Markdown skills, … | StR-01 | SwR-58, SwR-61 |
| SyR-03 | The system shall ask the user for a language before any other question of a session, store… | StR-02 | SwR-14, SwR-62 |
| SyR-04 | The system shall contain its own prompts, checklists, templates and internal instructions … | StR-02 | SwR-14 |
| SyR-05 | The system shall limit the questions of each interview phase (BRS and StRS) to 7 for a sma… | StR-03 | SwR-09 |
| SyR-06 | The system shall classify a project as large when it lasts 6 months or more or meets 3 or … | StR-03 | SwR-08 |
| SyR-07 | The system shall accept answers only in the forms single choice, multiple choice, scale, p… | StR-04 | SwR-11 |
| SyR-08 | The system shall refuse a question that contains a technical term unless it carries an ana… | StR-05 | SwR-12 |
| SyR-09 | The system shall present everything beyond the question budget, and everything not crucial… | StR-06, StR-03 | SwR-09, SwR-10 |
| SyR-10 | The system shall save every answer as it is given in the project folder and shall resume a… | StR-07 | SwR-01, SwR-02, SwR-60 |
| SyR-11 | The system shall report the current phase, the questions asked, the budget and the questio… | StR-08 | SwR-03 |
| SyR-12 | The system shall let the user delegate any question to the agent, shall record the agent's… | StR-22 | SwR-13, SwR-62 |
| SyR-13 | The system shall instruct the agent, through a skill, to explain one idea at a time, with … | StR-32 | SwR-15 |
| SyR-14 | The system shall provide templates for the four documents and shall let the agent generate… | StR-30 | SwR-21, SwR-22 |
| SyR-15 | The system shall require, after the SyRS and the SRS are written, that the agent asks the … | StR-30 | SwR-05, SwR-22 |
| SyR-16 | The system shall deliver to the building agent a context made only of documents whose phas… | StR-09 | SwR-07 |
| SyR-17 | The system shall require, for each reference product, that permission to search was asked … | StR-10 | SwR-23 |
| SyR-18 | The system shall require Given / When / Then acceptance criteria for every software requir… | StR-11, StR-19 | SwR-20, SwR-38 |
| SyR-19 | The system shall let the user check in plain language that what was built matches what the… | StR-12 | SwR-35 |
| SyR-20 | The system shall make the agent ask, when the product is finished, whether the user wants … | StR-13 | SwR-42 |
| SyR-21 | The system shall export every document as DOCX (default), ODT or Markdown, with diagrams t… | StR-14 | SwR-43, SwR-44, SwR-45, SwR-46, SwR-47 |
| SyR-22 | The system shall require that a failing test is recorded with an explanation in plain lang… | StR-23 | SwR-37 |
| SyR-23 | The system shall make no outgoing network connection, shall listen only on the loopback ad… | StR-15 | SwR-24, SwR-25, SwR-26, SwR-27, SwR-49, SwR-50 |
| SyR-24 | The system shall let anyone verify it without trusting it: readable source, a command that… | StR-16 | SwR-50, SwR-52, SwR-53 |
| SyR-25 | The system shall ship only readable source with no compiled program, and shall build its h… | StR-17 | SwR-51, SwR-54 |
| SyR-26 | The system shall warn the user when the project involves personal data and shall recommend… | StR-18 | SwR-16 |
| SyR-27 | The system shall show, before the user starts, which files it writes and where, what it re… | StR-16 | SwR-53 |
| SyR-28 | The system shall never lose the user's progress when a component fails, shall recover the … | StR-19 | SwR-01, SwR-48 |
| SyR-29 | The system shall complete its own operations within fixed limits: a state read or write in… | StR-20 | SwR-59 |
| SyR-30 | The system shall be designed first for people without technical training, with a visual in… | StR-21 | SwR-63 |
| SyR-31 | The system shall detect a missing or too old Go toolchain (minimum version 1.22), report i… | StR-31 | SwR-55, SwR-56 |
| SyR-32 | The system shall offer a minimalist and accessible local web page for answering questions … | StR-24 | SwR-27, SwR-33 |
| SyR-33 | The system shall let the agent open the interface itself and receive the answers when the … | StR-25 | SwR-28 |
| SyR-34 | The system shall detect that the interface never loaded or was closed before the end, keep… | StR-26 | SwR-29, SwR-30 |
| SyR-35 | The system shall let the user choose between interface and chat and change at any time wit… | StR-27 | SwR-31, SwR-32 |
| SyR-36 | The system shall show a traffic-light board that relates each thing the user asked for wit… | StR-28 | SwR-35, SwR-36, SwR-63 |
| SyR-37 | The system shall produce a plain-language report of the security and privacy risks covered… | StR-29 | SwR-39, SwR-40, SwR-41, SwR-63 |
| SyR-38 | The system shall let the user keep using the chat while the interface waits, and shall mak… | StR-33 | SwR-34 |
| SyR-39 | The system shall keep each later phase locked until the previous one has a passing checkli… | StR-09 | SwR-04, SwR-05, SwR-06 |
| SyR-40 | The system shall check that every requirement traces to an existing requirement one level … | StR-09 | SwR-17, SwR-18, SwR-19 |
| SwR-01 | The software shall store the project state in `.assistantengineer/state.json` using an ato… | SyR-10, SyR-28 |  |
| SwR-02 | The software shall resume at the first unanswered queued question with all earlier answers… | SyR-10 |  |
| SwR-03 | The software shall report the phase, the questions asked, the budget, the questions remain… | SyR-11 |  |
| SwR-04 | The software shall refuse to open a phase whose predecessor is not approved. | SyR-39 |  |
| SwR-05 | The software shall approve a phase only when it is awaiting approval, its checklist still … | SyR-39, SyR-15 |  |
| SwR-06 | The software shall fail the gate of a document that contains a pending marker in any suppo… | SyR-39 |  |
| SwR-07 | The software shall accept an attestation of a judgement item only with a known item id, a … | SyR-16 |  |
| SwR-08 | The software shall classify the project size with the rules of 6 months or more or 3 signa… | SyR-06 |  |
| SwR-09 | The software shall refuse a batch of new questions larger than the remaining budget of an … | SyR-05, SyR-09 |  |
| SwR-10 | The software shall not count assumptions against the question budget. | SyR-09 |  |
| SwR-11 | The software shall validate each answer against its question type and reject values outsid… | SyR-07 |  |
| SwR-12 | The software shall reject a question marked technical that lacks an analogy or a reason. | SyR-08 |  |
| SwR-13 | The software shall store a delegated answer with no value, let the agent record a value ma… | SyR-12 |  |
| SwR-14 | The software shall show the interface texts supplied in the language overlay instead of th… | SyR-03, SyR-04 |  |
| SwR-15 | The skills shall instruct the agent to explain one idea at a time with an example from the… | SyR-13 |  |
| SwR-16 | The software shall show a sensitive-data warning with the size classification when persona… | SyR-26 |  |
| SwR-17 | The software shall read requirements written in both the `**ID** (priority)` and the `**ID… | SyR-40 |  |
| SwR-18 | The software shall report a trace to a requirement that does not exist or that is not exac… | SyR-40 |  |
| SwR-19 | The software shall report a requirement with no requirement below it once the next documen… | SyR-40 |  |
| SwR-20 | The software shall report a software requirement that has no acceptance criteria. | SyR-18 |  |
| SwR-21 | The software shall embed a template for each of the four documents. | SyR-14 |  |
| SwR-22 | The skills shall instruct the agent to generate the SyRS and the SRS from the approved doc… | SyR-14, SyR-15 |  |
| SwR-23 | The software shall include in the BRS checklist an item requiring permission before search… | SyR-17 |  |
| SwR-24 | The software shall listen only on 127.0.0.1. | SyR-23 |  |
| SwR-25 | The software shall answer 403 to every request that lacks the session cookie, including th… | SyR-23 |  |
| SwR-26 | The software shall reject requests with a foreign Host, a foreign Origin, a missing X-AE h… | SyR-23 |  |
| SwR-27 | The software shall serve every page with a content security policy that allows only its ow… | SyR-23, SyR-32 |  |
| SwR-28 | The software shall store each answer in the project state when it is submitted and return … | SyR-33 |  |
| SwR-29 | The software shall report the interface as closed, with the answers kept and the remaining… | SyR-34 |  |
| SwR-30 | The software shall report that the page was never opened when no page loads within the loa… | SyR-34 |  |
| SwR-31 | The software shall switch to chat mode on request of the user while keeping every answer. | SyR-35 |  |
| SwR-32 | The software shall not open the interface while the project is in chat mode. | SyR-35 |  |
| SwR-33 | The interface shall use only its own files, adapt to light and dark, work with the keyboar… | SyR-32 |  |
| SwR-34 | The software shall wait for the user as a separate local process that makes no model reque… | SyR-38 |  |
| SwR-63 | The interface shall offer a board page and a security page next to the questions, both rea… | SyR-30, SyR-36, SyR-37 |  |
| SwR-35 | The software shall compute, for each stakeholder need, a status of pass, fail or pending f… | SyR-36, SyR-19 |  |
| SwR-36 | The software shall mark a need pending when no test covers it. | SyR-36 |  |
| SwR-37 | The software shall refuse to record a failing test without a plain-language explanation, a… | SyR-22 |  |
| SwR-38 | The software shall refuse the `done` command while any test fails or any software requirem… | SyR-18 |  |
| SwR-39 | The software shall report a secret found in code only by file, line and kind, never by val… | SyR-37 |  |
| SwR-40 | The software shall report every risk it cannot check automatically as pending until the ag… | SyR-37 |  |
| SwR-41 | The software shall ignore obvious placeholders and settings read from the environment, and… | SyR-37 |  |
| SwR-42 | The software shall tell the agent, when the product is finished, to ask the user whether t… | SyR-20 |  |
| SwR-43 | The software shall draw a diagram from the text format into a well-formed SVG and a PNG, h… | SyR-21 |  |
| SwR-44 | The software shall draw Latin letters with accents in the PNG and report the characters it… | SyR-21 |  |
| SwR-45 | The software shall export a document to DOCX with headings, lists, tables and its diagrams… | SyR-21 |  |
| SwR-46 | The software shall export a document to ODT with the mimetype entry first and uncompressed… | SyR-21 |  |
| SwR-47 | The software shall export a document to Markdown with each diagram block replaced by an im… | SyR-21 |  |
| SwR-48 | The software shall write Markdown with a warning when DOCX or ODT cannot be written, keepi… | SyR-28 |  |
| SwR-49 | The software shall never download an image; web addresses in documents are reported and sk… | SyR-23 |  |
| SwR-50 | The software shall flag in its own source any outgoing network call, any listener not boun… | SyR-23, SyR-24 |  |
| SwR-51 | The software shall flag any compiled program or unexpected executable file in the plugin f… | SyR-25 |  |
| SwR-52 | The software shall compute SHA-256 fingerprints of every source file and report changed, e… | SyR-24 |  |
| SwR-53 | The software shall provide `transparency` and `verify` commands that print what it writes … | SyR-24, SyR-27 |  |
| SwR-54 | The launcher shall compile the helper offline from the source into a cache folder outside … | SyR-25 |  |
| SwR-55 | The launcher shall print a JSON message and exit with code 10 when Go is missing, without … | SyR-31 |  |
| SwR-56 | The software shall report in `doctor` whether the project folder is writable and a browser… | SyR-31 |  |
| SwR-57 | The program version shall equal the version in the plugin and marketplace manifests. | SyR-01 |  |
| SwR-58 | The plugin package shall pass `claude plugin validate`. | SyR-01, SyR-02 |  |
| SwR-59 | The software shall meet the speed targets of the system requirement on a typical laptop. | SyR-29 |  |
| SwR-60 | The session-start hook shall stay silent outside a project and remind the agent inside one… | SyR-10 |  |
| SwR-61 | The software shall answer an unknown command with a usage error and list the commands in `… | SyR-02 |  |
| SwR-62 | The software shall carry the sizing, interview and translation guidance in skills so the a… | SyR-03, SyR-12 |  |
