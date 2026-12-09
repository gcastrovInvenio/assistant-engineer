# Especificación de Requisitos de los Interesados (StRS): assistantengineer

8 de diciembre de 2026 · Guillermo · Versión 0.2

El plugin debe permitir que una persona no técnica convierta una idea en requisitos verificables, con pocas preguntas cortas, sin tecnicismos y sin que ningún dato salga de su equipo por causa del plugin.

## 1. Introducción

**Propósito.** Este documento registra lo que necesitan y esperan quienes usan el plugin o dependen de él. Es la fuente de la que se derivan los requisitos del sistema (SyRS).

**Alcance.** assistantengineer trabaja por fases (BRS → StRS → SyRS → SRS) dentro de un agente de programación. En el BRS y la StRS entrevista al usuario; la SyRS y la SRS las genera el agente a partir de esas respuestas. Entrega documentos de requisitos, criterios de aceptación y el contexto que el agente necesita para construir y probar el producto. No escribe el código del producto, no certifica cumplimiento legal y no incluye leyes de países concretos.

**Fuentes.** Encuesta a 5 usuarios (diciembre de 2026; muestra pequeña, sin ampliación prevista), documento de diseño v2 y decisiones del autor del 8 de diciembre de 2026.

**Cambios respecto al diseño v2.** Las plataformas pasan a ser Claude Code, Antigravity, Codex y OpenCode (antes solo Claude Code y OpenCode). Se añaden el tamaño mediano de proyecto y el número de preguntas por fase. Solo el BRS y la StRS se construyen con preguntas al usuario; la SyRS y la SRS las genera el agente. Los diagramas los genera el propio plugin en lugar de Mermaid.

**Cambios respecto a la v0.1.**

- Nombre del plugin: assistantengineer (R-07).
- StR-14: los diagramas los genera el plugin y existen también cuando el usuario responde en el chat.
- StR-15: la garantía se expresa como "nada sale del equipo", porque la interfaz usa un servidor local.
- StR-27 y StR-29 amplían su alcance; nuevos StR-31, StR-32 y StR-33.
- R-01 se reescribe (solo código fuente; compilación en el equipo); nuevas R-07 y R-08.
- Nuevos criterios de validación para el límite de preguntas, el modo chat y el informe de seguridad.

## 2. Interesados

| Interesado | Rol | Lo que le importa |
| --- | --- | --- |
| Usuario meta (no técnico o vibe-coder) | Describe la idea, responde, aprueba cada fase | Un producto que funcione sin saber de desarrollo; pocas preguntas y claras |
| Empresa o cliente que recibe el producto | Evalúa el resultado | Requisitos que cumplan estándares de calidad y seguridad |
| Agente anfitrión (Claude Code, Antigravity, Codex, OpenCode) | Ejecuta el plugin y construye el producto | Contexto completo, sin ambigüedades y verificable |
| Revisor experto en ingeniería de requisitos | Valida los documentos | Conformidad con la estructura de los documentos y las características de calidad de un buen requisito |
| Plataformas y marketplaces | Publican o permiten el plugin | Que pase sus filtros de seguridad |
| Autor del plugin | Desarrolla y mantiene | Núcleo común portable entre plataformas |

## 3. Usuario meta y escenario de uso

**Perfil.** Persona sin formación técnica que usa un asistente de IA en todo momento. Responde con frases cortas, prefiere explicaciones directas y tolera en promedio unas 5 preguntas. Juzga el resultado por tres vías: si coincide con lo que pidió, si se parece a productos que conoce y si pasa pruebas automatizadas. La causa de fallo que más percibe es que el modelo no tiene suficiente contexto.

**Escenario principal.**

1. El usuario instala el plugin en su agente y lo inicia. Si a su equipo le falta algo para usarlo, el agente se lo explica sin tecnicismos y le ofrece instalarlo.
2. Elige su idioma.
3. Describe su idea en pocas palabras y responde las preguntas del BRS.
4. El plugin clasifica el proyecto (pequeño, mediano o grande) y fija el número de preguntas por fase.
5. En el BRS y la StRS, el usuario responde preguntas cortas, en la interfaz o en el chat, y puede cambiar de una a otra cuando quiera; el plugin propone el resto como suposiciones y el usuario las aprueba o corrige.
6. Si el usuario dice que una función debe ser "como en X", el agente pide permiso para buscar información sobre X y documenta cómo funciona allí y cómo se adapta al proyecto.
7. El BRS y la StRS pasan su lista de comprobación y la aprobación del usuario antes de abrir la fase siguiente. Después, el agente genera la SyRS y la SRS, y cada una pasa su lista de comprobación. Al terminar, el usuario revisa los documentos y el agente le pregunta si los revisó y si desea aprobarlos.
8. Con los documentos aprobados, el usuario pide al agente que construya el producto; el agente lo construye y ejecuta las pruebas.
9. Al terminar, el agente pregunta si el usuario quiere ver los resultados; si dice que sí, se los muestra.

**Escenario alterno.** El usuario cierra la sesión a mitad de una fase y, otro día, retoma en la misma pregunta.

## 4. Requisitos de los interesados

Prioridad: **Debe** (sin esto no hay versión 1) o **Debería** (importante, puede esperar). Entre paréntesis, el origen en la investigación.

### 4.1 Plataformas

- **StR-01 (Debe):** El usuario necesita usar el plugin en la herramienta que ya usa. Versión 1: Claude Code. Después: Antigravity, Codex y OpenCode. (Herramientas)

### 4.2 Entrevista

- **StR-02 (Debe):** El usuario necesita que todo lo que el agente le escriba esté en su idioma. (Diseño v2)
- **StR-03 (Debe):** El usuario necesita responder pocas preguntas en cada fase de entrevista (BRS y StRS), ajustadas al tamaño del proyecto: pequeño 7, mediano 10, grande de 15 a 20 como máximo. Tamaño: grande si dura 6 meses o más o cumple 3 o más señales (más de 1000 usuarios, arquitectura compleja, datos sensibles, procesos legales, mano de obra manual); mediano si dura más de 3 meses y menos de 6, aunque no cumpla ninguna señal; pequeño si dura 3 meses o menos y cumple menos de 3 señales. (Tolerancia)
- **StR-04 (Debe):** El usuario necesita responder sin escribir textos largos: opción única, casillas, escala, puntos o respuesta corta. (Tolerancia)
- **StR-05 (Debe):** El usuario necesita preguntas directas y sin tecnicismos. Si un término técnico es inevitable, necesita una analogía y una frase sobre por qué importa la decisión. (Explicación)
- **StR-06 (Debe):** El usuario necesita que solo se le pregunte lo crucial para la arquitectura; el resto se le presenta como suposiciones que aprueba o corrige. (Tolerancia)
- **StR-07 (Debe):** El usuario necesita pausar y retomar la entrevista en otra sesión sin perder respuestas. (Diseño v2)
- **StR-08 (Debería):** El usuario necesita saber en qué fase está y cuántas preguntas faltan. (Tolerancia)
- **StR-22 (Debe):** El usuario necesita poder delegar una pregunta al agente; la respuesta elegida queda como suposición visible que puede corregir. (Decisión del autor)
- **StR-30 (Debe):** El usuario necesita que el agente genere la SyRS y la SRS a partir del BRS y la StRS aprobados, sin entrevistarlo de nuevo. Si falta una decisión, el agente se la explica sin tecnicismos, con analogías, y le ofrece opciones descritas por sus resultados, no por conceptos técnicos. Al terminar, el usuario revisa los documentos y el agente le pregunta si los revisó y si desea aprobarlos o pedir cambios. (Decisión del autor)
- **StR-32 (Debe):** El usuario necesita explicaciones que no lo saturen: una idea a la vez, con un ejemplo o una analogía tomados de su propio proyecto, el porqué junto a lo que se explica y más detalle solo si lo pide. (INTENT §5: teoría de la carga cognitiva)

### 4.3 Contexto y resultado

- **StR-09 (Debe):** El agente anfitrión necesita un contexto completo y aprobado (requisitos, decisiones, suposiciones) antes de construir. (Fallos de la IA)
- **StR-10 (Debe):** Cuando el usuario pide que una función se parezca a la de otro producto, necesita un apartado que explique cómo funciona en ese producto y cómo se adapta al suyo. El agente pide permiso antes de buscar información externa sobre ese producto. (Validación por comparación)
- **StR-11 (Debe):** El usuario necesita que cada funcionalidad tenga criterios de aceptación Given-When-Then y pruebas automatizadas basadas en lo que él quiere, y que el agente sepa que el producto no está terminado mientras alguna prueba falle. (Validación por pruebas)
- **StR-12 (Debería):** El usuario necesita comprobar en lenguaje llano que lo construido coincide con lo que pidió. (Validación por resultados)
- **StR-13 (Debe):** Cuando el agente termina de construir el producto que el usuario pidió, el usuario necesita que se le pregunte si quiere ver los resultados y, si acepta, verlos. (Validación)
- **StR-14 (Debe):** El usuario necesita los documentos en DOCX (por defecto), ODT o Markdown, con diagramas que explican el flujo y por qué importa. El propio plugin genera esos diagramas en el equipo del usuario, y los documentos los incluyen aunque el usuario haya respondido en el chat. (Diseño v2; decisión del autor)
- **StR-23 (Debe):** Si una prueba falla, el usuario necesita una explicación simple de qué ocurre y de que el producto aún no está terminado, con diagramas o imágenes cuando hagan falta. (Validación por pruebas)

### 4.4 Confianza y seguridad

- **StR-15 (Debe):** El usuario necesita la garantía de que el plugin no envía su información fuera de su equipo, y de que ninguna página ni programa ajeno puede leer sus respuestas a través del plugin. (Abandono: seguridad)
- **StR-16 (Debe):** El usuario necesita poder comprobar por sí mismo, o mediante alguien de confianza, que el plugin es seguro. (Abandono: seguridad)
- **StR-17 (Debe):** Las plataformas necesitan que el plugin no contenga ejecutables y pase sus filtros de seguridad. (Abandono: seguridad)
- **StR-18 (Debe):** Si el proyecto usa datos personales, el usuario necesita una advertencia y la sugerencia de importar el documento legal de protección de datos de su país. (Diseño v2)

### 4.5 Calidad del plugin

- **StR-19 (Debe):** El usuario necesita que cada funcionalidad cumpla lo que pidió; una funcionalidad que no lo cumple cuenta como fallo. Si el plugin mismo falla, el usuario no pierde su progreso y recibe una alternativa. (Abandono: fallos)
- **StR-20 (Debe):** El usuario necesita que el plugin responda rápido; sus propias operaciones no deben sentirse como espera. (Investigación: rendimiento)
- **StR-21 (Debe):** El usuario necesita algo distinto a lo que ya existe: pensado primero para no técnicos, sin exigir conocimiento técnico. (Abandono: repetición)
- **StR-31 (Debe):** Si a su equipo le falta algo para usar el plugin (R-08), el usuario necesita que el agente se lo explique sin tecnicismos y le ofrezca instalarlo, solo con su permiso. (Decisión del autor)

### 4.6 Interfaz visual

- **StR-24 (Debe):** El usuario necesita una interfaz visual moderna, minimalista y simple donde responder cada pregunta y ver todo lo gráfico (diagramas, imágenes, resultados de pruebas). Funciona en su equipo y no envía datos fuera (StR-15). (Diferenciación)
- **StR-25 (Debe):** El usuario necesita que el agente abra esa interfaz por sí mismo y recoja las respuestas al terminar, sin que el usuario copie nada al chat. (Diferenciación)
- **StR-26 (Debe):** Si la interfaz no carga o el usuario la cierra sin responder todo, el usuario necesita que el agente lo detecte, conserve las respuestas dadas y le ofrezca continuar en la interfaz o en el chat. (Abandono: fallos)
- **StR-27 (Debe):** El usuario necesita poder elegir si responde en la interfaz o en el chat, y cambiar de una a otra en cualquier momento sin perder respuestas. (Decisión del autor)
- **StR-28 (Debe):** El usuario necesita ver en la interfaz un tablero tipo semáforo que relacione cada cosa que pidió con su prueba y su estado: cumple, no cumple o pendiente. (Validación por resultados)
- **StR-29 (Debe):** Al terminar, el usuario necesita ver en la interfaz un informe en lenguaje llano de qué riesgos de seguridad y privacidad se cubrieron en su producto y cuáles quedan pendientes. El informe nunca muestra el valor de una clave o contraseña encontrada, y lo que no se pudo revisar aparece como pendiente, no como cubierto. (Abandono: seguridad)
- **StR-33 (Debe):** Mientras la interfaz espera sus respuestas, el usuario necesita poder seguir usando el chat, y que esa espera no gaste uso del agente. (Decisión del autor)
- **StR-34 (Debe):** El usuario necesita que el producto que se construye pase una revisión automática de calidad del código (linting) o que su rechazo quede registrado como decisión suya. (Issue #3)
- **StR-35 (Debe):** El usuario necesita que su proyecto termine con un README.md que explique qué es, para quién es, cómo ejecutarlo y dónde están los requisitos, sin inventar nada. (Issue #5)

## 5. Restricciones

- **R-01:** El plugin se distribuye solo como código fuente legible, sin ejecutables ni binarios compilados. Cualquier ejecutable se compila en el equipo del usuario a partir de ese código, sin descargar código durante la compilación.
- **R-02:** Contenido interno del plugin en inglés; texto dirigido al usuario en su idioma.
- **R-03:** Todo el contenido se redacta con palabras propias; nunca se reproduce texto de terceros.
- **R-04:** Uso libre.
- **R-05:** Sin leyes de países concretos dentro del plugin.
- **R-06:** El plugin no puede controlar lo que el agente anfitrión envía a su propio proveedor de modelo. Las garantías de StR-15 cubren solo al plugin.
- **R-07:** El nombre del plugin, sus comandos y sus carpetas no incluyen el nombre ni el número de ninguna norma. Nombre: **assistantengineer**.
- **R-08:** El plugin está escrito en Go y necesita Go instalado en el equipo del usuario. La versión mínima se fija en la SyRS.

## 6. Criterios de validación

Criterios para los requisitos con más riesgo de rechazo. Los demás se validan por inspección del documento generado.

- **StR-03:** *Dado* un proyecto clasificado como pequeño, *cuando* termina la fase, *entonces* el usuario respondió 7 preguntas o menos.
- **StR-03 (límite):** *Dado* que la fase alcanzó el número de preguntas de su tamaño, *cuando* aún quedan dudas, *entonces* se presentan como suposiciones y la fase no se bloquea.
- **StR-04:** *Dado* cualquier pregunta del plugin, *cuando* se muestra, *entonces* puede responderse eligiendo opciones o con una respuesta corta.
- **StR-05:** *Dada* una pregunta con un término técnico, *cuando* se muestra, *entonces* incluye una analogía y por qué importa la decisión.
- **StR-07:** *Dado* que el usuario cerró la sesión en la pregunta 4 de la StRS, *cuando* la reabre, *entonces* el plugin continúa en esa pregunta con las respuestas previas intactas.
- **StR-10:** *Dado* que el usuario dice que una función debe ser "como en X", *cuando* se genera el documento, *entonces* existe un apartado con cómo funciona en X, qué se adapta y qué se descarta.
- **StR-10 (permiso):** *Dado* que hace falta información externa sobre un producto de referencia, *cuando* el agente va a buscarla, *entonces* pide permiso al usuario antes.
- **StR-11:** *Dada* una funcionalidad del SRS, *cuando* el agente la construye, *entonces* existen pruebas que la cubren y la funcionalidad no se marca como terminada hasta que pasen.
- **StR-13:** *Dado* que el agente terminó de construir el producto que el usuario pidió, *cuando* el usuario acepta verlo, *entonces* el agente lo ejecuta y se lo muestra.
- **StR-14 (chat):** *Dado* que el usuario respondió todo en el chat, *cuando* exporta un documento a DOCX u ODT, *entonces* el documento incluye sus diagramas.
- **StR-15:** *Dada* una versión publicada del plugin, *cuando* se analiza su código y se ejecuta, *entonces* solo escucha en 127.0.0.1, no abre conexiones fuera del equipo y rechaza las peticiones que no traen el código de la sesión.
- **StR-19:** *Dado* que falla la exportación a DOCX, *cuando* el usuario pide el documento, *entonces* recibe Markdown y un aviso, sin perder respuestas.
- **StR-22:** *Dado* que el usuario delega una pregunta, *cuando* el agente responde por él, *entonces* la respuesta aparece como suposición que el usuario puede corregir.
- **StR-23:** *Dado* que una prueba falla, *cuando* se informa al usuario, *entonces* recibe una explicación sin tecnicismos de qué ocurre y de que el producto aún no está terminado.
- **StR-25:** *Dado* que el agente llega a una pregunta, *cuando* abre la interfaz y el usuario responde, *entonces* el agente recibe las respuestas sin que el usuario las copie.
- **StR-26 (cierre):** *Dado* que el usuario cierra la interfaz tras responder 3 de 7 preguntas, *cuando* el agente lo detecta, *entonces* conserva las 3 respuestas y ofrece continuar.
- **StR-26 (error):** *Dado* que la interfaz no carga, *cuando* el agente lo detecta, *entonces* informa al usuario en lenguaje llano y ofrece responder en el chat.
- **StR-27:** *Dado* que el usuario eligió responder en el chat, *cuando* llega una pregunta, *entonces* el agente la hace en el chat sin abrir la interfaz.
- **StR-27 (cambio):** *Dado* que el usuario está respondiendo en la interfaz, *cuando* elige seguir en el chat, *entonces* el agente continúa en la siguiente pregunta sin perder respuestas.
- **StR-28:** *Dado* un producto con funcionalidades probadas, *cuando* el usuario abre el tablero, *entonces* cada cosa que pidió aparece con el estado de su prueba.
- **StR-29:** *Dado* que el producto se terminó, *cuando* el usuario abre el informe de seguridad, *entonces* ve cada riesgo cubierto y pendiente explicado sin tecnicismos.
- **StR-29 (claves):** *Dado* que se encontró una clave escrita en el código, *cuando* se muestra el informe, *entonces* aparecen el archivo y la línea, nunca el valor.
- **StR-30:** *Dados* un BRS y una StRS aprobados, *cuando* el agente genera la SyRS y la SRS, *entonces* solo pregunta cuando falta una decisión, y describe cada opción por su resultado, sin tecnicismos.
- **StR-30 (aprobación):** *Dado* que el agente terminó la SyRS y la SRS, *cuando* el usuario las revisa, *entonces* el agente le pregunta si las revisó y si desea aprobarlas o pedir cambios.
- **StR-31:** *Dado* que al equipo del usuario le falta Go, *cuando* inicia el plugin, *entonces* el agente explica en lenguaje llano qué falta y pide permiso antes de instalar nada.
- **StR-33:** *Dado* que la interfaz está abierta esperando respuestas, *cuando* el usuario escribe en el chat, *entonces* el agente le responde; y mientras nadie escribe ni termina, el agente no hace consultas.
- **StR-34:** *Dado* que el producto pasó todas sus pruebas, *cuando* el agente intenta darlo por terminado, *entonces* existe un linter configurado o la negativa del usuario está registrada.
- **StR-35:** *Dado* que el producto terminó, *cuando* el agente prepara la entrega, *entonces* el README.md existe, tiene el título centrado y sus enlaces apuntan a archivos que existen.

## 7. Propuestas pendientes de decisión

### 7.1 Cómo ganar la confianza del usuario (StR-15 a StR-17)

La confianza se gana con pruebas que cualquiera pueda revisar, no con promesas. Propuestas, de menor a mayor esfuerzo:

1. **Código abierto y legible.** Repositorio público, licencia libre y nada ofuscado ni minificado.
2. **Declaración de seguridad en lenguaje llano.** Una página corta que diga qué hace el plugin, qué archivos escribe y qué no puede controlar (R-06). La honestidad sobre el límite genera más confianza que prometer "100 % privado".
3. **Comprobación pública sin conexiones externas.** En cada versión, una prueba visible que confirme que el plugin solo escucha en el propio equipo y no se conecta fuera de él.
4. **Permisos mínimos declarados.** Pedir al agente solo leer y escribir en la carpeta del proyecto y abrir solo la página local de la interfaz.
5. **Versiones verificables.** Una huella de cada archivo fuente publicada con cada versión, para que nadie pueda alterar el plugin sin que se note.
6. **Comando de transparencia.** Una orden que muestre al usuario, antes de empezar, qué archivos creará y dónde.
7. **Revisión externa.** Más adelante, pedir a un tercero de seguridad que revise el plugin y publicar su informe.

### 7.2 Rendimiento (StR-20, R-01)

**Decisión:** Go, compilado en el equipo del usuario a partir del código fuente (R-01, R-08). Es compilado, no exige herramientas de C y su biblioteca estándar cubre lo que el plugin necesita. Los tiempos objetivo medibles se definen en la SyRS.

### 7.3 Diferenciación (StR-21)

Los encuestados piden seguridad y algo nuevo. El diseño para no técnicos ya diferencia al plugin, pero no se ve a simple vista. Propuestas de rasgo nuevo:

1. **Tablero de lo que pediste.** Una vista tipo semáforo que relaciona cada cosa que pidió el usuario con su prueba y su estado: cumple, no cumple o pendiente. Responde a la vez a StR-12, StR-19 y StR-23.
2. **Informe de seguridad del proyecto.** Al terminar, un resumen en lenguaje llano de qué riesgos de seguridad y privacidad se cubrieron en el producto del usuario y cuáles quedan pendientes. Ataca el problema de origen: proyectos con inseguridades.
3. **"¿Por qué?" en cada decisión.** El usuario pregunta por qué se tomó cualquier decisión y recibe la necesidad de la que viene, con un diagrama si ayuda.
4. **Paquete para la empresa.** Una página que el usuario entrega a quien revisa su producto: requisitos, pruebas y resultados.

**Decisión:** el rasgo distintivo es una interfaz visual propia para responder y ver resultados (StR-24 a StR-27). La versión 1 incluye en ella el tablero (StR-28) y el informe de seguridad (StR-29).

### 7.4 Diagramas (StR-14, StR-23)

**Decisión:** el plugin genera sus propios diagramas, sin librerías ni servicios externos, y un skill basado en la teoría de la carga cognitiva le indica al agente cuándo usarlos y cómo explicar (StR-32). Los tipos de diagrama y cómo se insertan en cada formato se definen en la SyRS.
