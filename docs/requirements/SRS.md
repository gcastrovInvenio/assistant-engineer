# Especificación de Requisitos de Software (SRS): assistantengineer

11 de diciembre de 2026 · Guillermo · Versión 0.2

El software debe guardar el progreso del usuario, revisar la calidad de los documentos, generar diagramas y exportaciones, y entregar las preguntas en una página local (o como formulario en el chat si la página no está disponible), sin conexión hacia fuera del equipo y con un único puerto local, en 127.0.0.1, abierto solo mientras hay preguntas.

## 1. Introducción

**Propósito.** Este documento especifica lo que debe hacer el software de assistantengineer, con detalle suficiente para construirlo y probarlo. Cada requisito se deriva de un requisito del sistema (SyRS v0.2) y lleva sus criterios de aceptación.

**Alcance.** El software es el núcleo en Go (`cmd/assistantengineer` e `internal/*`), los archivos de empaquetado para Claude Code (`.claude-plugin/`, `commands/`, `skills/`, `hooks/`) y para Codex (`.codex-plugin/`, `.agents/`, `hooks/codex-hooks.json`). Los documentos de requisitos del usuario viven en `requirements/` y su estado en `.assistantengineer/state.json`.

**Página local de preguntas (14 de diciembre de 2026).** Se añaden SwR-094 a SwR-108. Se reescriben SwR-054, SwR-060 y SwR-081: el plugin ya no usa `queue --file` (formato JSON retirado) y solo el paquete `internal/ui` puede abrir un puerto, en 127.0.0.1. Decisiones D1 a D19 del plan y ADR 0017.

**Soporte para Codex (12 de diciembre de 2026).** Se añaden SwR-090 a SwR-093 (empaquetado de Codex, guía neutral, compilación dentro del proyecto y aviso de inicio). El alcance incluye ahora `.codex-plugin/`, `.agents/` y `hooks/codex-hooks.json`.

**Cambios respecto a la v0.1 (primera prueba de uso, 11 de diciembre de 2026).** Se retira la interfaz web local y la API HTTP y con ellas los requisitos **SwR-051, SwR-052, SwR-053, SwR-064, SwR-067, SwR-068, SwR-069, SwR-070, SwR-071, SwR-072 y SwR-077**. Se eliminaron del documento (los comprobadores de conformidad exigen una prueba por cada id presente) y sus ids no se reutilizan; esta lista es el registro de su retirada. Se reescriben SwR-021, SwR-024 y SwR-073 (el tablero ya no se sirve por HTTP) y se añaden los SwR-081 a SwR-089. Se acota la regla de las preguntas de tamaño (SwR-082): lista cerrada de seis ids y migración de proyectos antiguos sin perder respuestas.

**Nota sobre esta versión.** Documento reconstruido el 9 de diciembre de 2026 a partir de la SyRS v0.1, el StRS v0.2 y el código existente. Los valores de la sección 6 fueron propuestos en la reconstrucción y confirmados por el autor el 9 de diciembre de 2026.

## 2. Glosario

| Término | Significado |
| --- | --- |
| Núcleo | El programa `assistantengineer`, escrito en Go. |
| Fase | Una de BRS, StRS, SyRS, SRS. |
| Lista de comprobación | Conjunto de puntos que una fase debe cumplir; cada punto es automático o lo atestigua el agente. |
| Suposición | Respuesta no dada por el usuario (propuesta o delegada), siempre visible y corregible. |
| Estado | Contenido de `.assistantengineer/state.json`. |
| Equipo de referencia | Equipo de 2 núcleos y 4 GB de memoria usado para medir tiempos. |

## 3. Interfaces y datos

### 3.1 Comandos del núcleo

Todos los comandos escriben su resultado en JSON por la salida estándar. Códigos de salida: 0 correcto, 2 uso incorrecto, 3 requiere autorización, 4 idioma no elegido, 5 incumple una condición (fase bloqueada, producto no terminado, documentos no aprobados), 6 error interno.

| Comando | Función |
| --- | --- |
| `doctor [--install --approved]` | Comprueba Go 1.22 o superior; instala solo con `--approved`. |
| `init --language <código> [--name <nombre>]` | Crea el proyecto en su carpeta (snake_case). |
| `set <language\|project\|idea> <valor>` | Guarda un dato del estado. |
| `classify --months N --signals a,b` / `confirm size [--override tamaño]` | Calcula y confirma el tamaño. |
| `status` | Fase, preguntas respondidas y restantes, pregunta actual, avisos. |
| `questions add\|list\|show\|update\|archive\|publish\|done\|repair` / `answers` | Crea y publica una ronda en formato compacto, la consulta, la corrige, la archiva, marca que no hay más y devuelve las respuestas de una ronda. |
| `next` / `answer set` | Entrega la siguiente pregunta en el chat y registra la respuesta (respaldo cuando la página no está disponible). |
| `ui serve` / `ui texts get\|set` | Sirve la página de preguntas (lo lanza `questions publish`) y guarda la traducción de sus textos. |
| `hook stop` / `mcp` | Esperan la ronda del usuario y avisan al agente con un texto fijo. |
| `check <fase>` / `attest <fase> <punto> pass\|fail` | Ejecuta la lista de comprobación. |
| `approve <fase>` | Aprueba una fase y abre la siguiente. |
| `open <fase>` | Intenta abrir una fase. |
| `generate <syrs\|srs>` | Prepara la generación de la SyRS o la SRS. |
| `decision add` | Registra una decisión explicada al usuario. |
| `reference add\|grant\|deny\|note` | Gestiona un producto de referencia. |
| `context` / `build` / `done` | Contexto de construcción, inicio y cierre de la construcción. |
| `board [summary]` / `board record` / `report` | Tablero de pruebas, resumen e informe de seguridad. |
| `export --format docx\|odt\|md` | Exporta los documentos. |
| `transparency` / `verify` | Archivos que se crearán y verificación de huellas. |

### 3.2 Interfaz local (retirada en la v0.2)

El único puerto que abre el software es el de la página de preguntas: escucha en 127.0.0.1 con un puerto que elige el sistema, solo mientras hay preguntas abiertas, y lo sirve únicamente el paquete `internal/ui`. Si la página no se puede iniciar, las preguntas se hacen como formulario en el chat.

### 3.3 Estructura del estado

`state.json` contiene: `schemaVersion`, `language`, `project`, `idea`, `size` (nulo hasta confirmarse), `mode` (siempre `chat`), `phases` (por fase: `status` con valores `locked`, `open`, `awaiting_approval`, `approved`; `attestations`; `gatePassed`; `approvalAskedAt`; `approvedAt`; `approvalQuote`), `answers` (por pregunta: `value`, `source` con valores `user`, `delegated`, `assumption`, `answeredAt`), `decisions`, `references` y `personalData`. Se escribe de forma atómica con copia de respaldo `state.json.bak`.

### 3.4 Formato de los documentos de requisitos

Cada requisito es una viñeta que empieza con un identificador en negrita y su prioridad: `- **SwR-012** (Debe) texto`. Siguen `- Trace: <identificadores>` y, en la SRS, `- Acceptance:` con sublíneas Dado-Cuando-Entonces. Las etiquetas `Trace:` y `Acceptance:` no se traducen.

## 4. Requisitos de software

### 4.1 Estructura, distribución y requisitos previos

- **SwR-001** (Debe) El repositorio separa el núcleo (`internal/*`) de la capa de plataforma (`.claude-plugin/`, `commands/`, `skills/`, `hooks/`), y ningún paquete de `internal/*` importa ni lee archivos de la capa de plataforma.
  - Trace: SyR-001, SyR-002
  - Acceptance:
    - Dado el código fuente, cuando se ejecuta la prueba de dependencias, entonces ningún paquete de `internal/*` referencia archivos de la capa de plataforma.
- **SwR-002** (Debe) Un script de verificación (`scripts/check-source-only`) falla si el repositorio contiene archivos con cabecera de ejecutable (ELF, Mach-O o PE) o líneas de código de más de 500 caracteres.
  - Trace: SyR-003
  - Acceptance:
    - Dado un repositorio con un ejecutable añadido, cuando se ejecuta el script, entonces termina con error y nombra el archivo.
- **SwR-003** (Debe) `go.mod` declara `go 1.22` y ninguna dependencia externa, y el núcleo compila sin acceso a la red.
  - Trace: SyR-004
  - Acceptance:
    - Dado un equipo sin conexión y con Go 1.22, cuando se ejecuta `go build ./...`, entonces la compilación termina sin errores.
- **SwR-004** (Debe) El comando `doctor` informa en JSON si Go está presente y su versión, y, cuando falta o es inferior a 1.22, incluye una razón en lenguaje llano y la acción necesaria.
  - Trace: SyR-005
  - Acceptance:
    - Dado un equipo sin Go, cuando se ejecuta `doctor`, entonces el resultado indica `ok: false`, qué falta y por qué importa.
- **SwR-005** (Debe) El comando `doctor --install` sin la bandera `--approved` no cambia nada, muestra qué instalaría y termina con código 3.
  - Trace: SyR-006
  - Acceptance:
    - Dado que el usuario no ha autorizado la instalación, cuando se ejecuta `doctor --install`, entonces no se instala nada y el código de salida es 3.

### 4.2 Idioma

- **SwR-006** (Debe) Mientras `language` no esté guardado en el estado, todo comando que produzca texto para el usuario termina con código 4 y la indicación de preguntar primero el idioma.
  - Trace: SyR-007
  - Acceptance:
    - Dado un proyecto nuevo, cuando se ejecuta `ask` antes de `set language`, entonces el código de salida es 4 y no se muestra ninguna pregunta.
- **SwR-007** (Debe) Los archivos de `checklists/`, `templates/`, `skills/` y `commands/` y los mensajes del código están escritos en inglés; el texto para el usuario se compone en tiempo de ejecución en el idioma elegido.
  - Trace: SyR-008
  - Acceptance:
    - Dado el repositorio, cuando un revisor inspecciona esas carpetas, entonces todo el texto está en inglés.

### 4.3 Fases y lista de comprobación

- **SwR-008** (Debe) Al crear el estado, solo la fase BRS está `open` y las demás están `locked`, y una fase pasa a `open` únicamente cuando la anterior está `approved`.
  - Trace: SyR-009, SyR-010
  - Acceptance:
    - Dado un proyecto nuevo, cuando se consulta `status`, entonces BRS está `open` y StRS, SyRS y SRS están `locked`.
- **SwR-009** (Debe) El comando `open <fase>` sobre una fase `locked` no cambia el estado y termina con código 5 y la razón `phase-locked`.
  - Trace: SyR-009
  - Acceptance:
    - Dado que la StRS no está aprobada, cuando se ejecuta `open syrs`, entonces el código de salida es 5 y la SyRS sigue `locked`.
- **SwR-010** (Debe) El comando `check <fase>` calcula los puntos automáticos de `checklists/<fase>.json`, incorpora las atestaciones del agente y deja `gatePassed` en verdadero solo si todos los puntos pasan.
  - Trace: SyR-011
  - Acceptance:
    - Dado un documento con todos sus puntos automáticos correctos y una atestación `fail`, cuando se ejecuta `check`, entonces `gatePassed` es falso.
- **SwR-011** (Debe) El resultado de `check` lista cada punto fallido con su identificador, la línea del documento cuando exista y la causa, y el punto de atestación sin atestar cuenta como fallido.
  - Trace: SyR-012
  - Acceptance:
    - Dado un requisito sin línea `Trace:`, cuando se ejecuta `check`, entonces el resultado nombra ese requisito, su línea y la causa `missing-trace`.
- **SwR-012** (Debe) El comando `approve <fase>` solo se acepta si `gatePassed` es verdadero y existe una pregunta de aprobación registrada con la cita textual del usuario; en ese caso marca la fase `approved` y abre la siguiente.
  - Trace: SyR-010, SyR-027
  - Acceptance:
    - Dado que la lista de comprobación pasó y el usuario aprobó, cuando se ejecuta `approve`, entonces la fase queda `approved` y la siguiente `open`.
    - Dado que la lista no pasó, cuando se ejecuta `approve`, entonces el código de salida es 5 y nada cambia.
- **SwR-013** (Debe) Para la SyRS y la SRS, el comando `approve` exige que el estado registre que el agente preguntó al usuario si revisó los documentos y si desea aprobarlos o pedir cambios.
  - Trace: SyR-027
  - Acceptance:
    - Dado que el agente no registró esa pregunta, cuando se ejecuta `approve srs`, entonces el código de salida es 5 y la razón es `approval-not-asked`.

### 4.4 Tamaño y límite de preguntas

- **SwR-014** (Debe) El comando `classify` devuelve `large` si `months` ≥ 6 o el número de señales ≥ 3, `medium` si no y `months` > 3, y `small` en los demás casos, junto con la lista de reglas que se aplicaron.
  - Trace: SyR-013
  - Acceptance:
    - Dado 6 meses y 0 señales, cuando se clasifica, entonces el resultado es `large`.
    - Dado 4 meses y 1 señal, cuando se clasifica, entonces el resultado es `medium`.
    - Dado 3 meses y 2 señales, cuando se clasifica, entonces el resultado es `small`.
    - Dado 2 meses y 3 señales, cuando se clasifica, entonces el resultado es `large`.
- **SwR-015** (Debe) El tamaño queda sin valor en el estado hasta que `confirm size` lo guarda, con la clasificación calculada o con `--override`, y mientras no esté confirmado `ask` no presenta preguntas de la StRS.
  - Trace: SyR-014
  - Acceptance:
    - Dado que se calculó el tamaño pero no se confirmó, cuando se ejecuta `ask` en la StRS, entonces el código de salida es 5 y la razón es `size-not-confirmed`.
- **SwR-016** (Debe) El software limita las preguntas de cada fase de entrevista a 7 (pequeño), 10 (mediano) y 20 (grande), con 15 como objetivo en proyectos grandes, y rechaza una pregunta que supere el límite con la razón `limit-reached`.
  - Trace: SyR-015
  - Acceptance:
    - Dado un proyecto pequeño con 7 preguntas respondidas en la StRS, cuando el agente intenta presentar una octava, entonces el software la rechaza con `limit-reached`.
- **SwR-017** (Debe) Cuando se alcanza el límite, el software guarda cada duda pendiente como respuesta con origen `assumption` y la fase puede completarse sin más preguntas.
  - Trace: SyR-016
  - Acceptance:
    - Dado que se alcanzó el límite con 2 dudas pendientes, cuando se ejecuta `status`, entonces las 2 aparecen como suposiciones visibles y la fase no está bloqueada.

### 4.5 Entrevista

- **SwR-018** (Debe) Cada pregunta tiene tipo `single`, `multi`, `scale`, `points` o `short`; el software rechaza cualquier otro tipo y cualquier respuesta `short` de más de 200 caracteres con la causa `answer-too-long`.
  - Trace: SyR-017
  - Acceptance:
    - Dada una respuesta corta de 201 caracteres, cuando se envía, entonces el software la rechaza con `answer-too-long` y no la guarda.
- **SwR-019** (Debe) Toda pregunta marcada `technical` debe incluir `analogy` y `why`; el software rechaza la que no los trae con la causa `missing-analogy`.
  - Trace: SyR-019
  - Acceptance:
    - Dada una pregunta técnica sin analogía, cuando se registra, entonces el software la rechaza con `missing-analogy`.
- **SwR-020** (Debe) Toda pregunta incluye `crucial` con una razón de arquitectura; el software guarda como suposición, y no como pregunta, toda propuesta sin esa marca.
  - Trace: SyR-018
  - Acceptance:
    - Dada una propuesta sin marca `crucial`, cuando se registra, entonces queda guardada como suposición y no se presenta como pregunta.
- **SwR-021** (Debe) Cada pregunta se presenta con la opción "decide tú"; al elegirla, el software exige que el agente indique el valor elegido y lo guarda con origen `delegated`, visible en `status`.
  - Trace: SyR-021
  - Acceptance:
    - Dado que el usuario delega una pregunta, cuando el agente registra su valor, entonces la respuesta aparece con origen `delegated`.
- **SwR-022** (Debe) Cuando el usuario corrige una respuesta con origen `assumption` o `delegated`, el software guarda el nuevo valor con origen `user`.
  - Trace: SyR-021
  - Acceptance:
    - Dada una respuesta delegada, cuando el usuario envía otro valor, entonces el origen pasa a `user` y el valor nuevo reemplaza al anterior.
- **SwR-023** (Debe) Cada pregunta puede incluir un campo `detail` que el software no muestra hasta que el usuario lo pide, y el texto de cada explicación lleva una sola idea, su ejemplo del proyecto y su porqué.
  - Trace: SyR-020
  - Acceptance:
    - Dada una pregunta con `detail`, cuando se muestra, entonces el detalle no aparece hasta que el usuario pulsa "más detalle".
- **SwR-024** (Debería) `status` muestra la fase en curso, las preguntas respondidas y las que faltan, calculadas con el límite de su tamaño.
  - Trace: SyR-022
  - Acceptance:
    - Dado un proyecto mediano con 4 preguntas respondidas, cuando se consulta `status`, entonces muestra 4 respondidas y 6 restantes.
- **SwR-025** (Debe) El software escribe el estado en un archivo temporal, lo sincroniza a disco y lo renombra sobre `state.json`, y conserva la versión anterior en `state.json.bak`; cada respuesta se guarda antes de confirmar su recepción.
  - Trace: SyR-023, SyR-054
  - Acceptance:
    - Dado un corte de proceso durante la escritura, cuando se reabre el proyecto, entonces `state.json` es válido y contiene todas las respuestas confirmadas.
- **SwR-026** (Debe) Al reiniciar, `status` devuelve como pregunta actual la primera sin respuesta de la fase en curso, con las respuestas previas intactas.
  - Trace: SyR-023
  - Acceptance:
    - Dado que la sesión se cerró en la pregunta 4 de la StRS, cuando se reabre, entonces la pregunta actual es la 4 y las respuestas 1 a 3 siguen guardadas.
- **SwR-027** (Debe) El estado contiene los campos descritos en la sección 3.3, entre ellos idioma, proyecto, tamaño, fase, respuestas con origen, atestaciones, aprobación y canal, y lleva un número de versión de esquema.
  - Trace: SyR-024
  - Acceptance:
    - Dado un estado recién guardado, cuando se valida contra el esquema, entonces contiene todos los campos y `schemaVersion` es 1.
- **SwR-028** (Debe) Si `state.json` no es válido, el software lo restaura desde `state.json.bak`, avisa al usuario en lenguaje llano y no pierde respuestas confirmadas.
  - Trace: SyR-054
  - Acceptance:
    - Dado un `state.json` truncado y un respaldo válido, cuando se ejecuta `status`, entonces se restaura el respaldo y el resultado incluye el aviso `state-restored`.

### 4.6 Generación de la SyRS y la SRS

- **SwR-029** (Debe) `generate syrs` y `generate srs` solo se aceptan cuando la fase anterior está `approved`, no crean preguntas de entrevista y devuelven al agente la plantilla del documento junto con los requisitos del nivel superior.
  - Trace: SyR-025
  - Acceptance:
    - Dados un BRS y una StRS aprobados, cuando se ejecuta `generate syrs`, entonces el resultado incluye los requisitos de la StRS y ninguna pregunta.
- **SwR-030** (Debe) `decision add` registra una decisión con descripción en lenguaje llano, opciones, el resultado de cada opción, la opción elegida y su razón, y rechaza toda opción sin descripción de resultado.
  - Trace: SyR-026
  - Acceptance:
    - Dada una opción descrita solo con un concepto técnico y sin resultado, cuando se registra, entonces el software la rechaza con `missing-outcome`.
- **SwR-031** (Debe) El analizador de documentos reporta como error todo requisito sin identificador, prioridad, línea `Trace:` (o `Acceptance:` en la SRS), con texto vacío, o con un marcador de "por definir" o un campo de plantilla sin rellenar.
  - Trace: SyR-028
  - Acceptance:
    - Dado un requisito con el texto "por definir", cuando se analiza el documento, entonces se reporta `pending-marker` con su línea.
- **SwR-032** (Debe) El analizador comprueba que cada identificador de `Trace:` exista en el documento del nivel superior y que cada requisito del nivel superior esté cubierto por al menos uno del nivel actual.
  - Trace: SyR-011, SyR-028
  - Acceptance:
    - Dado un requisito de la StRS sin ningún requisito de la SyRS que lo cubra, cuando se ejecuta `check syrs`, entonces se reporta `uncovered` con su identificador.
- **SwR-033** (Debería) El analizador advierte, sin bloquear, sobre palabras vagas (lista en `internal/reqdoc/lint.go`) en el texto de un requisito.
  - Trace: SyR-011
  - Acceptance:
    - Dado un requisito que contiene "intuitivo", cuando se analiza, entonces se reporta una advertencia `vague-word` con su línea.

### 4.7 Productos de referencia, datos personales y contexto

- **SwR-034** (Debe) `reference add` crea el producto de referencia con estado `permission-pending`; `reference note` solo guarda información externa si el estado es `granted`, y `reference deny` conserva la función sin información externa.
  - Trace: SyR-029
  - Acceptance:
    - Dado un producto de referencia sin permiso, cuando se ejecuta `reference note`, entonces el software lo rechaza con `permission-required`.
- **SwR-035** (Debe) Todo requisito que declare una referencia (`Reference: X`) exige un apartado de X con los encabezados "Cómo funciona", "Qué se adapta" y "Qué se descarta"; el analizador reporta `missing-reference-section` si falta alguno.
  - Trace: SyR-030
  - Acceptance:
    - Dado un requisito "como en X" sin el apartado "Qué se descarta", cuando se analiza, entonces se reporta `missing-reference-section`.
- **SwR-036** (Debe) Cuando una respuesta indica datos personales, el software marca `personalData` en el estado y `status` incluye el aviso `personal-data` con la sugerencia de importar el documento legal de protección de datos del país del usuario; el software no incluye texto de ninguna ley.
  - Trace: SyR-031
  - Acceptance:
    - Dada una respuesta "sí, guardo correos de clientes", cuando se consulta `status`, entonces aparece el aviso `personal-data` con la sugerencia.
- **SwR-037** (Debe) Con `personalData` activo, la lista de la SyRS no permite omitir los puntos de seguridad, privacidad, retención y control de acceso.
  - Trace: SyR-032
  - Acceptance:
    - Dado `personalData` activo, cuando se atesta `arch-privacy` como omitido, entonces `check syrs` falla con `privacy-required`.
- **SwR-038** (Debe) `context` y `build` generan el contexto único de construcción (requisitos, decisiones con su razón, suposiciones y prioridades de los cuatro documentos) solo si las cuatro fases están `approved`; en otro caso terminan con código 5 y la razón `documents-not-approved`.
  - Trace: SyR-033
  - Acceptance:
    - Dado que la SRS no está aprobada, cuando se ejecuta `build`, entonces el código de salida es 5.
    - Dados los cuatro documentos aprobados, cuando se ejecuta `context`, entonces el resultado incluye requisitos, decisiones, suposiciones y prioridades.

### 4.8 Pruebas y validación del producto del usuario

- **SwR-039** (Debe) El analizador exige que cada línea de `Acceptance:` de la SRS contenga, en ese orden, las tres partes Dado, Cuando y Entonces (o sus equivalentes en el idioma elegido).
  - Trace: SyR-034
  - Acceptance:
    - Dado un criterio sin la parte "Entonces", cuando se analiza, entonces se reporta `acceptance-not-gwt` con su línea.
- **SwR-040** (Debe) El software lee `requirements/tests.json`, que asigna pruebas a cada requisito de software, y marca como incumplido el punto `one-test-per-requirement` si algún requisito no tiene al menos una prueba.
  - Trace: SyR-035
  - Acceptance:
    - Dado un requisito sin pruebas en `tests.json`, cuando se ejecuta `check srs`, entonces el punto falla y nombra el requisito.
- **SwR-041** (Debe) `board record --test T --result pass|fail` guarda el resultado de una prueba, y el estado de cada requisito es `pass` si todas sus pruebas pasaron, `fail` si alguna falló y `pending` si ninguna se ejecutó.
  - Trace: SyR-036, SyR-066
  - Acceptance:
    - Dado un requisito con dos pruebas, una `pass` y una `fail`, cuando se consulta `board`, entonces su estado es `fail`.
- **SwR-042** (Debe) `done` termina con código 5 y la lista de requisitos no cumplidos mientras alguno esté en `fail` o `pending`, y solo marca el producto como terminado cuando todos están en `pass`.
  - Trace: SyR-036
  - Acceptance:
    - Dado un requisito en `fail`, cuando se ejecuta `done`, entonces el código de salida es 5 y el producto no se marca como terminado.
- **SwR-043** (Debe) `board record --result fail` exige un texto `plain` que explique sin tecnicismos qué ocurre, y el tablero muestra ese texto junto con el aviso de que el producto aún no está terminado y, cuando exista, un diagrama.
  - Trace: SyR-037
  - Acceptance:
    - Dado un fallo registrado sin `plain`, cuando se envía, entonces el software lo rechaza con `missing-plain-explanation`.
- **SwR-044** (Debe) Cuando `done` tiene éxito, `status` devuelve la acción pendiente `offer-results`, y el comando `show` solo ejecuta el producto después de `results accept` registrado con la respuesta del usuario.
  - Trace: SyR-038
  - Acceptance:
    - Dado que `done` tuvo éxito, cuando se ejecuta `show` sin `results accept`, entonces el código de salida es 3.
- **SwR-045** (Debería) `board summary` devuelve, para cada cosa que el usuario pidió, una línea en lenguaje llano con lo pedido, lo construido y el estado.
  - Trace: SyR-039
  - Acceptance:
    - Dado un producto con 5 funciones pedidas, cuando se ejecuta `board summary`, entonces devuelve 5 líneas con pedido, construido y estado.

### 4.9 Exportación y diagramas

- **SwR-046** (Debe) `export` acepta los formatos `docx`, `odt` y `md`, usa `docx` cuando no se indica ninguno e informa al agente de que debe preguntar el formato al usuario.
  - Trace: SyR-040
  - Acceptance:
    - Dado que no se indica formato, cuando se ejecuta `export`, entonces genera DOCX e incluye la indicación de preguntar el formato.
- **SwR-047** (Debe) El generador de diagramas (`internal/diagram`) produce SVG y PNG a partir de una descripción textual, sin importar librerías externas ni abrir conexiones, para los tipos flujo de fases, trazabilidad, arquitectura y estado de las pruebas.
  - Trace: SyR-041
  - Acceptance:
    - Dado un equipo sin conexión, cuando se solicita un diagrama de cada tipo, entonces se generan los cuatro en SVG y PNG.
- **SwR-048** (Debe) La exportación a DOCX y ODT incrusta los diagramas como imágenes PNG dentro del archivo, sin enlaces externos.
  - Trace: SyR-042
  - Acceptance:
    - Dado un documento con un diagrama, cuando se exporta a DOCX, entonces el archivo contiene la imagen y ninguna referencia a una dirección externa.
- **SwR-049** (Debe) La exportación incluye los diagramas del documento independientemente del canal en el que el usuario respondió.
  - Trace: SyR-042
  - Acceptance:
    - Dado que el usuario respondió todo en el chat, cuando exporta a ODT, entonces el documento incluye sus diagramas.
- **SwR-050** (Debe) Si la exportación a DOCX u ODT falla, el software escribe el documento en Markdown, devuelve el aviso `export-fallback` con código de salida 0 y no modifica el estado.
  - Trace: SyR-043, SyR-054
  - Acceptance:
    - Dado un fallo al generar DOCX, cuando se ejecuta `export`, entonces se entrega un archivo Markdown, aparece `export-fallback` y las respuestas siguen intactas.

### 4.10 Seguridad y confianza

- **SwR-054** (Debe) Una prueba automática analiza los imports y las llamadas de red del código fuente y falla si encuentra cualquier conexión saliente, cualquier escucha de puertos fuera de `internal/ui` (o en una dirección distinta de 127.0.0.1 con puerto del sistema) o cualquier envío de telemetría.
  - Trace: SyR-047, SyR-051
  - Acceptance:
    - Dado el código fuente de una versión, cuando se ejecuta la prueba `TestNoOutbound`, entonces pasa; y si se añade una llamada `http.Get` a una dirección externa, entonces falla.
- **SwR-055** (Debe) Toda escritura y lectura de archivos resuelve la ruta a su forma absoluta y la rechaza con `path-outside-project` si queda fuera de la carpeta del proyecto, incluidos los enlaces simbólicos que apunten fuera.
  - Trace: SyR-048
  - Acceptance:
    - Dada una ruta `../fuera.txt`, cuando el software intenta escribirla, entonces la rechaza con `path-outside-project`.
- **SwR-056** (Debe) `transparency` lista los archivos y carpetas que el software creará, con su ruta, antes de crear ninguno.
  - Trace: SyR-049
  - Acceptance:
    - Dado un proyecto nuevo, cuando se ejecuta `transparency`, entonces lista `.assistantengineer/state.json` y `requirements/` y no crea ningún archivo.
- **SwR-057** (Debe) Un script de publicación genera `SHA256SUMS` con la huella de cada archivo fuente, y `verify` recalcula las huellas de los archivos instalados y reporta los que difieren.
  - Trace: SyR-050
  - Acceptance:
    - Dado un archivo fuente modificado tras la publicación, cuando se ejecuta `verify`, entonces reporta ese archivo como distinto.
- **SwR-058** (Debe) El flujo de integración continua (`.github/`) ejecuta en cada versión las pruebas públicas de loopback, de rechazo sin código de sesión y de ausencia de conexiones salientes, y bloquea la publicación si alguna falla.
  - Trace: SyR-051
  - Acceptance:
    - Dada una versión que escucha en 0.0.0.0, cuando corre el flujo, entonces falla y no se publica.
- **SwR-059** (Debe) El repositorio incluye `SECURITY.md` en lenguaje llano con tres secciones: qué hace el plugin, qué archivos escribe y qué no puede controlar.
  - Trace: SyR-052
  - Acceptance:
    - Dado el repositorio, cuando se abre `SECURITY.md`, entonces contiene las tres secciones y menciona que el proveedor de modelo del agente queda fuera de su control.
- **SwR-060** (Debe) El manifiesto del plugin declara solo permisos de lectura y escritura sobre la carpeta del proyecto y ninguna otra; no declara ningún servidor de red.
  - Trace: SyR-053
  - Acceptance:
    - Dado el manifiesto, cuando se revisa, entonces no declara ningún otro permiso.

### 4.11 Calidad de funcionamiento

- **SwR-061** (Debe) El punto de entrada captura todo error interno y todo pánico, deja el estado sin cambios, devuelve código 6 con un mensaje sin detalles del equipo y propone una alternativa (chat o Markdown).
  - Trace: SyR-054
  - Acceptance:
    - Dado un error forzado durante `export`, cuando termina el comando, entonces el código es 6, el estado no cambió y el mensaje propone una alternativa.
- **SwR-062** (Debe) `tests.json` del propio software asigna al menos una prueba automatizada a cada requisito de este documento, y la integración continua falla si algún requisito queda sin prueba o si alguna prueba falla.
  - Trace: SyR-055
  - Acceptance:
    - Dado un requisito de este documento sin prueba asignada, cuando corre la integración continua, entonces falla y nombra el requisito.
- **SwR-063** (Debe) Una prueba de rendimiento mide guardar una respuesta, leer el estado y calcular el progreso, y falla si el percentil 95 supera 200 ms en el equipo de referencia.
  - Trace: SyR-056
  - Acceptance:
    - Dadas 1000 repeticiones de guardar una respuesta, cuando se calcula el percentil 95, entonces es de 200 ms o menos.
- **SwR-065** (Debe) El analizador revisa un documento de 200 requisitos en 1 segundo o menos, y la exportación de un documento de 100 páginas termina en 10 segundos o menos, en el equipo de referencia.
  - Trace: SyR-058
  - Acceptance:
    - Dado un documento de 200 requisitos, cuando se ejecuta `check`, entonces termina en 1 segundo o menos.
    - Dado un documento de 100 páginas, cuando se exporta a DOCX, entonces termina en 10 segundos o menos.
- **SwR-066** (Debe) Ningún mensaje dirigido al usuario le pide ejecutar un comando de terminal; los comandos los ejecuta el agente.
  - Trace: SyR-059
  - Acceptance:
    - Dado el conjunto de mensajes del usuario del software, cuando se analizan, entonces ninguno contiene una instrucción de terminal dirigida al usuario.

### 4.12 Preguntas, tablero e informe en el chat

- **SwR-073** (Debe) `board --text` devuelve, por cada cosa pedida, el requisito, su prueba y su estado (`pass`, `fail` o `pending`) con color y con texto; si el producto terminó y el usuario aún no aceptó verlo, exige primero su respuesta (`results accept`).
  - Trace: SyR-066
  - Acceptance:
    - Dado un producto con funcionalidades probadas, cuando se pide el tablero, entonces cada cosa pedida aparece con el estado de su prueba.
- **SwR-074** (Debe) `report --text` devuelve una lista de riesgos de seguridad y privacidad, cada uno con estado `covered` o `pending` y una explicación sin tecnicismos.
  - Trace: SyR-067
  - Acceptance:
    - Dado un producto terminado, cuando se pide el informe, entonces cada riesgo aparece como cubierto o pendiente con su explicación.
- **SwR-075** (Debe) Cuando el informe detecta una clave o contraseña escrita en el código, incluye solo el archivo y la línea; el valor no aparece en el informe, en el estado, en los registros ni en las respuestas del servidor.
  - Trace: SyR-068
  - Acceptance:
    - Dada una clave de prueba escrita en un archivo, cuando se genera el informe, entonces aparecen el archivo y la línea y el valor no está en ninguna salida.
- **SwR-076** (Debe) Todo elemento que el análisis no pudo revisar (archivo ilegible, binario o demasiado grande) aparece en el informe con estado `pending` y nunca como `covered`.
  - Trace: SyR-069
  - Acceptance:
    - Dado un archivo ilegible, cuando se genera el informe, entonces el riesgo asociado aparece como `pending`.

### 4.13 Calidad del código y README del producto

- **SwR-078** (Debe) `done` falla con la causa `lint-not-configured` si el proyecto no contiene el archivo de configuración de un linter conocido y no existe una decisión `decision add --topic lint --chosen none`; la decisión se registra con su motivo.
  - Trace: SyR-072
  - Acceptance:
    - Dado un producto con todas sus pruebas pasando y sin linter, cuando se ejecuta `done`, entonces falla con `lint-not-configured`.
    - Dado el mismo producto con un archivo de configuración de linter o con la negativa registrada, cuando se ejecuta `done`, entonces tiene éxito.
- **SwR-079** (Debería) `template ci` devuelve un flujo de integración continua con un trabajo de pruebas y otro de linting en paralelo, `concurrency` con cancelación, y un hueco para la caché y para la orden del linter.
  - Trace: SyR-073
  - Acceptance:
    - Dado el comando `template ci`, cuando se lee su salida, entonces contiene `cancel-in-progress: true`, un trabajo `lint` y el marcador de la orden del linter.
- **SwR-080** (Debe) `readme` escribe `README.md` en la raíz del proyecto con título centrado escrito con espacios entre palabras, el propósito del BRS, las necesidades de la StRS, las pruebas que pasan y enlaces solo a archivos que existen; si ya existe `README.md`, falla con `readme-exists` salvo `--overwrite`.
  - Trace: SyR-074
  - Acceptance:
    - Dado un proyecto llamado `neurodivergent-ultimate_agent` con los cuatro documentos aprobados, cuando se ejecuta `readme`, entonces el título es "Neurodivergent Ultimate Agent" y todos los enlaces apuntan a archivos que existen.
    - Dado un `README.md` existente, cuando se ejecuta `readme` sin `--overwrite`, entonces falla con `readme-exists` y el archivo no cambia.

### 4.14 Primera prueba de uso (v0.2)

- **SwR-081** (Debe) `questions add --publish` guarda el lote completo de preguntas de una ronda, rechaza ids repetidos y deja que `next` entregue en el chat las preguntas sin respuesta; las respuestas se registran con `answer set` y `answer list` permite no repetir preguntas ya respondidas.
  - Trace: SyR-061, SyR-075
  - Acceptance:
    - Dado un lote de 7 preguntas con 3 respondidas, cuando se ejecuta `next`, entonces devuelve la cuarta y `answer list` muestra las 3 respuestas.
- **SwR-082** (Debe) Solo las seis preguntas de tamaño (`size-months`, `size-users`, `size-architecture`, `size-sensitive-data`, `size-legal`, `size-manual-labor`) no cuentan para el límite de preguntas y solo se admiten en la fase `brs`; cualquier otro id que empiece por `size-` se rechaza. Cualquier otra pregunta de `brs` o `strs`, al encolarla o al responderla, se rechaza con `size-not-confirmed` mientras el tamaño no esté confirmado. Un proyecto guardado con una versión anterior conserva sus respuestas y se le tolera el número de preguntas ya hechas, pero no más.
  - Trace: SyR-076
  - Acceptance:
    - Dadas 6 preguntas de tamaño y 7 de contenido en un proyecto pequeño, cuando se revisa `question-budget`, entonces pasa.
    - Dada una pregunta de contenido del BRS sin tamaño confirmado, cuando se encola, entonces se rechaza con `size-not-confirmed`.
    - Dada una pregunta de contenido sin tamaño confirmado, cuando se registra su respuesta, entonces se rechaza con `size-not-confirmed` y no con `limit-reached`.
    - Dado el id `size-features`, cuando se encola o se responde, entonces se rechaza o cuenta contra el límite como cualquier pregunta de contenido.
    - Dado un proyecto de una versión anterior con 9 preguntas de contenido y tamaño pequeño, cuando se revisa `question-budget`, entonces pasa; y cuando se añade una décima, entonces falla.
- **SwR-083** (Debe) Todo rechazo del núcleo con código distinto de 0 incluye el campo `fix` con la acción siguiente para el agente.
  - Trace: SyR-082
  - Acceptance:
    - Dada una pregunta de contenido sin tamaño confirmado, cuando se rechaza, entonces la respuesta incluye `fix`.
- **SwR-084** (Debe) `init --name <nombre>` crea la carpeta con el nombre en snake_case (minúsculas, sin tildes, caracteres no alfanuméricos como `_`, hasta 50 caracteres, `project` si queda vacío), escribe allí el estado y devuelve `projectDir`; si la carpeta pertenece a otro proyecto usa un sufijo `_2`, `_3`.
  - Trace: SyR-079
  - Acceptance:
    - Dado el nombre "Mi Tienda de Velas", cuando se ejecuta `init --name`, entonces se crea `mi_tienda_de_velas` y se devuelve su ruta.
    - Dado el nombre "Café & Pan 2.0", cuando se ejecuta `init --name`, entonces la carpeta es `cafe_pan_2_0`.
- **SwR-085** (Debe) `status` en una carpeta sin proyecto lista los proyectos de las subcarpetas inmediatas, y el aviso de inicio de sesión también los encuentra.
  - Trace: SyR-079
  - Acceptance:
    - Dada una carpeta con un proyecto en `mi_tienda_de_velas`, cuando se ejecuta `status`, entonces `projects` lo incluye con su fase.
- **SwR-086** (Debe) `commands/` contiene solo `start.md` y todas las skills declaran `user-invocable: false`.
  - Trace: SyR-078
  - Acceptance:
    - Dado el plugin, cuando se listan sus comandos, entonces solo existe `start`.
- **SwR-087** (Debe) Las instrucciones del agente incluyen la skill `formal-restatement` (reescribir en lenguaje formal y terminar con "¿Entendí bien?", en bucle) y la regla de responder una sola vez cuando el usuario pregunta por el estado.
  - Trace: SyR-080, SyR-077
  - Acceptance:
    - Dadas las skills, cuando se revisan, entonces existe `formal-restatement` y la skill principal contiene ambas reglas.
- **SwR-088** (Debe) Las plantillas de los cuatro documentos no contienen sección de aprobación ni columnas "Approved by the user", y el revisor de documentos marca como pendiente toda marca "por aprobar" o equivalente.
  - Trace: SyR-081
  - Acceptance:
    - Dadas las plantillas, cuando se analizan, entonces ninguna contiene "Approval".
    - Dado un documento con "Por aprobar", cuando se ejecuta `lint`, entonces falla.
- **SwR-089** (Debe) `request <fase>` indica al agente que no pida abrir el archivo y que resuma el documento en el chat y pregunte la aprobación.
  - Trace: SyR-081
  - Acceptance:
    - Dada una fase con la revisión superada, cuando se ejecuta `request`, entonces `next` no pide abrir el archivo y menciona el resumen en el chat.

- **SwR-090** (Debe) El repositorio incluye el manifiesto de Codex (`.codex-plugin/plugin.json`) y su catálogo (`.agents/plugins/marketplace.json`), JSON válido, con el mismo nombre y la misma versión que los de Claude Code, sin declarar servidores MCP, aplicaciones ni direcciones de red.
  - Trace: SyR-083
  - Acceptance:
    - Dados los manifiestos de Claude Code y de Codex, cuando se comparan, entonces nombre y versión coinciden con `Version` del programa.
    - Dado el manifiesto de Codex, cuando se analiza, entonces no contiene `mcpServers`, `apps` ni direcciones `http`.
- **SwR-091** (Debe) Las skills definen la carpeta del plugin (`<root>`) por la ubicación de la skill y nombran `${CLAUDE_PLUGIN_ROOT}` solo como alternativa, nombran la herramienta de preguntas de cada anfitrión con la lista numerada como último recurso, y el aviso de inicio indica la ruta del lanzador.
  - Trace: SyR-084
  - Acceptance:
    - Dadas las skills, cuando se revisan, entonces ninguna ejecuta el lanzador solo con `${CLAUDE_PLUGIN_ROOT}`.
    - Dado un proyecto en curso, cuando se ejecuta `hook session-start`, entonces el texto contiene la ruta del lanzador.
- **SwR-092** (Debe) El lanzador fija `GOCACHE`, `GOTMPDIR`, `GOPATH` y `XDG_CONFIG_HOME` en una carpeta temporal dentro de `.assistantengineer/` (o del directorio de caché de pruebas), la borra tras compilar y usa `-buildvcs=false`, de modo que no escribe fuera de la carpeta del proyecto.
  - Trace: SyR-085
  - Acceptance:
    - Dado un `HOME` sin permiso de escritura, cuando se ejecuta el lanzador por primera vez, entonces el programa se compila y `HOME` sigue vacío.
- **SwR-093** (Debe) La configuración del aviso de inicio para Codex (`hooks/codex-hooks.json`) usa `${PLUGIN_ROOT}`, y el script `hooks/session-start.sh` localiza el lanzador por su propia ubicación, sin depender de variables del anfitrión.
  - Trace: SyR-083, SyR-084
  - Acceptance:
    - Dado el script sin ninguna variable de anfitrión definida, cuando se ejecuta fuera de un proyecto, entonces no imprime nada y termina bien.
    - Dado `hooks/codex-hooks.json`, cuando se analiza, entonces es JSON válido y su orden usa `PLUGIN_ROOT`.

- **SwR-094** (Debe) El software lee una ronda de preguntas escrita en formato compacto (líneas `?`, `!`, `-` y campos `why:`, `analogy:`, `crucial:`, `detail:`, `proposal:`, `diagram:`, `technical`, `personal-data`), la convierte en preguntas válidas y, si hay errores, los devuelve todos a la vez, cada uno con su línea, su motivo y una instrucción `fix`.
  - Trace: SyR-087
  - Acceptance:
    - Dada una ronda correcta de cinco tipos de pregunta, cuando se lee, entonces no hay problemas y el texto es más corto que el mismo contenido en JSON.
    - Dada una ronda con una opción sin pregunta, un tipo desconocido y una escala mal escrita, cuando se lee, entonces se devuelven los tres problemas, cada uno con su `fix`.
- **SwR-095** (Debe) `questions add`, `list`, `show`, `update`, `archive` y `publish` crean, consultan, corrigen (solo borradores), archivan y publican las preguntas; `list` muestra solo id, tipo, estado y ronda, y un id desconocido se rechaza con `fix`.
  - Trace: SyR-087
  - Acceptance:
    - Dada una ronda añadida, cuando se ejecuta `questions list`, entonces muestra el id, el tipo, el estado y la ronda sin los textos.
    - Dada una pregunta ya publicada, cuando se intenta cambiarla, entonces se rechaza con `question-published`.
- **SwR-096** (Debe) El almacén de preguntas (`questions.json`) se escribe de forma atómica, conserva la última copia buena (`.bak`) y una huella SHA-256 en el estado, y un archivo dañado se repara sin bloquear al agente: se usa la copia, se conservan las preguntas válidas y las demás se apartan en `questions.rejected.json`; leer nunca escribe.
  - Trace: SyR-089
  - Acceptance:
    - Dado un archivo truncado, cuando se ejecuta una orden que escribe, entonces se restaura desde la copia y se informa `repaired`.
    - Dada una pregunta inválida entre varias válidas, cuando se repara, entonces solo se aparta la inválida.
    - Dado un archivo dañado, cuando solo se lee, entonces el archivo no cambia.
- **SwR-097** (Debe) Las rondas de aclaración (`--followup`) no cuentan para el límite de preguntas; el comando `queue` y el lote JSON ya no existen; tras tres rondas rechazadas seguidas la orden indica pasar al chat con `questions done --chat`.
  - Trace: SyR-087
  - Acceptance:
    - Dada una fase con el límite alcanzado, cuando se añade una ronda de aclaración, entonces se acepta y sus respuestas no se cuentan.
    - Dado el comando `queue`, cuando se ejecuta, entonces es un comando desconocido.
    - Dados tres intentos fallidos, cuando falla el tercero, entonces el `fix` indica `questions done --chat`.
- **SwR-098** (Debe) El software dibuja cada tipo de pregunta (única, múltiple, escala, puntos, texto corto y supuesto) con su propia plantilla, escapa todo texto, añade las opciones «Me da igual» (solo en la única) y «Otro», y limita el texto libre a 200 caracteres.
  - Trace: SyR-086
  - Acceptance:
    - Dada una ronda con los seis tipos, cuando se dibuja, entonces cada tipo aparece con su plantilla y el texto con `<` queda escapado.
- **SwR-099** (Debe) La página usa solo archivos propios incrustados (sin guion ni estilo en línea y sin recursos externos), y los textos traducidos no pueden cerrar el bloque de datos de la página.
  - Trace: SyR-086, SyR-091
  - Acceptance:
    - Dada la página, cuando se genera con un texto que contiene `</script>`, entonces ese texto no cierra el bloque y la página no contiene `style=` ni controladores en línea.
- **SwR-100** (Debe) Solo el paquete `internal/ui` puede importar `net/http`, abrir un puerto —únicamente con `net.Listen("tcp", "127.0.0.1:0")`— y lanzar su propio proceso; el análisis de código rechaza cualquier otra escucha, llamada saliente o arranque de procesos, y la página escucha solo en 127.0.0.1 y escribe `ui.json` con permisos privados.
  - Trace: SyR-088
  - Acceptance:
    - Dada una escucha en 127.0.0.1 fuera de `internal/ui`, cuando se analiza el código, entonces se rechaza.
    - Dado `internal/ui` con una escucha en `:8080`, `0.0.0.0:0`, `ListenAndServe` o una llamada saliente, cuando se analiza, entonces cada una se rechaza.
    - Dada la página en marcha, cuando se mira su dirección, entonces es 127.0.0.1 y `ui.json` solo lo puede leer el usuario.
- **SwR-101** (Debe) La página solo se abre con un enlace de un solo uso que se convierte en una cookie `HttpOnly` y `SameSite=Strict`; rechaza otras direcciones (`Host`), otros orígenes, peticiones sin la cabecera propia, cuerpos que no sean JSON o mayores de 8 KiB y campos desconocidos; solo sirve una lista fija de rutas y envía cabeceras de seguridad (CSP, `nosniff`, `no-referrer`, `no-store`).
  - Trace: SyR-088
  - Acceptance:
    - Dado un enlace ya usado, cuando se vuelve a abrir, entonces se rechaza.
    - Dada una petición con `Host` o `Origin` ajenos, cuando llega, entonces se rechaza.
    - Dada una ruta fuera de la lista, como `/state.json`, cuando se pide, entonces responde 404.
- **SwR-102** (Debe) La página guarda cada respuesta con las mismas reglas que el chat (`ParseValue`), anota que vino de la página, conserva «Otro» y «Me da igual» (este como delegada), no deja enviar una ronda incompleta ni cambiar una ya enviada, y devuelve las respuestas guardadas al recargar.
  - Trace: SyR-086, SyR-088
  - Acceptance:
    - Dada una opción inexistente, cuando se envía, entonces se rechaza como en el chat.
    - Dada una ronda incompleta, cuando se envía, entonces se rechaza y se indican las que faltan.
    - Dada una ronda enviada, cuando se intenta cambiar una respuesta, entonces se rechaza.
- **SwR-103** (Debe) La elección de modo claro u oscuro se guarda en `.assistantengineer/config.json` y se aplica al abrir la página aunque el puerto sea otro.
  - Trace: SyR-091
  - Acceptance:
    - Dado el modo oscuro elegido, cuando se vuelve a abrir la página, entonces el guion de tema empieza por el modo guardado.
- **SwR-104** (Debe) La página se apaga sola tras dos horas sin actividad y poco después de que `questions done` marque el final, dejando un momento para mostrar la última pantalla.
  - Trace: SyR-088
  - Acceptance:
    - Dado un servidor sin actividad durante el tiempo límite, cuando se revisa, entonces se detiene.
    - Dado un fin de preguntas, cuando pasa el margen, entonces se detiene.
- **SwR-105** (Debe) `ui texts get` entrega el catálogo en inglés y `ui texts set` guarda una traducción solo si todas las claves existen, cada texto tiene 1 a 300 caracteres y conserva exactamente sus marcadores `{...}`.
  - Trace: SyR-091
  - Acceptance:
    - Dada una clave desconocida, un marcador perdido o un texto vacío, cuando se guarda, entonces se rechaza con `fix`.
    - Dada una traducción válida, cuando se consulta, entonces solo cambian los textos enviados.
- **SwR-106** (Debe) `answers --round N` devuelve las respuestas de la ronda en formato compacto (una línea por pregunta, «delegada» y «otro» marcados), la marca como leída y rechaza una ronda que el usuario aún no envió.
  - Trace: SyR-087, SyR-090
  - Acceptance:
    - Dada una ronda con cinco tipos de respuesta, cuando se leen, entonces cada una ocupa una línea en el formato compacto.
    - Dada una ronda no enviada, cuando se piden sus respuestas, entonces se rechaza con `round-not-answered`.
- **SwR-107** (Debe) El gancho de fin de turno espera mientras el usuario responde y, cuando envía la ronda, avisa al agente con un texto fijo sin respuestas; no espera si no hay página, termina en silencio al agotarse el tiempo, nunca cierra la página, y una ronda leída no vuelve a despertarlo; solo se puede mostrar una ronda a la vez.
  - Trace: SyR-090
  - Acceptance:
    - Dada una ronda enviada mientras el gancho espera, cuando termina la espera, entonces responde con un texto fijo que no contiene ids ni respuestas.
    - Dada una ronda ya leída, cuando se ejecuta el gancho, entonces no dice nada.
    - Dada una ronda abierta en la página, cuando se intenta publicar otra, entonces se rechaza con `round-open`.
- **SwR-108** (Debe) `assistantengineer mcp` es un servidor sin herramientas que declara la capacidad `claude/channel` y envía una sola vez por ronda un aviso de texto fijo («round N answered; run: answers --round N») que nunca contiene una respuesta; no abre ningún puerto.
  - Trace: SyR-090
  - Acceptance:
    - Dada una ronda enviada, cuando el servidor la detecta, entonces envía el aviso fijo una sola vez y sin respuestas.
    - Dado cualquier otro método o herramienta, cuando se pide, entonces se rechaza.

## 5. Plan de pruebas

Cada requisito tiene al menos una prueba automatizada (T) o una inspección documentada (I). El archivo `tests.json` del código reproduce esta tabla.

| Requisito | Prueba | Tipo |
| --- | --- | --- |
| SwR-001 | Dependencias entre núcleo y plataforma | T |
| SwR-002 | `check-source-only` con ejecutable plantado | T |
| SwR-003 | Compilación sin red con Go 1.22 | T |
| SwR-004 | `doctor` sin Go y con versión antigua | T |
| SwR-005 | `doctor --install` sin `--approved` | T |
| SwR-006 | `next` antes de elegir idioma | T |
| SwR-007 | Revisión del idioma de carpetas internas | T |
| SwR-008 | Estado inicial de las fases | T |
| SwR-009 | `open` sobre fase bloqueada | T |
| SwR-010 | `check` con atestación fallida | T |
| SwR-011 | `check` con requisito sin `Trace:` | T |
| SwR-012 | `approve` con y sin lista cumplida | T |
| SwR-013 | `approve srs` sin pregunta de aprobación | T |
| SwR-014 | `classify` con cuatro combinaciones | T |
| SwR-015 | `ask` con tamaño sin confirmar | T |
| SwR-016 | Octava pregunta en proyecto pequeño | T |
| SwR-017 | Dudas que pasan a suposiciones | T |
| SwR-018 | Respuesta corta de 201 caracteres | T |
| SwR-019 | Pregunta técnica sin analogía | T |
| SwR-020 | Propuesta sin marca `crucial` | T |
| SwR-021 | Delegación de una pregunta | T |
| SwR-022 | Corrección de una suposición | T |
| SwR-023 | Pregunta con `detail` oculto | T |
| SwR-024 | Progreso en proyecto mediano | T |
| SwR-025 | Corte durante la escritura | T |
| SwR-026 | Reanudar en la pregunta 4 | T |
| SwR-027 | Validación del esquema del estado | T |
| SwR-028 | Restaurar desde `state.json.bak` | T |
| SwR-029 | `generate` con fase anterior aprobada y no aprobada | T |
| SwR-030 | `decision add` sin resultado | T |
| SwR-031 | Requisito con "por definir" | T |
| SwR-032 | Requisito superior sin cubrir | T |
| SwR-033 | Palabra vaga | T |
| SwR-034 | `reference note` sin permiso | T |
| SwR-035 | Referencia sin "Qué se descarta" | T |
| SwR-036 | Aviso de datos personales | T |
| SwR-037 | `arch-privacy` omitido con datos personales | T |
| SwR-038 | `build` y `context` con y sin aprobación | T |
| SwR-039 | Criterio sin "Entonces" | T |
| SwR-040 | Requisito sin pruebas en `tests.json` | T |
| SwR-041 | Estado de requisito con pruebas mixtas | T |
| SwR-042 | `done` con requisito en `fail` | T |
| SwR-043 | Fallo sin explicación llana | T |
| SwR-044 | `show` sin `results accept` | T |
| SwR-045 | `board summary` con 5 funciones | T |
| SwR-046 | `export` sin formato | T |
| SwR-047 | Cuatro diagramas sin conexión | T |
| SwR-048 | DOCX sin referencias externas | T |
| SwR-049 | ODT tras responder en el chat | T |
| SwR-050 | Fallo forzado de DOCX | T |
| SwR-054 | `TestNoOutbound` | T |
| SwR-055 | Escritura en `../fuera.txt` | T |
| SwR-056 | `transparency` sin crear archivos | T |
| SwR-057 | `verify` con archivo modificado | T |
| SwR-058 | Integración continua con escucha en 0.0.0.0 | T |
| SwR-059 | Revisión de `SECURITY.md` | I |
| SwR-060 | Revisión del manifiesto | I |
| SwR-061 | Error forzado en `export` | T |
| SwR-062 | Integración continua con requisito sin prueba | T |
| SwR-063 | Rendimiento de guardado y lectura | T |
| SwR-065 | Rendimiento de análisis y exportación | T |
| SwR-066 | Análisis de mensajes al usuario | T |
| SwR-073 | Tablero con tres estados | T |
| SwR-074 | Informe de seguridad | T |
| SwR-075 | Clave plantada sin valor en las salidas | T |
| SwR-076 | Archivo ilegible como pendiente | T |
| SwR-078 | `done` sin linter y con negativa registrada | T |
| SwR-079 | Plantilla de CI | T |
| SwR-080 | README generado, enlaces y título | T |
| SwR-081 | Lote de preguntas y respuestas | T |
| SwR-082 | Preguntas de tamaño fuera del límite | T |
| SwR-083 | Rechazos con `fix` | T |
| SwR-084 | Carpeta snake_case | T |
| SwR-085 | Proyectos en subcarpetas | T |
| SwR-086 | Un solo comando visible | T |
| SwR-087 | Reformulación formal y respuesta única | T |
| SwR-088 | Plantillas sin aprobación | T |
| SwR-089 | `request` sin abrir el archivo | T |
| SwR-090 | Manifiesto y catálogo de Codex | T |
| SwR-091 | Guía neutral respecto al anfitrión | T |
| SwR-092 | Compilación dentro del proyecto | T |
| SwR-093 | Aviso de inicio para Codex | T |
| SwR-094 | Formato compacto de preguntas | T |
| SwR-095 | Órdenes de preguntas | T |
| SwR-096 | Almacén de preguntas protegido | T |
| SwR-097 | Rondas de aclaración y fin de `queue` | T |
| SwR-098 | Plantillas por tipo de pregunta | T |
| SwR-099 | Página sin código en línea | T |
| SwR-100 | Puerto local solo en `internal/ui` | T |
| SwR-101 | Acceso y comprobaciones de la página | T |
| SwR-102 | Respuestas desde la página | T |
| SwR-103 | Modo claro u oscuro | T |
| SwR-104 | Apagado automático | T |
| SwR-105 | Textos traducibles | T |
| SwR-106 | Respuestas compactas | T |
| SwR-107 | Aviso por gancho | T |
| SwR-108 | Aviso por canal | T |

## 6. Valores propuestos por la reconstrucción (confirmados)

| Valor | Requisito | Propuesta |
| --- | --- | --- |
| Líneas de código demasiado largas | SwR-002 | Más de 500 caracteres |
| Códigos de salida | Sección 3.1 | 0, 2, 3, 4, 5, 6 |

## 7. Contexto para el agente que construye

- Orden de construcción sugerido: estado y fases (4.3 a 4.5), analizador de documentos (4.6 y 4.7), pruebas y tablero (4.8), exportación y diagramas (4.9), seguridad y formulario en el chat (4.10 y 4.12).
- Las suposiciones y decisiones del proyecto están en el StRS v0.3 (§7) y en la SyRS v0.2 (§3 y §6).
- Prioridad: todos los requisitos son **Debe**, salvo SwR-024, SwR-033 y SwR-045 (**Debería**).
- El código existente en `plugin_source_code/internal/` ya cubre parte de estos requisitos (`state`, `reqdoc`, `sizing`, `board`, `export`, `diagram`, `security`, `gate`, `doctor`, `audit`); la construcción debe contrastarse con este documento y no al revés.
