# Convenciones de la bóveda

Lo que las reglas de kensa comprueban.

## Frontmatter

Obligatorio, con `tipo` ∈ {inbox, proyecto, tarea, estudio, documentacion, conocimiento, recurso, reunion, diaria, semanal, area, idea, historia, decision, entrega, home, sistema}.

## Propiedades por tipo (de las plantillas)

- area: —
- decision: estado, proyecto, creada
- diaria: fecha
- documentacion: tecnologia, estado, actualizada, tags
- entrega: proyecto, fecha, estado, rama, historias, bloqueadas, consumo_5h
- recurso: estado, creada (y formato, url, autor, tags u origen, capturada según plantilla)
- historia: id, proyecto, estado, prioridad, riesgo, tamano, origen, rama, entrega, consumo_5h, creada
- idea: estado, proyecto, origen, creada, historias
- estudio: materia, estado, fuente, creada, tags
- conocimiento: creada, tema, tags, fuente
- inbox: creada, tags
- proyecto: estado, prioridad, area, inicio, fecha_limite, tags
- reunion: fecha, proyecto, asistentes
- semanal: semana
- tarea: estado, prioridad, proyecto, fecha_limite, creada

## Valores de `estado` permitidos

- proyecto: activo / completado / archivado
- tarea: pendiente / en-curso / hecha
- recurso: por-leer / leyendo / leído
- idea: nueva / refinada / descartada
- historia: borrador / lista / en-curso / revision / hecha / bloqueada
- decision: propuesta / aceptada
- entrega: pendiente / aprobada
- documentacion: borrador / activo
- estudio: en-curso (y otros no definidos: no validar)

## Formatos

- Fechas `YYYY-MM-DD`; `semana` con formato `GGGG-Www`.
- Nombres de nota sin `\ / : * ? " < > |`.
- Tareas pequeñas: `- [ ] texto 📅 YYYY-MM-DD`.

## Enlaces

- Toda nota debe enlazar al menos a una nota existente.
- No enlazar a notas inexistentes.

## Carpetas

- `00 Inbox`
- `01 Proyectos`
- `02 Areas`
- `03 Conocimiento`
- `04 Estudio`
- `05 Documentacion`
- `06 Diario`
- `07 Archivo`
- `08 Sistema`: plantillas; se excluyen de las reglas de contenido porque llevan marcadores `{{date:...}}`.
- `09 Adjuntos`
- `10 Fuentes`: crudas, solo lectura.
