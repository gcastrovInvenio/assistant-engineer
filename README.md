<div align="center">

<img src=".claude-plugin/icon.png" alt="Icono de Assistant Engineer" width="128">

<h1 align="center">Assistant Engineer</h1>

**De una idea a requisitos revisados y trazables, antes de escribir una sola línea de código.**

Un plugin para agentes de programación pensado para quienes quieren proyectos que cumplan estándares de calidad robustos.
Entrevista por fases y convierte una idea en cuatro documentos de requisitos: negocio, interesados, sistema y software.

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Claude Code](https://img.shields.io/badge/Claude%20Code-plugin-D97757)
![Red](https://img.shields.io/badge/red-sin%20conexiones%20salientes-2ea44f)
![Licencia](https://img.shields.io/badge/licencia-MIT-blue)

[El problema](#-el-problema) ·
[Cómo funciona](#-cómo-funciona) ·
[Estructura](#-estructura-del-proyecto) ·
[Documentación](#-documentación) ·
[Instalación](#-instalación) ·
[Uso](#-uso-rápido)

</div>

---

## 💡 El problema

Los agentes de IA permiten pasar de una idea a algo que funciona en muy poco tiempo. Pero que funcione no significa que cumpla lo que exige un proyecto serio: aparecen fallos de seguridad que nadie vio, malas prácticas repetidas y decisiones de arquitectura que no escalan.

La causa de fondo no es la herramienta. Es que **nadie define bien qué se quiere construir antes de construirlo**.

## 🧭 La idea

Assistant Engineer aplica la disciplina de la ingeniería de requisitos a cada proyecto: hace las preguntas que haría una ingeniera de requisitos, **pocas, precisas y en el idioma de quien responde**, y no deja cerrar una fase hasta que el documento está completo, pasa las comprobaciones de calidad y se aprueba de forma explícita. El resultado es una base sólida y verificable sobre la que construir.

Los documentos siguen la estructura y los criterios de calidad habituales de la ingeniería de requisitos. El plugin no reproduce el texto de ninguna norma y, a propósito, sus nombres públicos no las citan ([ADR 0013](docs/adr/0013-own-words-mit-licence-neutral-names.md)).

## ⚙️ Cómo funciona

```mermaid
flowchart LR
    IDEA(["💡 Idea"]) --> BRS
    BRS["<b>BRS</b><br/>¿Por qué existe<br/>el proyecto?"] -->|aprobado| StRS
    StRS["<b>StRS</b><br/>¿Qué necesita<br/>cada persona?"] -->|aprobado| SyRS
    SyRS["<b>SyRS</b><br/>¿Qué debe hacer<br/>el sistema?"] -->|aprobado| SRS
    SRS["<b>SRS</b><br/>¿Qué debe hacer<br/>el software?"] -->|aprobado| BUILD
    BUILD["🛠️ Construcción<br/>y pruebas"] --> BOARD(["🚦 Tablero<br/>semáforo"])
```

| Paso | Documento | Responde a | Cómo se obtiene |
|:---:|---|---|---|
| 1 | **BRS** · negocio | ¿Por qué existe este proyecto? | Entrevista |
| 2 | **StRS** · interesados | ¿Qué necesita cada persona que lo usa o a la que afecta? | Entrevista |
| 3 | **SyRS** · sistema | ¿Qué debe hacer el sistema completo, y con qué calidad? | Derivado de los anteriores |
| 4 | **SRS** · software | ¿Qué debe hacer exactamente el software y cómo se prueba? | Derivado de los anteriores |

Cada requisito apunta al de arriba (`BR → StR → SyR → SwR`) y cada requisito de software lleva una prueba escrita como *Dado / Cuando / Entonces*. Tras las cuatro aprobaciones, el plugin guía la construcción y muestra un **tablero semáforo** que relaciona cada cosa pedida con sus pruebas. Nada se da por terminado mientras una prueba falle.

### Principios

| | Principio | En la práctica |
|:---:|---|---|
| 🗣️ | **Lenguaje claro** | Preguntas cortas, en el idioma del usuario, con ejemplos de su propio proyecto |
| 🚪 | **Fases con puerta** | Comprobaciones automáticas, lista de calidad y aprobación explícita; ninguna fase se salta |
| 🔗 | **Trazabilidad completa** | Cada requisito enlaza con su origen y con su prueba |
| 🔒 | **Todo local** | Ninguna conexión saliente; la interfaz escucha solo en `127.0.0.1` con un código de un solo uso |
| 📖 | **Solo código fuente** | Sin binarios: el ayudante se compila en el equipo del usuario con la biblioteca estándar de Go |
| 🔍 | **Auditable** | `/assistantengineer:verify` comprueba red, binarios y huellas SHA-256 |

## 📁 Estructura del proyecto

```text
.
├── .claude-plugin/       Manifiesto, marketplace e icono
├── cmd/ · internal/      Ayudante en Go (~8 000 líneas, solo biblioteca estándar)
├── commands/ · skills/   Comandos y habilidades para el agente
├── templates/            Plantillas BRS, StRS, SyRS y SRS
├── checklists/           Listas de calidad por fase
├── web/                  Interfaz local para responder preguntas
├── launcher/ · hooks/    Lanzador (sh / cmd) y hook de inicio de sesión
├── docs/                 Guías, arquitectura, seguridad, requisitos y 14 ADR
└── Makefile              Comandos de desarrollo (make check)
```

## 📚 Documentación

| Documento | Contenido |
|---|---|
| [Requisitos de los interesados (StRS)](docs/requirements/StRS.md) | Qué necesita cada persona que usa o se ve afectada por el plugin |
| [Requisitos del sistema (SyRS)](docs/requirements/SyRS.md) | Qué debe hacer el sistema completo, y con qué calidad |
| [Requisitos de software (SRS)](docs/requirements/SRS.md) | Qué debe hacer el software y cómo se prueba cada requisito |
| [Guía de usuario](docs/user-guide.md) | Una sesión de principio a fin, en palabras sencillas |
| [Arquitectura](docs/architecture.md) · [Seguridad](docs/security.md) | Cómo está hecho y qué controles tiene |
| [Decisiones de arquitectura (ADR)](docs/adr/README.md) | Por qué se tomaron las decisiones principales |

## 🚀 Instalación

Necesitas [Claude Code](https://claude.com/claude-code) y [Go](https://go.dev/dl/) 1.22 o superior (solo para compilar el ayudante la primera vez; no se descarga nada al compilar).

En Claude Code, añade este repositorio como marketplace e instala el plugin:

```text
/plugin marketplace add gcastrovInvenio/assistant-engineer
/plugin install assistantengineer@assistantengineer
```

Para probarlo desde una copia local, sin instalarlo:

```bash
claude --plugin-dir .
```

## 🧪 Uso rápido

Dentro de Claude Code, en la carpeta de tu proyecto:

```text
/assistantengineer:start una tienda que vende velas por internet
```

| Comando | Qué hace |
|---|---|
| `/assistantengineer:start [idea]` | Empieza o retoma la entrevista |
| `/assistantengineer:status` | Fase actual, preguntas pendientes y aprobaciones |
| `/assistantengineer:show` | Tablero semáforo e informe de seguridad y privacidad |
| `/assistantengineer:export` | Exporta a DOCX (por defecto), ODT o Markdown, con diagramas |
| `/assistantengineer:build` | Construye el producto a partir de los requisitos aprobados y lo prueba |
| `/assistantengineer:transparency` | Qué archivos escribe el plugin y qué lee |
| `/assistantengineer:verify` | Auditoría propia: sin red, sin binarios, huellas de archivos |

El progreso se guarda tras cada respuesta en `.assistantengineer/` y los documentos se escriben en `requirements/`.

### Para desarrollar

```bash
make check
```

`make check` ejecuta formato, `go vet`, pruebas, auditoría de red y binarios, y la validación del plugin. Más detalles en [development.md](docs/development.md) y [AGENTS.md](AGENTS.md).

## 📄 Licencia y créditos

El plugin se publica bajo licencia **MIT** ([LICENSE](LICENSE)). Todo el texto y el código están escritos con palabras propias. La forma general de las plantillas se inspira en el material BRD/PRD de [microsoft/hve-core](https://github.com/microsoft/hve-core) (CC BY 4.0); la atribución completa está en [NOTICE](NOTICE).

<div align="center">
<sub>Hecho por Guillermo · 2026</sub>
</div>
