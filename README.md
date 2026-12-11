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

Los marketplaces de terceros no se actualizan solos. Para actualizar: `claude plugin update assistantengineer@assistantengineer`. Antes de instalar puedes revisar el código fuente y, ya instalado, pedirle al asistente que verifique las huellas de la versión.

## Uso

En la carpeta donde quieres crear el proyecto, escribe:

```text
/assistantengineer:start
```

El asistente te hace las preguntas por el chat, con opciones para elegir, y crea una carpeta con el nombre de tu proyecto en `snake_case` (por ejemplo `mi_tienda_de_velas`). No necesitas leer los documentos: te dice los supuestos, te resume cada documento y te pregunta si lo apruebas.

Cuando los cuatro documentos estén aprobados, pide la construcción del producto con:

```text
/goal Realiza el proyecto de acuerdo a los documentos.
```

Todo lo demás (ver el avance, exportar a Word, el tablero de pruebas, el informe de seguridad, qué archivos escribe el plugin, verificarlo) se pide con tus propias palabras en el chat; no hay que recordar comandos.

El progreso se guarda tras cada respuesta en `.assistantengineer/` dentro de la carpeta del proyecto y los documentos se escriben en `requirements/`. Más detalles en la [guía de usuario](docs/user-guide.md).

## Pruebas

```bash
make check
```

`make check` ejecuta formato, `go vet`, pruebas, auditoría de red y binarios, y la validación del plugin. 122 pruebas automáticas demuestran 76 de los 77 requisitos de software; el restante se comprueba por inspección. La tabla requisito → prueba está en [docs/testing.md](docs/testing.md).

## Seguridad y privacidad

- No abre ninguna conexión hacia fuera del equipo ni ningún puerto: las preguntas se hacen en el chat.
- Se distribuye solo como código fuente, con la biblioteca estándar de Go; el asistente lo comprueba cuando se lo pides.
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
