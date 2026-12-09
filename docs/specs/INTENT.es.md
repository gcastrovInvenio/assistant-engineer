# INTENT: de qué trata este plugin

> Documento de intención. Explica el problema, la idea y los principios del plugin antes de entrar en la especificación formal.
> Para el diseño detallado, ver [Plugin de requisitos - Documento de diseño v2 (ES).md](./Plugin%20de%20requisitos%20-%20Documento%20de%20dise%C3%B1o%20v2%20(ES).md).

## 1. El problema

Cada vez más personas sin formación técnica construyen software con ayuda de agentes de IA (los llamados *vibe-coders*, y no desarrolladores en general). Pueden convertir una idea en algo que funciona, pero el resultado rara vez cumple los estándares de calidad que exige una empresa:

- Se introducen fallos de seguridad sin saberlo.
- Se repiten malas prácticas.
- Se toman decisiones de arquitectura que luego no escalan o no se pueden mantener.

La causa de fondo no es la herramienta, sino que **no se define bien qué se quiere construir antes de construirlo**. Nadie investiga, consulta ni deja por escrito los requisitos.

## 2. La idea

Un plugin para agentes de programación que **entrevista al usuario por fases** y convierte su idea en un conjunto de documentos de requisitos que siguen una estructura reconocida y los principios de calidad de la **ingeniería de requisitos**.

El objetivo es que una persona sin experiencia técnica pueda llevar su idea al mundo empresarial con menos errores, apoyándose en buenas prácticas de ingeniería de requisitos, sin necesidad de conocerlas.

Plataformas previstas para la primera fase: **Claude Code** y **OpenCode**.

## 3. Cómo funciona (a alto nivel)

La ingeniería de requisitos busca responder una pregunta: *¿estamos construyendo la solución correcta para el problema que se nos pidió resolver?* El plugin guía al usuario por cuatro niveles, de lo más general a lo más técnico:

```mermaid
flowchart LR
    BRS["BRS<br/>¿Por qué existe<br/>el proyecto?"] --> StRS["StRS<br/>¿Qué necesitan<br/>los usuarios?"]
    StRS --> SyRS["SyRS<br/>¿Qué debe hacer<br/>el sistema?"]
    SyRS --> SRS["SRS<br/>¿Qué debe hacer<br/>el software?"]
    SRS --> EXP["Exportación"]
```

| Documento | Qué captura |
|---|---|
| **BRS** (Business Requirements Specification) | La motivación del negocio: el problema, los objetivos y por qué vale la pena resolverlo. |
| **StRS** (Stakeholder Requirements Specification) | Los intereses y necesidades de las personas involucradas y de los usuarios objetivo. |
| **SyRS** (System Requirements Specification) | La traducción de esas necesidades a lenguaje técnico del sistema completo. |
| **SRS** (Software Requirements Specification) | La especificación concreta del software a construir. |

Reglas del recorrido:

- **No se salta ninguna fase.** Cada una se cierra con una lista de comprobación y con la aprobación explícita del usuario.
- **Iteración**: dentro de una fase se repite el ciclo de preguntas y revisión hasta resolver dudas y reducir riesgos.
- **Recursión**: el resultado aprobado de una fase se baja al siguiente nivel como punto de partida.
- **Trazabilidad**: debe existir un hilo que se pueda auditar desde cada requisito del software hasta la justificación de negocio que lo originó. Es el principio que sostiene todo lo demás.
- **Escala**: a partir del BRS el agente clasifica el proyecto como pequeño o grande; los pequeños reciben un conjunto reducido de documentos.

## 4. Qué es un buen requisito

El plugin revisa cada requisito contra un conjunto de características de calidad. Expresadas con palabras propias, un requisito debe ser:

- **Necesario**: si se elimina, aparece una carencia real.
- **Inequívoco**: admite una sola interpretación.
- **Completo**: se entiende por sí mismo, sin notas ni aclaraciones externas.
- **Singular**: expresa una sola capacidad.
- **Factible**: se puede cumplir con los recursos disponibles.
- **Verificable**: se puede comprobar que se cumplió.
- **Correcto**: refleja fielmente la necesidad original.
- **Conforme**: sigue la plantilla aprobada.

Además, el plugin distingue dos comprobaciones:

- **Verificación**: ¿los requisitos están bien redactados?
- **Validación**: ¿los requisitos describen el sistema que el interesado realmente necesita?

### Marcadores pendientes

Expresiones como *"por definir"* o *"por resolver"* solo se toleran durante la planificación. Si se usan, deben llevar una fecha límite para resolverse. **Un documento con marcadores pendientes no puede pasar a la siguiente fase.**

## 5. Cómo habla el plugin con el usuario

El público objetivo no tiene formación técnica, así que la forma de preguntar es tan importante como el contenido.

**¿Qué es un concepto técnico?** Para este proyecto: *un concepto que requiere una herramienta intelectual o física que la mayoría de las personas (más del 50 %) no posee.* Esos conceptos no se le presentan al usuario sin explicación.

Principios de comunicación, inspirados en la teoría de la carga cognitiva (el aprendizaje funciona mejor cuando no satura la memoria de trabajo):

- **Texto breve primero.** Explicaciones cortas; la hipótesis inicial es no pasar de dos párrafos (pendiente de validar con usuarios reales).
- **Diagramas cuando el concepto es complejo.** El canal visual alivia la carga del texto. Se descarta el audio/vídeo por su coste en tokens.
- **Ejemplos y analogías concretas**, nunca genéricas.
- **Rigor en el documento, sencillez en la conversación.** El usuario conversa en lenguaje llano; el documento final sí debe quedar completo y formal.

## 6. Validación con el público objetivo

Antes de cerrar el StRS se entrevista a vibe-coders y no desarrolladores reales para entender cómo escriben sus prompts y qué consideran "fácil". Cuestionario inicial:

1. ¿Qué herramienta de IA usas y para qué?
2. Describe la última vez que la IA no hizo lo que querías. ¿Qué pasó?
3. ¿Cómo sabes si el resultado está bien?
4. Cuando te explican algo difícil, ¿prefieres ejemplo, analogía, diagrama o texto corto? ¿Por qué?
5. ¿Cuántos párrafos lees antes de aburrirte?
6. ¿Cuántas preguntas seguidas toleras antes de cansarte?
7. ¿En qué momento usarías un asistente que te ayude a definir tu proyecto antes de construirlo?
8. ¿Qué te haría abandonarlo?
9. Comparte un proyecto tuyo de ejemplo: ¿qué se rompió?

Las respuestas alimentan los requisitos de usabilidad del propio plugin.

## 7. Un proyecto que se define a sí mismo

El plugin se especifica usando el mismo proceso que va a automatizar:

1. Los cuatro documentos (BRS → StRS → SyRS → SRS) del plugin se redactan **a mano**, para descubrir los errores que comete una persona al hacerlo.
2. Esos documentos se corrigen con criterio propio y con ayuda de un agente.
3. Lo aprendido se convierte en las preguntas, listas de comprobación y plantillas del plugin.

Así, el plugin es a la vez el producto y el primer caso de prueba del proceso.

## 8. Estructura del repositorio

| Carpeta | Contenido |
|---|---|
| `Especificaciones/` | Documentos de requisitos del propio plugin (BRS, StRS, SyRS, SRS), el documento de diseño y este archivo. |
| `Plantillas/` | Plantillas que definen cómo deben verse los documentos generados. |
| `Plugin Source Code/` | Código fuente del plugin que se publicará. |

## 9. Licencias y contenido

- **Contenido propio**: todo el contenido del plugin y de este repositorio está redactado con palabras propias; no se reproduce texto de terceros con licencia restringida.
- **Plantillas**: se basan en el material de requisitos (BRD/PRD) de `microsoft/hve-core`, publicado bajo **CC BY 4.0**, que permite copiar, adaptar y distribuir con atribución.
- **Diagramas**: se contempla usar el skill `diagram-design` (licencia MIT) para generar diagramas legibles.
- El plugin será de uso libre.
