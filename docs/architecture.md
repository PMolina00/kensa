# Architecture

Go identifiers are in Spanish (the project started as a personal tool); the table below maps the main ones.

## Packages

| Package | Responsibility |
|---|---|
| `cmd/kensa` | CLI: parses arguments, loads the vault, runs the rules, prints the report and sets the exit code. |
| `internal/boveda` ("vault") | Loads the vault once and exposes it as read-only data. |
| `internal/reglas` ("rules") | The `Regla` contract, the `Aviso` type, the self-registering registry and the rules (one file per rule). |
| `internal/informe` ("report") | Output formats: text and JSON, list or summary. |

## Main types

- `boveda.Boveda` (vault): `Raiz` (root), `Notas []*Nota` (notes, sorted by path), `Indice map[string][]*Nota` (by name without extension), `Adjuntos []string` (non-`.md` files). Methods `Resolver(target) *Nota` and `ExisteAdjunto(target) bool`.
- `boveda.Nota` (note): `Ruta` (relative path with `/`), `Nombre` (name), `Frontmatter map[string]any`, `TieneFrontmatter`, `FrontmatterValido`, `Cuerpo` (body), `CuerpoDesde` (first body line), `Lineas` (every line of the file) and `Enlaces []Enlace`.
- `boveda.Enlace` (wikilink): `Destino` (target), `Alias`, `Encabezado` (heading), `Incrustado` (embedded `![[...]]`), `Linea`. Links are extracted from the whole file except fenced and inline code.
- `reglas.Aviso` (warning): `Regla`, `Ruta`, `Linea`, `Mensaje`.
- `reglas.Regla` (rule): `ID()`, `Descripcion()`, `Revisar(*boveda.Boveda) []Aviso`.

Unquoted frontmatter dates are kept as the text that was written (not as `time.Time`) so that their format can be validated. An unclosed `---` block counts as `TieneFrontmatter` but not `FrontmatterValido`.

## Flow

1. `main` parses the arguments and resolves `--regla` against `reglas.Todas()`.
2. `boveda.Cargar` walks the folder (skipping every folder whose name starts with a dot, such as `.obsidian/`, `.git/` or `.trash/`) and builds notes, index and attachments.
3. Every selected rule receives the same `*Boveda` and returns its warnings.
4. `--carpeta` filters warnings by path prefix.
5. `informe` sorts by path, line and rule and writes text or JSON.
6. Exit code: 0 without warnings, 1 with warnings, 2 on error.

## Self-registration

Each rule calls `Registrar` from the `init()` of its own file; a duplicate id panics. Adding a rule therefore touches no existing file. `Todas()` returns the rules sorted by id.

## Rule contract

- Deterministic: same vault, same warnings.
- Read-only: rules never modify the vault or the loaded data, and never write files.
- No global state except the registry.
- Sortable warnings: `Ruta` relative with `/`, `Linea` >= 1 (1 when the warning applies to the whole note), `Mensaje` in English.
- No new dependencies: standard library, `gopkg.in/yaml.v3` and the internal packages.
