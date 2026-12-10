<div align="center">

<h1 align="center">Assistant Engineer</h1>

**De una idea a requisitos revisados y trazables, antes de escribir una sola línea de código.**

</div>

---

## El problema

Los agentes de IA permiten pasar de una idea a algo que funciona en muy poco tiempo. Pero que funcione no significa que cumpla lo que exige un proyecto serio: aparecen fallos de seguridad que nadie vio, malas prácticas repetidas y decisiones de arquitectura que no escalan. La causa de fondo es que nadie define bien qué se quiere construir antes de construirlo.

Assistant Engineer es un plugin para agentes de programación que entrevista por fases y convierte una idea en cuatro documentos de requisitos: negocio (BRS), interesados (StRS), sistema (SyRS) y software (SRS). No deja cerrar una fase hasta que el documento está completo, pasa las comprobaciones de calidad y se aprueba de forma explícita.

## Para quién es

Para quienes quieren que sus proyectos cumplan estándares de calidad robustos: requisitos claros, trazables y probados antes de construir, aunque el código lo escriba un agente.

## Qué hace

- Entrevista con pocas preguntas cortas, en el idioma del usuario, y redacta el BRS y el StRS.
- Deriva la SyRS y el SRS de los documentos aprobados, sin repetir la entrevista.
- Bloquea cada fase hasta que pasa sus comprobaciones y el usuario la aprueba con sus propias palabras.
- Enlaza cada requisito con el de arriba (`BR → StR → SyR → SwR`) y cada requisito de software con su prueba *Dado / Cuando / Entonces*.
- Guía la construcción del producto y muestra un tablero semáforo que relaciona cada cosa pedida con sus pruebas.
- Exporta los documentos a DOCX, ODT o Markdown, con diagramas.

## Cómo usarlo

Necesitas [Claude Code](https://claude.com/claude-code) y [Go](https://go.dev/dl/) 1.22 o superior. Go solo se usa la primera vez, para compilar el ayudante en tu equipo.

Instala con un solo comando (necesita Claude Code 2.1.292 o superior):

```bash
claude plugin install assistantengineer --marketplace gcastrovInvenio/assistant-engineer
```

Dentro de una sesión de Claude Code también sirve `/plugin install assistantengineer --marketplace gcastrovInvenio/assistant-engineer`.

Los marketplaces de terceros no se actualizan solos. Para actualizar: `claude plugin update assistantengineer@assistantengineer`. Antes de instalar puedes revisar el código fuente y, con `/assistantengineer:verify`, comprobar las huellas de la versión instalada.

Después, en la carpeta de tu proyecto:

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

El progreso se guarda tras cada respuesta en `.assistantengineer/` y los documentos se escriben en `requirements/`. Más detalles en la [guía de usuario](docs/user-guide.md).

## Pruebas

```bash
make check
```

`make check` ejecuta formato, `go vet`, pruebas, auditoría de red y binarios, y la validación del plugin. 122 pruebas automáticas demuestran 76 de los 77 requisitos de software; el restante se comprueba por inspección. La tabla requisito → prueba está en [docs/testing.md](docs/testing.md).

## Seguridad y privacidad

- No abre ninguna conexión hacia fuera del equipo. La interfaz escucha solo en `127.0.0.1` y rechaza cualquier petición sin un código de un solo uso.
- Se distribuye solo como código fuente, con la biblioteca estándar de Go; `/assistantengineer:verify` lo comprueba.
- El informe de seguridad señala dónde hay un secreto, nunca su valor.
- No puede controlar lo que el agente de programación envía a su propio proveedor de modelos.

Más detalles en [SECURITY.md](SECURITY.md) y [docs/security.md](docs/security.md).

## Requisitos

| Documento | Responde a |
|---|---|
| [StRS](docs/requirements/StRS.md) | ¿Qué necesita cada persona? |
| [SyRS](docs/requirements/SyRS.md) | ¿Qué debe hacer el sistema? |
| [SRS](docs/requirements/SRS.md) | ¿Qué debe hacer el software y cómo se prueba? |

## Licencia

MIT, ver [LICENSE](LICENSE). La forma general de las plantillas se inspira en el material BRD/PRD de [microsoft/hve-core](https://github.com/microsoft/hve-core) (CC BY 4.0); la atribución completa está en [NOTICE](NOTICE).
