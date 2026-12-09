# kensa

[Leer en español](README.es.md)

[![CI](https://github.com/PMolina00/kensa/actions/workflows/ci.yml/badge.svg)](https://github.com/PMolina00/kensa/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/PMolina00/kensa)](https://github.com/PMolina00/kensa/releases/latest)
[![License: MIT](https://img.shields.io/github/license/PMolina00/kensa)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/PMolina00/kensa)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/PMolina00/kensa.svg)](https://pkg.go.dev/github.com/PMolina00/kensa)

A **read-only** command-line linter for an Obsidian vault (a folder of `.md` notes with YAML frontmatter and `[[wikilinks]]`). It lists warnings about frontmatter, broken links, orphan notes, note names, duplicate names, dates and tasks, and never modifies the vault.

![kensa running against the demo vault](docs/demo.gif)

> **kensa checks one specific vault layout: its author's.** Folder names (`08 Sistema`, `10 Fuentes`, ...), note types (`tipo: proyecto`, `tarea`, `diaria`, ...), required properties per type and allowed `estado` values are hard-coded, and they are in Spanish because that vault is. All of them are listed in [`docs/vault-conventions.md`](docs/vault-conventions.md). On a vault organized differently, several rules will report warnings that do not apply to you; `--rule` runs only the rules you choose. Warning messages are in English.

## Install

**Prebuilt binaries** (Linux, macOS and Windows, amd64 and arm64): download the archive for your platform from the [releases page](https://github.com/PMolina00/kensa/releases/latest), extract it and put `kensa` (or `kensa.exe`) on your `PATH`. Every release ships a `SHA256SUMS` file; to verify, run `sha256sum -c --ignore-missing SHA256SUMS` in the download folder.

**With Go** (1.26 or newer):

```
go install github.com/PMolina00/kensa/cmd/kensa@latest
```

Or build from a clone:

```
git clone https://github.com/PMolina00/kensa.git
cd kensa
CGO_ENABLED=0 go build -o kensa ./cmd/kensa
```

## Usage

Try it on the demo vault in this repository:

```
kensa examples/vault
```

```
00 Inbox/rain barrels.md:1: [frontmatter-ausente] note has no frontmatter
01 Proyectos/Community garden.md:7: [fecha-formato] fecha_limite: invalid date: 2026-13-01
01 Proyectos/Community garden.md:12: [enlace-roto] link to missing note: Watering plan
01 Proyectos/Community garden.md:14: [tarea-formato] task has no due date
01 Proyectos/Water the tomatoes.md:1: [propiedades-por-tipo] missing property fecha_limite (tipo tarea)
01 Proyectos/Water the tomatoes.md:3: [estado-invalido] estado not allowed for tarea: terminada (allowed: pendiente, en-curso, hecha)
03 Conocimiento/Loose thoughts.md:1: [nota-huerfana] orphan note: links to no existing note and has no incoming links
Total: 7 warnings
```

Full syntax:

```
kensa [--format text|json] [--rule id[,id...]] [--folder prefix]... [--summary] <vault-path>
kensa --help | --version
```

Every option has an English name and the original Spanish name; both behave identically and both are stable (`--formato`, `--regla`, `--carpeta`, `--resumen`). `kensa --help` prints all of this.

- `--format` (`--formato`): output format, `text` (default; `texto` is accepted too) or `json`.
- `--rule` (`--regla`): only run the given rule ids (default: all).
- `--folder` (`--carpeta`): repeatable. Keeps only warnings whose path starts with one of the prefixes (literal, case-insensitive, `/` as separator; several flags are a union). A prefix that does not exist yields no warnings. Write `01 Proyectos/` with the trailing slash to match that exact folder.
- `--summary` (`--resumen`): prints the number of warnings per rule instead of the list; with `--format json` the output is `{"reglas": {"<id>": n}, "total": n}`.

Text output is `path:line: [rule] message`, sorted by path, line and rule, followed by `Total: N warnings` (`Total: 1 warning` for one). JSON output is an array of `{"regla", "ruta", "linea", "mensaje"}` objects (rule, path, line, message). **JSON field names, rule ids and the Go package and identifier names are Spanish** and stable; only the CLI flags have English aliases. Hidden folders (any name starting with a dot, such as `.obsidian` or `.git`) are never scanned.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | no warnings |
| `1` | warnings found |
| `2` | usage or read error (including a vault path that does not exist or is not a folder) |

An empty note (no frontmatter, no body) is reported only by `nota-vacia`; `frontmatter-ausente` and `nota-huerfana` skip it so the same problem is not listed three times.

### Rules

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

## Project status

kensa is small and used on its author's vault: 11 rules and no configuration file. The vault conventions are fixed in code. Bug reports and new rules that fit the existing conventions are welcome.

## Contributing

Everything enters through a pull request approved by the owner. Sign off your commits (`git commit -s`, DCO), include tests, and fill in the PR template. See [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md) and the [Code of Conduct](CODE_OF_CONDUCT.md).

Checks to run before a PR:

```
gofmt -l .
go vet ./...
go test ./...
```

A new rule is three new entries and no existing file modified: `internal/reglas/<id>.go` (a type implementing `Regla` plus an `init()` that calls `Registrar`), `internal/reglas/<id>_test.go`, and, if needed, `internal/reglas/testdata/<id>/` with a small fictitious vault. Use `nota-vacia` as the pattern and read [`docs/architecture.md`](docs/architecture.md) and [`docs/writing-rules.md`](docs/writing-rules.md) first.

The demo GIF is recorded with [vhs](https://github.com/charmbracelet/vhs) from [`examples/demo.tape`](examples/demo.tape): `go build -o bin/kensa ./cmd/kensa && vhs examples/demo.tape`.

## AI policy

kensa was developed with AI assistance; the author remains responsible for it. AI-assisted contributions are welcome if declared in the PR template, and the person who submits them must understand, have tested and answer for every line. Details in [`CONTRIBUTING.md`](CONTRIBUTING.md) and, for agents, [`AGENTS.md`](AGENTS.md).

## License

[MIT](LICENSE)
