# Especificación de Requisitos del Sistema (SyRS): assistantengineer

11 de diciembre de 2026 · Guillermo · Versión 0.2

El sistema debe convertir una idea en requisitos verificables mediante pocas preguntas cortas y sin tecnicismos, funcionando por completo en el equipo del usuario: nada sale de él por causa del plugin.

## 1. Introducción

**Propósito.** Este documento traduce las necesidades de los interesados (StRS v0.3) a requisitos del sistema completo: qué debe hacer assistantengineer, con qué límites y con qué metas medibles. Es la fuente de la que se derivan los requisitos de software (SRS v0.1).

**Alcance.** El sistema es un plugin para agentes de programación. Guía una entrevista por fases (BRS → StRS), genera la SyRS y la SRS, exporta los documentos, muestra las preguntas como formulario dentro del chat, y entrega al agente el contexto aprobado para construir y probar el producto del usuario. No escribe el código del producto, no certifica cumplimiento legal y no incluye leyes de países concretos.

**Origen.** StRS "assistantengineer" v0.3 (11 de diciembre de 2026), StRS v0.2 (8 de diciembre de 2026) y documento de diseño v2.

**Página local de preguntas (14 de diciembre de 2026).** Se añaden SyR-086 a SyR-091 (página local, órdenes de preguntas, seguridad del puerto, protección del almacén, aviso al agente y textos en el idioma del usuario). Se reescriben SyR-051 y SyR-053, que decían que el plugin no abre ningún puerto: ahora solo abre el de la página, en 127.0.0.1. El diseño completo y las decisiones están en el ADR 0017.

**Soporte para Codex (12 de diciembre de 2026).** Se añaden SyR-083 a SyR-085 para distribuir el plugin también en Codex sin tocar el núcleo (SyR-002). Se redactaron a partir de la documentación de Codex, sin pruebas en un Codex instalado.

**Cambios respecto a la v0.1 (primera prueba de uso, 11 de diciembre de 2026).** Se retira la interfaz web local y con ella los requisitos **SyR-044, SyR-045, SyR-046, SyR-057, SyR-060, SyR-062, SyR-063, SyR-064, SyR-065, SyR-070 y SyR-071**. Se eliminaron del documento para que los comprobadores de trazabilidad no los traten como pendientes de prueba; sus ids no se reutilizan y esta lista es el registro de su retirada. Se reescriben SyR-053, SyR-061, SyR-066 y SyR-067 (permisos y tablero/informe en el chat) y se añade la sección 4.13.

**Nota sobre esta versión.** Los documentos originales de la SyRS y la SRS se perdieron y se reconstruyeron el 9 de diciembre de 2026 a partir del StRS v0.2 y del código existente. Los valores numéricos de la sección 6 fueron propuestos en la reconstrucción y confirmados por el autor el 9 de diciembre de 2026.

## 2. Contexto del sistema

```mermaid
flowchart LR
    U[Usuario] -->|chat| A[Agente anfitrión]
    A -->|comandos| C[Núcleo assistantengineer]
    C -->|lee y escribe| P[(Carpeta del proyecto)]
```

| Elemento | Qué es |
| --- | --- |
| Núcleo | Programa en Go, compilado en el equipo del usuario, que guarda el estado, revisa documentos, genera diagramas y exporta. |
| Capa de plataforma | Archivos de empaquetado (comandos, skills, hooks) específicos de cada agente. Versión 1: Claude Code. |
| Carpeta del proyecto | Único lugar donde el sistema lee y escribe: `requirements/` (documentos) y `.assistantengineer/` (estado). |

## 3. Decisiones de diseño

| Decisión | Razón | Origen |
| --- | --- | --- |
| Lenguaje Go, versión mínima 1.22, solo biblioteca estándar | Compilado, sin herramientas de C, sin descargar código al compilar | StRS R-01, R-08, §7.2 |
| Estado en un archivo local `.assistantengineer/state.json`, escritura atómica con copia de respaldo | Pausar y retomar sin perder respuestas; sin base de datos | Diseño v2 §7, StR-07 |
| Formulario de preguntas en una página local (o en el chat si la página no está disponible) | El usuario responde cómodo y el agente no espera; el puerto es local y protegido | StR-15, StR-24, StR-41 |
| Diagramas propios en SVG, sin Mermaid ni servicios externos | Funcionan sin conexión y sin dependencias | StRS §7.4 |
| Un solo canal de respuesta (el chat) sobre el estado en disco | Retomar sin perder respuestas | StR-27 |
| Documentos de requisitos en Markdown dentro de `requirements/`, con identificadores y líneas `Trace:` / `Acceptance:` | Permite revisión mecánica de calidad y trazabilidad | Diseño v2 §9 |

## 4. Requisitos del sistema

Prioridad: **Debe** (sin esto no hay versión 1) o **Debería** (importante, puede esperar). Cada requisito indica el requisito de los interesados del que proviene.

### 4.1 Plataformas, distribución y requisitos previos

- **SyR-001** (Debe) El sistema se distribuye como plugin de Claude Code en la versión 1.
  - Trace: StR-01
- **SyR-002** (Debe) El sistema separa un núcleo común, sin dependencia de ninguna plataforma, de una capa de empaquetado por plataforma, de modo que añadir Antigravity, Codex u OpenCode solo requiera archivos de empaquetado nuevos y ningún cambio en el núcleo.
  - Trace: StR-01
- **SyR-003** (Debe) El sistema se distribuye solo como código fuente legible, sin ejecutables ni binarios compilados y sin código ofuscado ni minificado.
  - Trace: StR-17, StR-16
- **SyR-004** (Debe) El núcleo se compila en el equipo del usuario con Go 1.22 o superior, usando solo la biblioteca estándar, sin descargar código durante la compilación.
  - Trace: StR-17, StR-15
- **SyR-005** (Debe) Al iniciar, el sistema detecta si falta Go o si su versión es inferior a 1.22, y lo informa al agente con una descripción en lenguaje llano de qué falta y por qué.
  - Trace: StR-31
- **SyR-006** (Debe) El sistema instala una herramienta faltante solo después de que el usuario lo autorice de forma explícita en la sesión en curso.
  - Trace: StR-31

### 4.2 Idioma

- **SyR-007** (Debe) La primera pregunta de cada sesión nueva es el idioma, y todo texto que el sistema dirige al usuario (preguntas, explicaciones, avisos, documentos) está en ese idioma.
  - Trace: StR-02
- **SyR-008** (Debe) El contenido interno del sistema (instrucciones al agente, listas de comprobación, plantillas, mensajes de código) está en inglés.
  - Trace: StR-02, StR-16

### 4.3 Fases y revisión de calidad

- **SyR-009** (Debe) El sistema ordena el trabajo en las fases BRS, StRS, SyRS, SRS y Exportación, en ese orden, sin permitir que el usuario salte una fase.
  - Trace: StR-09, StR-30
- **SyR-010** (Debe) El sistema mantiene bloqueada la fase siguiente hasta que la fase en curso cumpla su lista de comprobación y el usuario la apruebe.
  - Trace: StR-09, StR-30
- **SyR-011** (Debe) El sistema ejecuta, para cada fase, una lista de comprobación con puntos automáticos (documento existe, identificadores, trazabilidad, sin marcadores pendientes) y puntos que atestigua el agente, y no abre la fase siguiente si alguno falla.
  - Trace: StR-09, StR-19
- **SyR-012** (Debe) Cuando un punto de la lista falla, el sistema indica cuál falló y por qué, para que el agente haga solo las preguntas de seguimiento necesarias.
  - Trace: StR-06, StR-09

### 4.4 Tamaño del proyecto y límite de preguntas

- **SyR-013** (Debe) El sistema clasifica el proyecto con estas reglas, aplicadas en orden: grande si dura 6 meses o más o cumple 3 o más señales; mediano si no es grande y dura más de 3 meses; pequeño en cualquier otro caso. Las señales son: más de 1000 usuarios, arquitectura compleja, datos sensibles, procesos legales y mano de obra manual.
  - Trace: StR-03
- **SyR-014** (Debe) El sistema presenta al usuario la clasificación con su razonamiento y la aplica solo cuando el usuario la confirma o la corrige.
  - Trace: StR-03
- **SyR-015** (Debe) El sistema limita cada fase de entrevista (BRS y StRS) a 7 preguntas en proyectos pequeños, 10 en medianos y 20 en grandes, y apunta a 15 en estos últimos.
  - Trace: StR-03
- **SyR-016** (Debe) Cuando una fase alcanza su límite de preguntas con dudas pendientes, el sistema las convierte en suposiciones visibles y no bloquea la fase.
  - Trace: StR-03, StR-06

### 4.5 Entrevista

- **SyR-017** (Debe) Cada pregunta se responde con opción única, casillas, escala, puntos o respuesta corta de hasta 200 caracteres; ninguna pregunta exige un texto más largo.
  - Trace: StR-04
- **SyR-018** (Debe) El sistema pregunta solo lo que es crucial para la arquitectura y presenta el resto como suposiciones que el usuario aprueba o corrige.
  - Trace: StR-06
- **SyR-019** (Debe) El texto de cada pregunta se redacta sin tecnicismos; cuando un término técnico es inevitable, la pregunta incluye una analogía y una frase sobre por qué importa la decisión.
  - Trace: StR-05
- **SyR-020** (Debe) Cada explicación presenta una sola idea, con un ejemplo o analogía tomado del proyecto del usuario, con el porqué junto a lo explicado, y ofrece más detalle solo cuando el usuario lo pide.
  - Trace: StR-32
- **SyR-021** (Debe) Cada pregunta ofrece al usuario la opción de delegarla al agente; la respuesta elegida se guarda como suposición marcada como delegada, visible y corregible en cualquier momento.
  - Trace: StR-22
- **SyR-022** (Debería) El sistema muestra en todo momento la fase en curso y el número de preguntas que faltan en ella.
  - Trace: StR-08
- **SyR-023** (Debe) El sistema guarda cada respuesta en el estado del proyecto en cuanto se recibe, y al reabrir una sesión continúa en la misma pregunta con todas las respuestas previas intactas.
  - Trace: StR-07, StR-19
- **SyR-024** (Debe) El estado guardado incluye idioma, nombre del proyecto, clasificación de tamaño, fase actual, respuestas con su origen (usuario, delegada o suposición), resultados de las listas, estado de aprobación y canal elegido.
  - Trace: StR-07, StR-27

### 4.6 Generación de la SyRS y la SRS

- **SyR-025** (Debe) El sistema permite al agente generar la SyRS y la SRS a partir del BRS y la StRS aprobados sin iniciar una nueva entrevista.
  - Trace: StR-30
- **SyR-026** (Debe) Cuando falta una decisión para generar la SyRS o la SRS, el sistema indica al agente que se la explique al usuario sin tecnicismos, con analogías, y que le ofrezca opciones descritas por su resultado y no por conceptos técnicos.
  - Trace: StR-30, StR-05
- **SyR-027** (Debe) Al terminar la SyRS y la SRS, el sistema requiere que el agente pregunte al usuario si las revisó y si desea aprobarlas o pedir cambios, y no abre la fase siguiente sin una aprobación expresa.
  - Trace: StR-30
- **SyR-028** (Debe) Cada requisito generado lleva identificador, prioridad, referencia a un requisito del nivel superior y, en la SRS, criterios de aceptación; el sistema rechaza un documento con requisitos sin estos elementos o con marcadores de "por definir".
  - Trace: StR-09, StR-11

### 4.7 Producto de referencia, datos personales y contexto de construcción

- **SyR-029** (Debe) Antes de buscar información externa sobre un producto de referencia ("como en X"), el sistema exige que el agente pida permiso al usuario.
  - Trace: StR-10
- **SyR-030** (Debe) Para cada función pedida "como en X", el sistema genera un apartado que explica cómo funciona en X, qué se adapta al proyecto y qué se descarta.
  - Trace: StR-10
- **SyR-031** (Debe) Cuando el proyecto usa datos personales, el sistema advierte al usuario y le sugiere importar el documento legal de protección de datos vigente en su país, sin incluir leyes de ningún país.
  - Trace: StR-18
- **SyR-032** (Debe) Cuando el proyecto usa datos personales o sensibles, el sistema exige que la SyRS cubra seguridad, privacidad, retención y control de acceso.
  - Trace: StR-18
- **SyR-033** (Debe) El sistema entrega al agente, antes de construir, un contexto único con los requisitos, las decisiones con su razón, las suposiciones y las prioridades de los cuatro documentos aprobados, y no permite iniciar la construcción sin documentos aprobados.
  - Trace: StR-09

### 4.8 Pruebas y validación del producto del usuario

- **SyR-034** (Debe) Cada requisito de software que el sistema genera para el producto del usuario lleva criterios de aceptación en forma Dado-Cuando-Entonces, verificables mediante una prueba automatizada o un resultado observable.
  - Trace: StR-11
- **SyR-035** (Debe) El sistema mantiene un plan de pruebas que asigna a cada requisito de software al menos una prueba automatizada.
  - Trace: StR-11
- **SyR-036** (Debe) El sistema considera terminada una funcionalidad solo cuando todas las pruebas que la cubren pasan, e informa al agente de que el producto no está terminado mientras alguna prueba falle.
  - Trace: StR-11, StR-19
- **SyR-037** (Debe) Cuando una prueba falla, el sistema produce para el usuario una explicación sin tecnicismos de qué ocurre y de que el producto aún no está terminado, acompañada de un diagrama o imagen cuando ayude a entenderlo.
  - Trace: StR-23
- **SyR-038** (Debe) Al terminar la construcción, el sistema requiere que el agente pregunte al usuario si quiere ver los resultados y, si acepta, que ejecute el producto y se lo muestre.
  - Trace: StR-13
- **SyR-039** (Debería) El sistema produce un resumen en lenguaje llano que compara cada cosa que el usuario pidió con lo construido.
  - Trace: StR-12

### 4.9 Exportación y diagramas

- **SyR-040** (Debe) El sistema exporta los documentos a DOCX, ODT o Markdown, pregunta el formato al usuario y propone DOCX por defecto.
  - Trace: StR-14
- **SyR-041** (Debe) El sistema genera sus propios diagramas en el equipo del usuario, como imágenes SVG y PNG, sin librerías ni servicios externos y sin conexión a internet. Tipos: flujo de fases, trazabilidad entre documentos, arquitectura del producto y estado de las pruebas.
  - Trace: StR-14, StR-15
- **SyR-042** (Debe) El sistema incrusta los diagramas en los documentos DOCX y ODT, y los incluye también cuando el usuario respondió todo en el chat.
  - Trace: StR-14
- **SyR-043** (Debe) Si la exportación a DOCX u ODT falla, el sistema entrega el documento en Markdown con un aviso y conserva todas las respuestas.
  - Trace: StR-19, StR-14

### 4.10 Confianza y seguridad

- **SyR-047** (Debe) El sistema no abre conexiones hacia fuera del equipo, no envía telemetría y no contiene código que lo haga; la búsqueda de información externa sobre un producto de referencia la realiza el agente anfitrión con permiso del usuario.
  - Trace: StR-15, StR-10
- **SyR-048** (Debe) El sistema lee y escribe archivos solo dentro de la carpeta del proyecto del usuario.
  - Trace: StR-15, StR-16
- **SyR-049** (Debe) Antes de empezar, el sistema ofrece un comando de transparencia que muestra qué archivos creará y en qué carpetas.
  - Trace: StR-16
- **SyR-050** (Debe) Con cada versión, el sistema publica una huella SHA-256 de cada archivo fuente y ofrece un comando que compara los archivos instalados con esas huellas.
  - Trace: StR-16
- **SyR-051** (Debe) En cada versión se ejecuta una prueba pública que comprueba que el sistema no hace conexiones externas y que solo el paquete de la página de preguntas abre un puerto, en 127.0.0.1.
  - Trace: StR-15, StR-16
- **SyR-052** (Debe) El sistema incluye una declaración de seguridad en lenguaje llano que dice qué hace, qué archivos escribe y qué no puede controlar (lo que el agente anfitrión envía a su proveedor de modelo).
  - Trace: StR-16, StR-15
- **SyR-053** (Debe) El sistema declara a la plataforma permisos mínimos: leer y escribir en la carpeta del proyecto; el único puerto es el de la página local de preguntas.
  - Trace: StR-16, StR-17

### 4.11 Calidad de funcionamiento

- **SyR-054** (Debe) Ante un error interno, el sistema conserva el progreso del usuario y ofrece una alternativa (recibir Markdown).
  - Trace: StR-19
- **SyR-055** (Debe) El sistema incluye pruebas automatizadas para cada uno de sus requisitos de software; una funcionalidad sin una prueba que pase cuenta como fallo.
  - Trace: StR-19
- **SyR-056** (Debe) Guardar una respuesta, leer el estado y mostrar el progreso tardan 200 ms o menos en el percentil 95, en un equipo de referencia de 2 núcleos y 4 GB de memoria.
  - Trace: StR-20
- **SyR-058** (Debe) La revisión automática de un documento de hasta 200 requisitos tarda 1 segundo o menos, y la exportación de un documento de hasta 100 páginas tarda 10 segundos o menos, en el equipo de referencia.
  - Trace: StR-20
- **SyR-059** (Debe) El usuario completa todo el proceso sin escribir comandos de terminal ni conocer conceptos de desarrollo.
  - Trace: StR-21

### 4.12 Preguntas, tablero e informe en el chat

- **SyR-061** (Debe) El sistema guarda el lote completo de preguntas de una ronda, entrega las que faltan por responder y registra cada respuesta, de modo que el agente las presente como formulario en el chat.
  - Trace: StR-24
- **SyR-066** (Debe) El sistema entrega un tablero tipo semáforo, como texto para el chat y en los documentos exportados, que relaciona cada cosa que el usuario pidió con su prueba y su estado: cumple, no cumple o pendiente.
  - Trace: StR-28, StR-12
- **SyR-067** (Debe) Al terminar el producto, el sistema entrega, como texto para el chat, un informe en lenguaje llano de los riesgos de seguridad y privacidad cubiertos y pendientes.
  - Trace: StR-29
- **SyR-068** (Debe) El informe de seguridad nunca muestra el valor de una clave o contraseña encontrada; muestra solo el archivo y la línea.
  - Trace: StR-29
- **SyR-069** (Debe) El informe marca como pendiente todo lo que no se pudo revisar, nunca como cubierto.
  - Trace: StR-29
- **SyR-072** (Debe) El sistema no da por terminada una construcción si el proyecto no tiene un linter configurado, salvo que el usuario lo haya rechazado y esa decisión conste.
  - Trace: StR-34
- **SyR-073** (Debería) El sistema ofrece una plantilla mínima de integración continua con caché, cancelación de ejecuciones anteriores y revisión solo de los cambios nuevos, independiente de la herramienta de linting elegida.
  - Trace: StR-34
- **SyR-074** (Debe) El sistema escribe en la raíz del proyecto del usuario un README.md a partir de los requisitos aprobados y de los resultados de las pruebas, sin sobrescribir uno existente sin permiso.
  - Trace: StR-35

### 4.13 Primera prueba de uso (v0.2)

- **SyR-075** (Debe) El sistema conserva el lote de preguntas y las respuestas ya dadas, de modo que el agente nunca pregunte de nuevo algo respondido y pueda retomar un formulario a medias en la pregunta siguiente.
  - Trace: StR-25, StR-26, StR-07
- **SyR-076** (Debe) El sistema no cuenta las preguntas de tamaño para el límite de preguntas de la fase, y no admite preguntas de contenido del BRS ni de la StRS hasta que el tamaño esté confirmado.
  - Trace: StR-03
- **SyR-077** (Debe) Las instrucciones del agente le exigen responder una sola vez cuando el usuario pregunta por el estado y terminar con una única pregunta pendiente.
  - Trace: StR-33
- **SyR-078** (Debe) El plugin expone al usuario un único comando, `start`; las demás capacidades quedan como instrucciones internas del agente que el usuario pide con sus palabras.
  - Trace: StR-36, StR-27
- **SyR-079** (Debe) El sistema crea cada proyecto en una carpeta propia con el nombre del proyecto en snake_case y permite encontrar los proyectos existentes en las subcarpetas inmediatas.
  - Trace: StR-37
- **SyR-080** (Debe) Las instrucciones del agente le exigen reescribir en lenguaje formal el texto informal del usuario, terminar con "¿Entendí bien?" y repetir hasta que el usuario no pida más cambios.
  - Trace: StR-38
- **SyR-081** (Debe) Los documentos no contienen campos de aprobación ni marcas "por aprobar"; el sistema indica al agente que resuma el documento en el chat y pregunte la aprobación, y que confirme los supuestos en el chat antes de escribir el documento.
  - Trace: StR-39
- **SyR-082** (Debe) Todo rechazo del sistema incluye la acción siguiente para el agente (`fix`), y las instrucciones le prohíben mostrar al usuario mensajes internos.
  - Trace: StR-40
- **SyR-083** (Debe) El sistema se distribuye también como plugin de Codex, desde la misma fuente y con la misma versión que el de Claude Code, añadiendo solo archivos de empaquetado (manifiesto, catálogo y configuración del aviso de inicio) y sin cambiar el núcleo.
  - Trace: StR-01
- **SyR-084** (Debe) Las instrucciones al agente no dependen de una variable ni de una herramienta propia de un único anfitrión: localizan el lanzador por la ubicación de la skill o por el aviso de inicio, y usan la herramienta de preguntas con opciones del anfitrión o, si no existe, una lista numerada.
  - Trace: StR-01
- **SyR-085** (Debe) La compilación del programa auxiliar solo escribe dentro de la carpeta del proyecto (`.assistantengineer/`), de modo que funciona con el aislamiento por defecto de Codex, que solo permite escribir en el espacio de trabajo y no tiene red.
  - Trace: StR-01, StR-15
- **SyR-086** (Debe) El sistema muestra cada ronda de preguntas en una página local con una plantilla para cada tipo de pregunta, un contador de respuestas, modo claro y oscuro, una animación de carga entre rondas y un envío único de toda la ronda.
  - Trace: StR-41
- **SyR-087** (Debe) El sistema crea, consulta, corrige, archiva y publica las preguntas con órdenes que validan cada ronda antes de guardarla y devuelven todos los problemas a la vez; tras tres intentos fallidos el agente sigue en el chat, y las rondas de aclaración no cuentan para el límite de preguntas.
  - Trace: StR-41, StR-40
- **SyR-088** (Debe) La página escucha solo en 127.0.0.1 y en un puerto elegido por el sistema, solo la abre quien tenga un enlace de un solo uso, rechaza otros sitios y programas, solo sirve una lista fija de rutas y se apaga sola tras dos horas sin actividad.
  - Trace: StR-42, StR-15
- **SyR-089** (Debe) El sistema guarda las preguntas de forma atómica, conserva la última copia buena y una huella en el estado, y repara sin bloquear al agente un archivo dañado, apartando solo lo inválido.
  - Trace: StR-42
- **SyR-090** (Debe) El sistema avisa al agente cuando el usuario envía una ronda, con un aviso de texto fijo (un gancho de fin de turno y, en Claude Code, además un canal), sin copiar nunca una respuesta en el aviso, y registra las respuestas en un formato compacto.
  - Trace: StR-41, StR-42
- **SyR-091** (Debe) Los textos de la página están en inglés dentro del plugin; el agente los traduce una vez por proyecto con una orden que valida las claves y los marcadores, y la elección de modo claro u oscuro se guarda en el proyecto.
  - Trace: StR-41, StR-40

## 5. Fuera de alcance de la versión 1

- Soporte para Antigravity y OpenCode (previsto, vía SyR-002). Codex se añade en la versión 0.2 (SyR-083 a SyR-085).
- "¿Por qué?" en cada decisión y paquete para la empresa (StRS §7.3, propuestas 3 y 4).
- Revisión externa de seguridad (StRS §7.1, propuesta 7).

## 6. Valores propuestos por la reconstrucción (confirmados)

Estos valores no figuran en el StRS y se eligieron para poder verificar los requisitos. El autor los confirmó el 9 de diciembre de 2026.

| Valor | Requisito | Propuesta |
| --- | --- | --- |
| Longitud máxima de respuesta corta | SyR-017 | 200 caracteres |
| Equipo de referencia | SyR-056 a SyR-058 | 2 núcleos, 4 GB de memoria |
| Tiempos de respuesta | SyR-056, SyR-058 | 200 ms, 1 s, 10 s |
| Huella de archivos | SyR-050 | SHA-256 |

## 7. Trazabilidad con el StRS

Todos los requisitos de los interesados (StR-01 a StR-40) están cubiertos por al menos un requisito del sistema. Las restricciones R-01 a R-08 se cumplen así: R-01 (SyR-003, SyR-004), R-02 (SyR-008), R-03 y R-05 (SyR-031, SyR-052), R-06 (SyR-047, SyR-052), R-08 (SyR-004, SyR-005). R-04 (uso libre) y R-07 (nombre sin número de norma) son restricciones de publicación y de nombres que no generan requisitos funcionales.
