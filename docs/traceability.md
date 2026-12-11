# Traceability

The chain from the author's stakeholder needs (StR) to the system requirements (SyR) to the software requirements (SwR), and from each software requirement to its proof in [testing.md](testing.md).

This table is generated; regenerate it after changing a requirement:

```bash
go run ./cmd/assistantengineer --dir docs trace --md
```

`internal/conformance` fails when a requirement has nothing below it (`TestOwnTraceabilityHasNoGaps`). The StRS, SyRS and SRS are the author's own documents (Spanish); the StRS carries no `Trace:` lines because there is no BRS, so the "Traces to" column of the StR rows is empty by design.

| ID | Text | Traces to | Covered by |
|---|---|---|---|
| StR-01 | El usuario necesita usar el plugin en la herramienta que ya usa. Versión 1: Claude Code. D… |  | SyR-001, SyR-002, SyR-083, SyR-084, SyR-085 |
| StR-02 | El usuario necesita que todo lo que el agente le escriba esté en su idioma. (Diseño v2) |  | SyR-007, SyR-008 |
| StR-03 | El usuario necesita responder pocas preguntas en cada fase de entrevista (BRS y StRS), aju… |  | SyR-013, SyR-014, SyR-015, SyR-016, SyR-076 |
| StR-04 | El usuario necesita responder sin escribir textos largos: opción única, casillas, escala, … |  | SyR-017 |
| StR-05 | El usuario necesita preguntas directas y sin tecnicismos. Si un término técnico es inevita… |  | SyR-019, SyR-026 |
| StR-06 | El usuario necesita que solo se le pregunte lo crucial para la arquitectura; el resto se l… |  | SyR-012, SyR-016, SyR-018 |
| StR-07 | El usuario necesita pausar y retomar la entrevista en otra sesión sin perder respuestas. (… |  | SyR-023, SyR-024, SyR-075 |
| StR-08 | El usuario necesita saber en qué fase está y cuántas preguntas faltan. (Tolerancia) |  | SyR-022 |
| StR-22 | El usuario necesita poder delegar una pregunta al agente; la respuesta elegida queda como … |  | SyR-021 |
| StR-30 | El usuario necesita que el agente genere la SyRS y la SRS a partir del BRS y la StRS aprob… |  | SyR-009, SyR-010, SyR-025, SyR-026, SyR-027 |
| StR-32 | El usuario necesita explicaciones que no lo saturen: una idea a la vez, con un ejemplo o u… |  | SyR-020 |
| StR-09 | El agente anfitrión necesita un contexto completo y aprobado (requisitos, decisiones, supo… |  | SyR-009, SyR-010, SyR-011, SyR-012, SyR-028, SyR-033 |
| StR-10 | Cuando el usuario pide que una función se parezca a la de otro producto, necesita un apart… |  | SyR-029, SyR-030, SyR-047 |
| StR-11 | El usuario necesita que cada funcionalidad tenga criterios de aceptación Given-When-Then y… |  | SyR-028, SyR-034, SyR-035, SyR-036 |
| StR-12 | El usuario necesita comprobar en lenguaje llano que lo construido coincide con lo que pidi… |  | SyR-039, SyR-066 |
| StR-13 | Cuando el agente termina de construir el producto que el usuario pidió, el usuario necesit… |  | SyR-038 |
| StR-14 | El usuario necesita los documentos en DOCX (por defecto), ODT o Markdown, con diagramas qu… |  | SyR-040, SyR-041, SyR-042, SyR-043 |
| StR-23 | Si una prueba falla, el usuario necesita una explicación simple de qué ocurre y de que el … |  | SyR-037 |
| StR-15 | El usuario necesita la garantía de que el plugin no envía su información fuera de su equip… |  | SyR-004, SyR-041, SyR-047, SyR-048, SyR-051, SyR-052, SyR-085 |
| StR-16 | El usuario necesita poder comprobar por sí mismo, o mediante alguien de confianza, que el … |  | SyR-003, SyR-008, SyR-048, SyR-049, SyR-050, SyR-051, SyR-052, SyR-053 |
| StR-17 | Las plataformas necesitan que el plugin no contenga ejecutables y pase sus filtros de segu… |  | SyR-003, SyR-004, SyR-053 |
| StR-18 | Si el proyecto usa datos personales, el usuario necesita una advertencia y la sugerencia d… |  | SyR-031, SyR-032 |
| StR-19 | El usuario necesita que cada funcionalidad cumpla lo que pidió; una funcionalidad que no l… |  | SyR-011, SyR-023, SyR-036, SyR-043, SyR-054, SyR-055 |
| StR-20 | El usuario necesita que el plugin responda rápido; sus propias operaciones no deben sentir… |  | SyR-056, SyR-058 |
| StR-21 | El usuario necesita algo distinto a lo que ya existe: pensado primero para no técnicos, si… |  | SyR-059 |
| StR-31 | Si a su equipo le falta algo para usar el plugin (R-08), el usuario necesita que el agente… |  | SyR-005, SyR-006 |
| StR-24 | El usuario necesita responder cada pregunta con un formulario sencillo dentro del chat (op… |  | SyR-061 |
| StR-25 | El usuario necesita que el agente recoja las respuestas del formulario sin que él copie na… |  | SyR-075 |
| StR-26 | Si el usuario deja el formulario a medias, necesita que el agente conserve las respuestas … |  | SyR-075 |
| StR-27 | El usuario necesita responder todo en el chat, en una ronda de preguntas por documento (ne… |  | SyR-024, SyR-078 |
| StR-28 | El usuario necesita ver en el chat un tablero tipo semáforo que relacione cada cosa que pi… |  | SyR-066 |
| StR-29 | Al terminar, el usuario necesita ver en el chat un informe en lenguaje llano de qué riesgo… |  | SyR-067, SyR-068, SyR-069 |
| StR-33 | El usuario necesita que el agente no repita el mismo mensaje de estado: si pregunta si ter… |  | SyR-077 |
| StR-34 | El usuario necesita que el producto que se construye pase una revisión automática de calid… |  | SyR-072, SyR-073 |
| StR-35 | El usuario necesita que su proyecto termine con un README.md que explique qué es, para qui… |  | SyR-074 |
| StR-36 | El usuario necesita un único comando visible, `/assistantengineer:start`; todo lo demás lo… |  | SyR-078 |
| StR-37 | El usuario necesita que el proyecto se cree en una carpeta propia cuyo nombre sea el del p… |  | SyR-079 |
| StR-38 | El usuario necesita que, cuando escribe de manera informal (muletillas, modismos), el agen… |  | SyR-080 |
| StR-39 | El usuario necesita no tener que leer los documentos: el agente le dice los supuestos, le … |  | SyR-081 |
| StR-40 | El usuario necesita no ver nunca mensajes internos del plugin (errores, códigos, nombres d… |  | SyR-082 |
| StR-03 | *Dado* un proyecto clasificado como pequeño, *cuando* termina la fase, *entonces* el usuar… |  | SyR-013, SyR-014, SyR-015, SyR-016, SyR-076 |
| StR-03 | *Dado* un proyecto pequeño, *cuando* el usuario responde las 6 preguntas de tamaño y 7 del… |  | SyR-013, SyR-014, SyR-015, SyR-016, SyR-076 |
| StR-03 | *Dado* que la fase alcanzó el número de preguntas de su tamaño, *cuando* aún quedan dudas,… |  | SyR-013, SyR-014, SyR-015, SyR-016, SyR-076 |
| StR-04 | *Dado* cualquier pregunta del plugin, *cuando* se muestra, *entonces* puede responderse el… |  | SyR-017 |
| StR-05 | *Dada* una pregunta con un término técnico, *cuando* se muestra, *entonces* incluye una an… |  | SyR-019, SyR-026 |
| StR-07 | *Dado* que el usuario cerró la sesión en la pregunta 4 de la StRS, *cuando* la reabre, *en… |  | SyR-023, SyR-024, SyR-075 |
| StR-10 | *Dado* que el usuario dice que una función debe ser "como en X", *cuando* se genera el doc… |  | SyR-029, SyR-030, SyR-047 |
| StR-10 | *Dado* que hace falta información externa sobre un producto de referencia, *cuando* el age… |  | SyR-029, SyR-030, SyR-047 |
| StR-11 | *Dada* una funcionalidad del SRS, *cuando* el agente la construye, *entonces* existen prue… |  | SyR-028, SyR-034, SyR-035, SyR-036 |
| StR-13 | *Dado* que el agente terminó de construir el producto que el usuario pidió, *cuando* el us… |  | SyR-038 |
| StR-14 | *Dado* que el usuario respondió todo en el chat, *cuando* exporta un documento a DOCX u OD… |  | SyR-040, SyR-041, SyR-042, SyR-043 |
| StR-15 | *Dada* una versión publicada del plugin, *cuando* se analiza su código y se ejecuta, *ento… |  | SyR-004, SyR-041, SyR-047, SyR-048, SyR-051, SyR-052, SyR-085 |
| StR-19 | *Dado* que falla la exportación a DOCX, *cuando* el usuario pide el documento, *entonces* … |  | SyR-011, SyR-023, SyR-036, SyR-043, SyR-054, SyR-055 |
| StR-22 | *Dado* que el usuario delega una pregunta, *cuando* el agente responde por él, *entonces* … |  | SyR-021 |
| StR-23 | *Dado* que una prueba falla, *cuando* se informa al usuario, *entonces* recibe una explica… |  | SyR-037 |
| StR-25 | *Dado* que el usuario respondió una pregunta, *cuando* el agente arma otro formulario, *en… |  | SyR-075 |
| StR-26 | *Dado* que el usuario responde 3 de 7 preguntas y deja la conversación, *cuando* vuelve, *… |  | SyR-075 |
| StR-27 | *Dado* que llega una pregunta, *cuando* el agente la hace, *entonces* la presenta como for… |  | SyR-024, SyR-078 |
| StR-27 | *Dado* que el usuario escribe "pásamelo a Word", *cuando* el agente lo interpreta, *entonc… |  | SyR-024, SyR-078 |
| StR-28 | *Dado* un producto con funcionalidades probadas, *cuando* el usuario pide el tablero, *ent… |  | SyR-066 |
| StR-29 | *Dado* que el producto se terminó, *cuando* el usuario pide el informe de seguridad, *ento… |  | SyR-067, SyR-068, SyR-069 |
| StR-29 | *Dado* que se encontró una clave escrita en el código, *cuando* se muestra el informe, *en… |  | SyR-067, SyR-068, SyR-069 |
| StR-30 | *Dados* un BRS y una StRS aprobados, *cuando* el agente genera la SyRS y la SRS, *entonces… |  | SyR-009, SyR-010, SyR-025, SyR-026, SyR-027 |
| StR-30 | *Dado* que el agente terminó la SyRS y la SRS, *cuando* el usuario las revisa, *entonces* … |  | SyR-009, SyR-010, SyR-025, SyR-026, SyR-027 |
| StR-31 | *Dado* que al equipo del usuario le falta Go, *cuando* inicia el plugin, *entonces* el age… |  | SyR-005, SyR-006 |
| StR-33 | *Dado* que el usuario pregunta "¿ya terminaste?" varias veces, *cuando* el agente responde… |  | SyR-077 |
| StR-34 | *Dado* que el producto pasó todas sus pruebas, *cuando* el agente intenta darlo por termin… |  | SyR-072, SyR-073 |
| StR-36 | *Dado* que el plugin está instalado, *cuando* el usuario escribe "/" , *entonces* ve un so… |  | SyR-078 |
| StR-37 | *Dado* el proyecto "Mi Tienda de Velas", *cuando* el agente lo inicia, *entonces* crea la … |  | SyR-079 |
| StR-38 | *Dado* que el usuario escribe "pues nada, una tiendita pa' vender velas, ¿me explico?", *c… |  | SyR-080 |
| StR-39 | *Dado* que un documento está listo, *cuando* el agente pide la aprobación, *entonces* resu… |  | SyR-081 |
| StR-40 | *Dado* que el plugin rechaza una acción, *cuando* el agente se lo cuenta al usuario, *ento… |  | SyR-082 |
| StR-35 | *Dado* que el producto terminó, *cuando* el agente prepara la entrega, *entonces* el READM… |  | SyR-074 |
| SyR-001 | El sistema se distribuye como plugin de Claude Code en la versión 1. | StR-01 | SwR-001 |
| SyR-002 | El sistema separa un núcleo común, sin dependencia de ninguna plataforma, de una capa de e… | StR-01 | SwR-001 |
| SyR-003 | El sistema se distribuye solo como código fuente legible, sin ejecutables ni binarios comp… | StR-17, StR-16 | SwR-002 |
| SyR-004 | El núcleo se compila en el equipo del usuario con Go 1.22 o superior, usando solo la bibli… | StR-17, StR-15 | SwR-003 |
| SyR-005 | Al iniciar, el sistema detecta si falta Go o si su versión es inferior a 1.22, y lo inform… | StR-31 | SwR-004 |
| SyR-006 | El sistema instala una herramienta faltante solo después de que el usuario lo autorice de … | StR-31 | SwR-005 |
| SyR-007 | La primera pregunta de cada sesión nueva es el idioma, y todo texto que el sistema dirige … | StR-02 | SwR-006 |
| SyR-008 | El contenido interno del sistema (instrucciones al agente, listas de comprobación, plantil… | StR-02, StR-16 | SwR-007 |
| SyR-009 | El sistema ordena el trabajo en las fases BRS, StRS, SyRS, SRS y Exportación, en ese orden… | StR-09, StR-30 | SwR-008, SwR-009 |
| SyR-010 | El sistema mantiene bloqueada la fase siguiente hasta que la fase en curso cumpla su lista… | StR-09, StR-30 | SwR-008, SwR-012 |
| SyR-011 | El sistema ejecuta, para cada fase, una lista de comprobación con puntos automáticos (docu… | StR-09, StR-19 | SwR-010, SwR-032, SwR-033 |
| SyR-012 | Cuando un punto de la lista falla, el sistema indica cuál falló y por qué, para que el age… | StR-06, StR-09 | SwR-011 |
| SyR-013 | El sistema clasifica el proyecto con estas reglas, aplicadas en orden: grande si dura 6 me… | StR-03 | SwR-014 |
| SyR-014 | El sistema presenta al usuario la clasificación con su razonamiento y la aplica solo cuand… | StR-03 | SwR-015 |
| SyR-015 | El sistema limita cada fase de entrevista (BRS y StRS) a 7 preguntas en proyectos pequeños… | StR-03 | SwR-016 |
| SyR-016 | Cuando una fase alcanza su límite de preguntas con dudas pendientes, el sistema las convie… | StR-03, StR-06 | SwR-017 |
| SyR-017 | Cada pregunta se responde con opción única, casillas, escala, puntos o respuesta corta de … | StR-04 | SwR-018 |
| SyR-018 | El sistema pregunta solo lo que es crucial para la arquitectura y presenta el resto como s… | StR-06 | SwR-020 |
| SyR-019 | El texto de cada pregunta se redacta sin tecnicismos; cuando un término técnico es inevita… | StR-05 | SwR-019 |
| SyR-020 | Cada explicación presenta una sola idea, con un ejemplo o analogía tomado del proyecto del… | StR-32 | SwR-023 |
| SyR-021 | Cada pregunta ofrece al usuario la opción de delegarla al agente; la respuesta elegida se … | StR-22 | SwR-021, SwR-022 |
| SyR-022 | El sistema muestra en todo momento la fase en curso y el número de preguntas que faltan en… | StR-08 | SwR-024 |
| SyR-023 | El sistema guarda cada respuesta en el estado del proyecto en cuanto se recibe, y al reabr… | StR-07, StR-19 | SwR-025, SwR-026 |
| SyR-024 | El estado guardado incluye idioma, nombre del proyecto, clasificación de tamaño, fase actu… | StR-07, StR-27 | SwR-027 |
| SyR-025 | El sistema permite al agente generar la SyRS y la SRS a partir del BRS y la StRS aprobados… | StR-30 | SwR-029 |
| SyR-026 | Cuando falta una decisión para generar la SyRS o la SRS, el sistema indica al agente que s… | StR-30, StR-05 | SwR-030 |
| SyR-027 | Al terminar la SyRS y la SRS, el sistema requiere que el agente pregunte al usuario si las… | StR-30 | SwR-012, SwR-013 |
| SyR-028 | Cada requisito generado lleva identificador, prioridad, referencia a un requisito del nive… | StR-09, StR-11 | SwR-031, SwR-032 |
| SyR-029 | Antes de buscar información externa sobre un producto de referencia ("como en X"), el sist… | StR-10 | SwR-034 |
| SyR-030 | Para cada función pedida "como en X", el sistema genera un apartado que explica cómo funci… | StR-10 | SwR-035 |
| SyR-031 | Cuando el proyecto usa datos personales, el sistema advierte al usuario y le sugiere impor… | StR-18 | SwR-036 |
| SyR-032 | Cuando el proyecto usa datos personales o sensibles, el sistema exige que la SyRS cubra se… | StR-18 | SwR-037 |
| SyR-033 | El sistema entrega al agente, antes de construir, un contexto único con los requisitos, la… | StR-09 | SwR-038 |
| SyR-034 | Cada requisito de software que el sistema genera para el producto del usuario lleva criter… | StR-11 | SwR-039 |
| SyR-035 | El sistema mantiene un plan de pruebas que asigna a cada requisito de software al menos un… | StR-11 | SwR-040 |
| SyR-036 | El sistema considera terminada una funcionalidad solo cuando todas las pruebas que la cubr… | StR-11, StR-19 | SwR-041, SwR-042 |
| SyR-037 | Cuando una prueba falla, el sistema produce para el usuario una explicación sin tecnicismo… | StR-23 | SwR-043 |
| SyR-038 | Al terminar la construcción, el sistema requiere que el agente pregunte al usuario si quie… | StR-13 | SwR-044 |
| SyR-039 | El sistema produce un resumen en lenguaje llano que compara cada cosa que el usuario pidió… | StR-12 | SwR-045 |
| SyR-040 | El sistema exporta los documentos a DOCX, ODT o Markdown, pregunta el formato al usuario y… | StR-14 | SwR-046 |
| SyR-041 | El sistema genera sus propios diagramas en el equipo del usuario, como imágenes SVG y PNG,… | StR-14, StR-15 | SwR-047 |
| SyR-042 | El sistema incrusta los diagramas en los documentos DOCX y ODT, y los incluye también cuan… | StR-14 | SwR-048, SwR-049 |
| SyR-043 | Si la exportación a DOCX u ODT falla, el sistema entrega el documento en Markdown con un a… | StR-19, StR-14 | SwR-050 |
| SyR-047 | El sistema no abre conexiones hacia fuera del equipo, no envía telemetría y no contiene có… | StR-15, StR-10 | SwR-054 |
| SyR-048 | El sistema lee y escribe archivos solo dentro de la carpeta del proyecto del usuario. | StR-15, StR-16 | SwR-055 |
| SyR-049 | Antes de empezar, el sistema ofrece un comando de transparencia que muestra qué archivos c… | StR-16 | SwR-056 |
| SyR-050 | Con cada versión, el sistema publica una huella SHA-256 de cada archivo fuente y ofrece un… | StR-16 | SwR-057 |
| SyR-051 | En cada versión se ejecuta una prueba pública que comprueba que el sistema no abre ningún … | StR-15, StR-16 | SwR-054, SwR-058 |
| SyR-052 | El sistema incluye una declaración de seguridad en lenguaje llano que dice qué hace, qué a… | StR-16, StR-15 | SwR-059 |
| SyR-053 | El sistema declara a la plataforma permisos mínimos: leer y escribir en la carpeta del pro… | StR-16, StR-17 | SwR-060 |
| SyR-054 | Ante un error interno, el sistema conserva el progreso del usuario y ofrece una alternativ… | StR-19 | SwR-025, SwR-028, SwR-050, SwR-061 |
| SyR-055 | El sistema incluye pruebas automatizadas para cada uno de sus requisitos de software; una … | StR-19 | SwR-062 |
| SyR-056 | Guardar una respuesta, leer el estado y mostrar el progreso tardan 200 ms o menos en el pe… | StR-20 | SwR-063 |
| SyR-058 | La revisión automática de un documento de hasta 200 requisitos tarda 1 segundo o menos, y … | StR-20 | SwR-065 |
| SyR-059 | El usuario completa todo el proceso sin escribir comandos de terminal ni conocer conceptos… | StR-21 | SwR-066 |
| SyR-061 | El sistema guarda el lote completo de preguntas de una ronda, entrega las que faltan por r… | StR-24 | SwR-081 |
| SyR-066 | El sistema entrega un tablero tipo semáforo, como texto para el chat y en los documentos e… | StR-28, StR-12 | SwR-041, SwR-073 |
| SyR-067 | Al terminar el producto, el sistema entrega, como texto para el chat, un informe en lengua… | StR-29 | SwR-074 |
| SyR-068 | El informe de seguridad nunca muestra el valor de una clave o contraseña encontrada; muest… | StR-29 | SwR-075 |
| SyR-069 | El informe marca como pendiente todo lo que no se pudo revisar, nunca como cubierto. | StR-29 | SwR-076 |
| SyR-072 | El sistema no da por terminada una construcción si el proyecto no tiene un linter configur… | StR-34 | SwR-078 |
| SyR-073 | El sistema ofrece una plantilla mínima de integración continua con caché, cancelación de e… | StR-34 | SwR-079 |
| SyR-074 | El sistema escribe en la raíz del proyecto del usuario un README.md a partir de los requis… | StR-35 | SwR-080 |
| SyR-075 | El sistema conserva el lote de preguntas y las respuestas ya dadas, de modo que el agente … | StR-25, StR-26, StR-07 | SwR-081 |
| SyR-076 | El sistema no cuenta las preguntas de tamaño para el límite de preguntas de la fase, y no … | StR-03 | SwR-082 |
| SyR-077 | Las instrucciones del agente le exigen responder una sola vez cuando el usuario pregunta p… | StR-33 | SwR-087 |
| SyR-078 | El plugin expone al usuario un único comando, `start`; las demás capacidades quedan como i… | StR-36, StR-27 | SwR-086 |
| SyR-079 | El sistema crea cada proyecto en una carpeta propia con el nombre del proyecto en snake_ca… | StR-37 | SwR-084, SwR-085 |
| SyR-080 | Las instrucciones del agente le exigen reescribir en lenguaje formal el texto informal del… | StR-38 | SwR-087 |
| SyR-081 | Los documentos no contienen campos de aprobación ni marcas "por aprobar"; el sistema indic… | StR-39 | SwR-088, SwR-089 |
| SyR-082 | Todo rechazo del sistema incluye la acción siguiente para el agente (`fix`), y las instruc… | StR-40 | SwR-083 |
| SyR-083 | El sistema se distribuye también como plugin de Codex, desde la misma fuente y con la mism… | StR-01 | SwR-090, SwR-093 |
| SyR-084 | Las instrucciones al agente no dependen de una variable ni de una herramienta propia de un… | StR-01 | SwR-091, SwR-093 |
| SyR-085 | La compilación del programa auxiliar solo escribe dentro de la carpeta del proyecto (`.ass… | StR-01, StR-15 | SwR-092 |
| SwR-001 | El repositorio separa el núcleo (`internal/*`) de la capa de plataforma (`.claude-plugin/`… | SyR-001, SyR-002 |  |
| SwR-002 | Un script de verificación (`scripts/check-source-only`) falla si el repositorio contiene a… | SyR-003 |  |
| SwR-003 | `go.mod` declara `go 1.22` y ninguna dependencia externa, y el núcleo compila sin acceso a… | SyR-004 |  |
| SwR-004 | El comando `doctor` informa en JSON si Go está presente y su versión, y, cuando falta o es… | SyR-005 |  |
| SwR-005 | El comando `doctor --install` sin la bandera `--approved` no cambia nada, muestra qué inst… | SyR-006 |  |
| SwR-006 | Mientras `language` no esté guardado en el estado, todo comando que produzca texto para el… | SyR-007 |  |
| SwR-007 | Los archivos de `checklists/`, `templates/`, `skills/` y `commands/` y los mensajes del có… | SyR-008 |  |
| SwR-008 | Al crear el estado, solo la fase BRS está `open` y las demás están `locked`, y una fase pa… | SyR-009, SyR-010 |  |
| SwR-009 | El comando `open <fase>` sobre una fase `locked` no cambia el estado y termina con código … | SyR-009 |  |
| SwR-010 | El comando `check <fase>` calcula los puntos automáticos de `checklists/<fase>.json`, inco… | SyR-011 |  |
| SwR-011 | El resultado de `check` lista cada punto fallido con su identificador, la línea del docume… | SyR-012 |  |
| SwR-012 | El comando `approve <fase>` solo se acepta si `gatePassed` es verdadero y existe una pregu… | SyR-010, SyR-027 |  |
| SwR-013 | Para la SyRS y la SRS, el comando `approve` exige que el estado registre que el agente pre… | SyR-027 |  |
| SwR-014 | El comando `classify` devuelve `large` si `months` ≥ 6 o el número de señales ≥ 3, `medium… | SyR-013 |  |
| SwR-015 | El tamaño queda sin valor en el estado hasta que `confirm size` lo guarda, con la clasific… | SyR-014 |  |
| SwR-016 | El software limita las preguntas de cada fase de entrevista a 7 (pequeño), 10 (mediano) y … | SyR-015 |  |
| SwR-017 | Cuando se alcanza el límite, el software guarda cada duda pendiente como respuesta con ori… | SyR-016 |  |
| SwR-018 | Cada pregunta tiene tipo `single`, `multi`, `scale`, `points` o `short`; el software recha… | SyR-017 |  |
| SwR-019 | Toda pregunta marcada `technical` debe incluir `analogy` y `why`; el software rechaza la q… | SyR-019 |  |
| SwR-020 | Toda pregunta incluye `crucial` con una razón de arquitectura; el software guarda como sup… | SyR-018 |  |
| SwR-021 | Cada pregunta se presenta con la opción "decide tú"; al elegirla, el software exige que el… | SyR-021 |  |
| SwR-022 | Cuando el usuario corrige una respuesta con origen `assumption` o `delegated`, el software… | SyR-021 |  |
| SwR-023 | Cada pregunta puede incluir un campo `detail` que el software no muestra hasta que el usua… | SyR-020 |  |
| SwR-024 | `status` muestra la fase en curso, las preguntas respondidas y las que faltan, calculadas … | SyR-022 |  |
| SwR-025 | El software escribe el estado en un archivo temporal, lo sincroniza a disco y lo renombra … | SyR-023, SyR-054 |  |
| SwR-026 | Al reiniciar, `status` devuelve como pregunta actual la primera sin respuesta de la fase e… | SyR-023 |  |
| SwR-027 | El estado contiene los campos descritos en la sección 3.3, entre ellos idioma, proyecto, t… | SyR-024 |  |
| SwR-028 | Si `state.json` no es válido, el software lo restaura desde `state.json.bak`, avisa al usu… | SyR-054 |  |
| SwR-029 | `generate syrs` y `generate srs` solo se aceptan cuando la fase anterior está `approved`, … | SyR-025 |  |
| SwR-030 | `decision add` registra una decisión con descripción en lenguaje llano, opciones, el resul… | SyR-026 |  |
| SwR-031 | El analizador de documentos reporta como error todo requisito sin identificador, prioridad… | SyR-028 |  |
| SwR-032 | El analizador comprueba que cada identificador de `Trace:` exista en el documento del nive… | SyR-011, SyR-028 |  |
| SwR-033 | El analizador advierte, sin bloquear, sobre palabras vagas (lista en `internal/reqdoc/lint… | SyR-011 |  |
| SwR-034 | `reference add` crea el producto de referencia con estado `permission-pending`; `reference… | SyR-029 |  |
| SwR-035 | Todo requisito que declare una referencia (`Reference: X`) exige un apartado de X con los … | SyR-030 |  |
| SwR-036 | Cuando una respuesta indica datos personales, el software marca `personalData` en el estad… | SyR-031 |  |
| SwR-037 | Con `personalData` activo, la lista de la SyRS no permite omitir los puntos de seguridad, … | SyR-032 |  |
| SwR-038 | `context` y `build` generan el contexto único de construcción (requisitos, decisiones con … | SyR-033 |  |
| SwR-039 | El analizador exige que cada línea de `Acceptance:` de la SRS contenga, en ese orden, las … | SyR-034 |  |
| SwR-040 | El software lee `requirements/tests.json`, que asigna pruebas a cada requisito de software… | SyR-035 |  |
| SwR-041 | `board record --test T --result pass\|fail` guarda el resultado de una prueba, y el estado … | SyR-036, SyR-066 |  |
| SwR-042 | `done` termina con código 5 y la lista de requisitos no cumplidos mientras alguno esté en … | SyR-036 |  |
| SwR-043 | `board record --result fail` exige un texto `plain` que explique sin tecnicismos qué ocurr… | SyR-037 |  |
| SwR-044 | Cuando `done` tiene éxito, `status` devuelve la acción pendiente `offer-results`, y el com… | SyR-038 |  |
| SwR-045 | `board summary` devuelve, para cada cosa que el usuario pidió, una línea en lenguaje llano… | SyR-039 |  |
| SwR-046 | `export` acepta los formatos `docx`, `odt` y `md`, usa `docx` cuando no se indica ninguno … | SyR-040 |  |
| SwR-047 | El generador de diagramas (`internal/diagram`) produce SVG y PNG a partir de una descripci… | SyR-041 |  |
| SwR-048 | La exportación a DOCX y ODT incrusta los diagramas como imágenes PNG dentro del archivo, s… | SyR-042 |  |
| SwR-049 | La exportación incluye los diagramas del documento independientemente del canal en el que … | SyR-042 |  |
| SwR-050 | Si la exportación a DOCX u ODT falla, el software escribe el documento en Markdown, devuel… | SyR-043, SyR-054 |  |
| SwR-054 | Una prueba automática analiza los imports y las llamadas de red del código fuente y falla … | SyR-047, SyR-051 |  |
| SwR-055 | Toda escritura y lectura de archivos resuelve la ruta a su forma absoluta y la rechaza con… | SyR-048 |  |
| SwR-056 | `transparency` lista los archivos y carpetas que el software creará, con su ruta, antes de… | SyR-049 |  |
| SwR-057 | Un script de publicación genera `SHA256SUMS` con la huella de cada archivo fuente, y `veri… | SyR-050 |  |
| SwR-058 | El flujo de integración continua (`.github/`) ejecuta en cada versión las pruebas públicas… | SyR-051 |  |
| SwR-059 | El repositorio incluye `SECURITY.md` en lenguaje llano con tres secciones: qué hace el plu… | SyR-052 |  |
| SwR-060 | El manifiesto del plugin declara solo permisos de lectura y escritura sobre la carpeta del… | SyR-053 |  |
| SwR-061 | El punto de entrada captura todo error interno y todo pánico, deja el estado sin cambios, … | SyR-054 |  |
| SwR-062 | `tests.json` del propio software asigna al menos una prueba automatizada a cada requisito … | SyR-055 |  |
| SwR-063 | Una prueba de rendimiento mide guardar una respuesta, leer el estado y calcular el progres… | SyR-056 |  |
| SwR-065 | El analizador revisa un documento de 200 requisitos en 1 segundo o menos, y la exportación… | SyR-058 |  |
| SwR-066 | Ningún mensaje dirigido al usuario le pide ejecutar un comando de terminal; los comandos l… | SyR-059 |  |
| SwR-073 | `board --text` devuelve, por cada cosa pedida, el requisito, su prueba y su estado (`pass`… | SyR-066 |  |
| SwR-074 | `report --text` devuelve una lista de riesgos de seguridad y privacidad, cada uno con esta… | SyR-067 |  |
| SwR-075 | Cuando el informe detecta una clave o contraseña escrita en el código, incluye solo el arc… | SyR-068 |  |
| SwR-076 | Todo elemento que el análisis no pudo revisar (archivo ilegible, binario o demasiado grand… | SyR-069 |  |
| SwR-078 | `done` falla con la causa `lint-not-configured` si el proyecto no contiene el archivo de c… | SyR-072 |  |
| SwR-079 | `template ci` devuelve un flujo de integración continua con un trabajo de pruebas y otro d… | SyR-073 |  |
| SwR-080 | `readme` escribe `README.md` en la raíz del proyecto con título centrado escrito con espac… | SyR-074 |  |
| SwR-081 | `queue --file` guarda el lote completo de preguntas de una ronda, rechaza ids repetidos y … | SyR-061, SyR-075 |  |
| SwR-082 | Solo las seis preguntas de tamaño (`size-months`, `size-users`, `size-architecture`, `size… | SyR-076 |  |
| SwR-083 | Todo rechazo del núcleo con código distinto de 0 incluye el campo `fix` con la acción sigu… | SyR-082 |  |
| SwR-084 | `init --name <nombre>` crea la carpeta con el nombre en snake_case (minúsculas, sin tildes… | SyR-079 |  |
| SwR-085 | `status` en una carpeta sin proyecto lista los proyectos de las subcarpetas inmediatas, y … | SyR-079 |  |
| SwR-086 | `commands/` contiene solo `start.md` y todas las skills declaran `user-invocable: false`. | SyR-078 |  |
| SwR-087 | Las instrucciones del agente incluyen la skill `formal-restatement` (reescribir en lenguaj… | SyR-080, SyR-077 |  |
| SwR-088 | Las plantillas de los cuatro documentos no contienen sección de aprobación ni columnas "Ap… | SyR-081 |  |
| SwR-089 | `request <fase>` indica al agente que no pida abrir el archivo y que resuma el documento e… | SyR-081 |  |
| SwR-090 | El repositorio incluye el manifiesto de Codex (`.codex-plugin/plugin.json`) y su catálogo … | SyR-083 |  |
| SwR-091 | Las skills definen la carpeta del plugin (`<root>`) por la ubicación de la skill y nombran… | SyR-084 |  |
| SwR-092 | El lanzador fija `GOCACHE`, `GOTMPDIR`, `GOPATH` y `XDG_CONFIG_HOME` en una carpeta tempor… | SyR-085 |  |
| SwR-093 | La configuración del aviso de inicio para Codex (`hooks/codex-hooks.json`) usa `${PLUGIN_R… | SyR-083, SyR-084 |  |

