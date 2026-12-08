# kensa

[Leer en español](README.es.md)

A **read-only** command-line tool that checks an Obsidian vault (a folder of `.md` notes with YAML frontmatter and `[[wikilinks]]`) and lists warnings. It never modifies the vault.

It ships 11 rules covering frontmatter, broken links, orphan notes, note names, duplicate names and date formats. Warning messages are in Spanish.

> kensa validates a specific vault convention (note types such as `proyecto`, `tarea`, `diaria`, required properties per type, the `08 Sistema` and `10 Fuentes` folders for templates and sources). See [`docs/convenciones-boveda.md`](docs/convenciones-boveda.md). If your vault is organized differently, some rules will not fit as they are.

It started as a test bed for an agent orchestrator (the stories in [`docs/historias.md`](docs/historias.md) were work orders for it).

## Install

Requires Go 1.26 or newer.

```
go install github.com/PMolina00/kensa/cmd/kensa@latest
```

Or build from a clone:

```
CGO_ENABLED=0 go build -o kensa ./cmd/kensa
```

## Usage

```
kensa [--formato texto|json] [--regla id[,id...]] [--carpeta prefijo]... [--resumen] <vault-path>
```

- `--formato`: `texto` (default) or `json`.
- `--regla`: only run the given rule ids (default: all).
- `--carpeta`: repeatable. Keeps only warnings whose path starts with one of the prefixes (literal, case-insensitive, `/` as separator; several flags are a union). A prefix that does not exist yields no warnings. Write `01 Proyectos/` with the trailing slash to match that exact folder.
- `--resumen`: replaces the list with a table of warning totals per rule; with `--formato json` the output is `{"reglas": {"<id>": n}, "total": n}`.

Text output is `path:line: [rule] message`, sorted by path, line and rule, followed by `Total: N avisos`. Hidden folders (any name starting with a dot, such as `.obsidian` or `.claude`) are never scanned.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | no warnings |
| `1` | warnings found |
| `2` | usage or read error |

## Rules

| Id | Checks |
|---|---|
| `enlace-roto` | wikilink whose target does not exist |
| `estado-invalido` | `estado` value outside the list for its note type |
| `fecha-formato` | frontmatter dates as `YYYY-MM-DD` and week as `GGGG-Www` |
| `frontmatter-ausente` | note without frontmatter, or with unreadable frontmatter |
| `nombre-duplicado` | notes sharing a name in different folders |
| `nombre-invalido` | name with forbidden characters, or spaces/dots at the ends |
| `nota-huerfana` | note with no outgoing links to existing notes and no incoming links |
| `nota-vacia` | note with neither frontmatter nor body |
| `propiedades-por-tipo` | required properties missing for the note type |
| `tarea-formato` | tasks without a date, with an invalid date, or without text |
| `tipo-invalido` | missing `tipo`, or a value that is not a known type |

## Adding a rule

A new rule is three new entries and no existing file modified:

1. `internal/reglas/<id>.go`: a type implementing `Regla` and an `init()` that calls `Registrar`.
2. `internal/reglas/<id>_test.go`: a short table using `revisarEjemplo(t, "<id>", "<folder>")`.
3. `internal/reglas/testdata/<id>/`: a minimal, fictitious example vault with the cases of the test.

Use `nota-vacia` as a pattern. Read `docs/arquitectura.md` and `docs/reglas.md` first (in Spanish).

## Build and test

```
gofmt -l .
go vet ./...
go test ./...
```

## Contributing

Everything enters through a pull request approved by the owner. Sign off your commits (`git commit -s`, DCO), include tests, and fill in the PR template. See [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).

## AI policy

kensa was developed with AI assistance; the author remains responsible for it. AI-assisted contributions are welcome if declared in the PR template, and the person who submits them must understand, have tested and answer for every line. Details in [`CONTRIBUTING.md`](CONTRIBUTING.md) and, for agents, [`AGENTS.md`](AGENTS.md).

## License

[MIT](LICENSE)
