# Plugin de requisitos: Documento de diseño (v2)

Dec 2, 2026 · Estado: borrador para revisión · Reemplaza a la versión anterior

## 1. Propósito

Plugin de entrevista guiada por fases para vibe-coders y no desarrolladores. Convierte una idea en cuatro documentos de requisitos que siguen una estructura reconocida y los principios de calidad de la ingeniería de requisitos. Todo el contenido se redacta con palabras propias. El plugin es de uso libre.

## 2. Usuarios y alcance

- Usuarios principales: personas que dirigen el desarrollo de software y necesitan una especificación estandarizada antes de empezar.
- Tipos de proyecto: cualquier proyecto de software (web, móvil, APIs, automatizaciones, sistemas de datos, arquitecturas en tiempo real o asíncronas).
- Escala: el agente clasifica cada proyecto como pequeño o grande a partir del BRS. Los pequeños reciben un conjunto reducido de documentos; los grandes, el conjunto completo.
- Plataformas (fase 1): Claude Code y OpenCode. Codex queda para después.

## 3. Política de idioma

- Todo lo que contiene el plugin (prompts, listas de comprobación, plantillas, instrucciones internas) está en inglés.
- Todo lo que el agente escribe para el usuario (preguntas, explicaciones, documentos generados) está en el idioma que el usuario elige al inicio de la sesión.
- La primera pregunta de cada sesión es el idioma.

## 4. Modelo de fases

BRS (motivación de negocio) → StRS (necesidades de los interesados) → SyRS (requisitos del sistema) → SRS (requisitos de software) → Exportación.

Reglas para cada fase:

1. El agente ejecuta la lista de comprobación de la fase sobre el borrador.
2. Si algún punto falla, el agente hace preguntas de seguimiento dirigidas y revisa. La siguiente fase permanece bloqueada.
3. Cuando la lista se cumple, el usuario revisa y aprueba. Solo entonces se abre la siguiente fase.
4. El usuario no puede saltarse una fase. La aprobación es la única forma de avanzar.

Cada fase produce un documento: cuatro en total para un proyecto grande, un conjunto reducido para uno pequeño.

## 5. Clasificación del tamaño del proyecto

El agente lee el BRS y evalúa estas señales. El proyecto es grande si se cumplen tres o más, o si la duración aproximada supera los 6 meses:

- Número de usuarios mayor a 1000.
- Arquitectura compleja. Se considera compleja si cumple cualquiera de estas condiciones: necesita un servidor dedicado; maneja datos en tiempo real; integra servicios externos que requieren permisos especiales con aprobación; necesita servicios en la nube.
- Requiere datos sensibles.
- Requiere procesos legales.
- Requiere mano de obra para tareas manuales.
- Duración aproximada mayor a 6 meses.

El agente indica su clasificación y su razonamiento, y el usuario la confirma o la corrige.

## 6. Manejo de datos sensibles

- Si el proyecto requiere datos personales de cualquier tipo, el agente advierte al usuario y le recomienda importar un documento legal sobre la protección de datos vigente en su país.
- El plugin no incorpora leyes de un país concreto. Solo señala la necesidad y sugiere qué revisar.
- Los datos sensibles también activan sugerencias sobre seguridad, privacidad, retención y control de acceso en las secciones SRS correspondientes.

## 7. Entrevista y persistencia

- El progreso se guarda entre sesiones en un almacenamiento persistente, para que el usuario pueda pausar y retomar en cualquier fase o pregunta.
- El estado guardado incluye: idioma, nombre del proyecto, clasificación de tamaño, fase actual, respuestas, resultados de las listas de comprobación y estado de aprobación.
- El mecanismo de almacenamiento se decide en la implementación (por ejemplo, un archivo de estado local al proyecto).

## 8. Salidas y formatos

- Formato por defecto: DOCX. El agente pregunta al usuario; las opciones son DOCX (por defecto), ODT y Markdown.
- Los diagramas se escriben en Mermaid, se renderizan como imagen y se incrustan en el documento elegido.
- Los diagramas explican el flujo del sistema y por qué es importante cada parte, pensados para no desarrolladores.

## 9. Listas de comprobación de calidad

Cada fase tiene una lista de comprobación. Para cada requisito, el agente verifica las características de un buen requisito: no ambiguo, completo, consistente, verificable, factible, trazable a una necesidad superior y enunciado de forma individual.

Para temas de arquitectura, la lista cubre seguridad, privacidad, rendimiento, diseño de bases de datos, comportamiento en tiempo real o asíncrono, y tipo de API.

## 10. Criterios de aceptación

- Formato: Given-When-Then (Dado-Cuando-Entonces) para cada requisito funcional.
- Cada criterio debe poder verificarse mediante una prueba o un resultado observable.

## 11. Plan de validación

1. Revisión del autor contra este diseño y las listas de comprobación.
2. Revisión por un profesional con experiencia en ingeniería de requisitos, que aprueba o rechaza el resultado.
3. Piloto con vibe-coders y no desarrolladores reales, midiendo si el SRS resultante es utilizable por un desarrollador.

## 12. Decisiones abiertas

- Confirmar la regla de clasificación de tamaño (tres señales o más, o duración mayor a 6 meses).
- Mecanismo de persistencia del estado de la entrevista.
- Flujo de renderizado de Mermaid a imagen, y si funciona en entornos sin conexión.
- Ítems exactos de las listas de comprobación por fase (se redactarán con un modelo más potente).
- Diferencias de empaquetado entre los plugins de Claude Code y de OpenCode.

## 13. Riesgos

- Los no desarrolladores pueden responder de forma vaga; se mitiga con preguntas de seguimiento dirigidas.
- Las herramientas de exportación pueden no estar disponibles en algunos entornos; se mitiga usando Markdown como alternativa.
- Derechos de autor: redactar todo con palabras propias; no reproducir textos de terceros.
