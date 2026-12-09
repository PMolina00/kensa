# Vault conventions

kensa checks one specific way of organizing an Obsidian vault: the author's own. The rules hard-code the conventions below (folder names, note types, property names and `estado` values are in Spanish because the vault is). If your vault follows different conventions, some rules will report warnings that do not apply to you; use `--regla` to run only the rules that fit.

## Folders

| Folder | Purpose | Effect on the rules |
|---|---|---|
| `00 Inbox` | quick captures | exempt from `nota-huerfana` |
| `01 Proyectos` | projects | |
| `02 Areas` | areas of responsibility | |
| `03 Conocimiento` | knowledge notes | |
| `04 Estudio` | study notes | |
| `05 Documentacion` | technical documentation | |
| `06 Diario` | daily and weekly notes | exempt from `nota-huerfana` |
| `07 Archivo` | archive | exempt from `nota-huerfana` and `tarea-formato` |
| `08 Sistema` | templates (they contain placeholders such as `{{date:...}}`) | skipped by every content rule |
| `09 Adjuntos` | attachments | |
| `10 Fuentes` | raw, read-only sources | skipped by every content rule |

"Every content rule" means all rules except `nombre-invalido`, `nombre-duplicado` and `nota-vacia`, which check every folder. Hidden folders (name starting with a dot) are never scanned.

## Frontmatter

Every note has YAML frontmatter with a `tipo` (type) property, one of:
`inbox`, `proyecto`, `tarea`, `estudio`, `documentacion`, `conocimiento`, `recurso`, `reunion`, `diaria`, `semanal`, `area`, `idea`, `historia`, `decision`, `entrega`, `home`, `sistema`.

## Required properties per type

| `tipo` | Required properties |
|---|---|
| `area`, `home`, `sistema` | none |
| `decision` | estado, proyecto, creada |
| `diaria` | fecha |
| `documentacion` | tecnologia, estado, actualizada, tags |
| `entrega` | proyecto, fecha, estado, rama, historias, bloqueadas, consumo_5h |
| `recurso` | estado, creada (`capturada` is accepted instead of `creada`) |
| `historia` | id, proyecto, estado, prioridad, riesgo, tamano, origen, rama, entrega, consumo_5h, creada |
| `idea` | estado, proyecto, origen, creada, historias |
| `estudio` | materia, estado, fuente, creada, tags |
| `conocimiento` | creada, tema, tags, fuente |
| `inbox` | creada, tags |
| `proyecto` | estado, prioridad, area, inicio, fecha_limite, tags |
| `reunion` | fecha, proyecto, asistentes |
| `semanal` | semana |
| `tarea` | estado, prioridad, proyecto, fecha_limite, creada |

A property counts as present even if its value is empty.

## Allowed `estado` values

| `tipo` | Allowed values |
|---|---|
| `proyecto` | activo, completado, archivado |
| `tarea` | pendiente, en-curso, hecha |
| `recurso` | por-leer, leyendo, leído |
| `idea` | nueva, refinada, descartada |
| `historia` | borrador, lista, en-curso, revision, hecha, bloqueada |
| `decision` | propuesta, aceptada |
| `entrega` | pendiente, aprobada |
| `documentacion` | borrador, activo |

Other types (including `estudio`) are not checked. Values are compared exactly (case and accents matter); an empty `estado` is not reported.

## Formats

- Date properties (`creada`, `fecha`, `inicio`, `fecha_limite`, `actualizada`, `capturada`) use `YYYY-MM-DD`; `semana` uses ISO week `GGGG-Www` (W01 to W53).
- Note names contain none of `\ : * ? " < > |` and do not start or end with a space or a dot.
- Note names are unique across folders, ignoring case (`nombre-duplicado`).
- Tasks are written `- [ ] text 📅 YYYY-MM-DD` (the Obsidian Tasks due-date emoji). An open task needs a date and some text; a done task (`- [x]`) is only checked for invalid dates.

## Links

- Wikilinks are resolved by note name: leading folders and the `.md` extension are ignored.
- A target with a known attachment extension (`.png`, `.pdf`, `.mp3`, ...) is reported as a missing attachment instead of a missing note.
- An empty note (no frontmatter, no body) is reported by `nota-vacia` only; `frontmatter-ausente` and `nota-huerfana` skip it.
- Every note should link to at least one existing note or receive a link (`nota-huerfana`). Notes of type `home`, `sistema`, `diaria` and `semanal` are exempt.
