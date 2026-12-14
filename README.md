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

## Instalación

Necesitas [Claude Code](https://claude.com/claude-code) y [Go](https://go.dev/dl/) 1.22 o superior. Go solo se usa la primera vez, para compilar el ayudante en tu equipo.

Instálalo desde el marketplace, dentro de Claude Code:

```text
/plugin marketplace add gcastrovInvenio/assistant-engineer
/plugin install assistantengineer@assistantengineer
```

Para probarlo sin instalarlo, desde la raíz de este repositorio:

```bash
claude --plugin-dir .
```

### Codex

Instalación **experimental**: el empaquetado está escrito según la documentación pública de Codex y todavía no se ha probado en un Codex instalado.

```bash
codex plugin marketplace add gcastrovInvenio/assistant-engineer
```

Después abre `codex`, entra en `/plugins` e instala `assistantengineer`. Codex no tiene comandos de plugin: para empezar escribe `$assistantengineer` seguido de tu idea. El aviso al reanudar un proyecto es un hook que Codex te pedirá aprobar en `/hooks`; si no lo apruebas, el plugin funciona igual y se reanuda al invocar la skill.

## Actualizar

Los marketplaces de terceros no se actualizan solos. Para traer la última versión publicada:

```bash
claude plugin update assistantengineer@assistantengineer
```

Dentro de una sesión de Claude Code también puedes usar `/plugin`. La nueva versión se aplica al reiniciar la sesión. Si lo pruebas con `--plugin-dir`, no hace falta actualizar: usa siempre el código de la carpeta.

## Uso

En la carpeta donde quieres crear el proyecto, escribe:

```text
/assistantengineer:start
```

El asistente te da un enlace a una página en tu navegador con todas las preguntas de la ronda (si la página no puede abrirse, te las hace en el chat), con opciones para elegir, y crea una carpeta con el nombre de tu proyecto en `snake_case` (por ejemplo `mi_tienda_de_velas`). No necesitas leer los documentos: te dice los supuestos, te resume cada documento y te pregunta si lo apruebas.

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

- No abre ninguna conexión hacia fuera del equipo. El único puerto es el de la página de preguntas: solo en tu propio equipo (`127.0.0.1`), solo mientras hay preguntas abiertas y con un enlace de un solo uso; se cierra sola tras dos horas sin uso.
- Se distribuye solo como código fuente, con la biblioteca estándar de Go; el asistente lo comprueba cuando se lo pides.
- El informe de seguridad señala dónde hay un secreto, nunca su valor.
- No puede controlar lo que el agente de programación envía a su propio proveedor de modelos.

Más detalles en [SECURITY.md](SECURITY.md) y [docs/security.md](docs/security.md).

## Requisitos

El plugin genera cuatro documentos para cada proyecto, en este orden: BRS → StRS → SyRS → SRS. El BRS (*Business Requirements Specification*) recoge por qué existe el proyecto; solo existe como plantilla aquí, porque los requisitos de este plugin parten del StRS.

| Documento | Responde a |
|---|---|
| [BRS](templates/BRS.md) (plantilla) | ¿Por qué existe el proyecto y qué necesita el negocio? |
| [StRS](docs/requirements/StRS.md) | ¿Qué necesita cada persona? |
| [SyRS](docs/requirements/SyRS.md) | ¿Qué debe hacer el sistema? |
| [SRS](docs/requirements/SRS.md) | ¿Qué debe hacer el software y cómo se prueba? |

## Licencia

MIT, ver [LICENSE](LICENSE). La forma general de las plantillas se inspira en el material BRD/PRD de [microsoft/hve-core](https://github.com/microsoft/hve-core) (CC BY 4.0); la atribución completa está en [NOTICE](NOTICE).
