# kensa

[Read in English](README.md)

[![CI](https://github.com/PMolina00/kensa/actions/workflows/ci.yml/badge.svg)](https://github.com/PMolina00/kensa/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/PMolina00/kensa)](https://github.com/PMolina00/kensa/releases/latest)
[![License: MIT](https://img.shields.io/github/license/PMolina00/kensa)](LICENSE)
[![Go version](https://img.shields.io/github/go-mod/go-version/PMolina00/kensa)](go.mod)
[![Go Reference](https://pkg.go.dev/badge/github.com/PMolina00/kensa.svg)](https://pkg.go.dev/github.com/PMolina00/kensa)

Linter de línea de órdenes y **solo lectura** para una bóveda de Obsidian (una carpeta de notas `.md` con frontmatter YAML y `[[wikilinks]]`). Lista avisos sobre frontmatter, enlaces rotos, notas huérfanas, nombres de nota, nombres duplicados, fechas y tareas, y nunca modifica la bóveda.

![kensa ejecutándose sobre la bóveda de ejemplo](docs/demo.gif)

> **kensa comprueba una organización de bóveda concreta: la de su autor.** Los nombres de carpeta (`08 Sistema`, `10 Fuentes`, ...), los tipos de nota (`tipo: proyecto`, `tarea`, `diaria`, ...), las propiedades obligatorias por tipo y los valores de `estado` permitidos están fijados en el código. Todos se enumeran en [`docs/vault-conventions.md`](docs/vault-conventions.md) (en inglés). En una bóveda organizada de otra forma, varias reglas darán avisos que no te aplican; `--rule` ejecuta solo las reglas que elijas. Los mensajes de aviso están en inglés.

## Instalación

**Binarios precompilados** (Linux, macOS y Windows, amd64 y arm64): descarga el archivo de tu plataforma desde la [página de releases](https://github.com/PMolina00/kensa/releases/latest), descomprímelo y coloca `kensa` (o `kensa.exe`) en tu `PATH`. Cada release incluye un fichero `SHA256SUMS`; para verificar, `sha256sum -c --ignore-missing SHA256SUMS` en la carpeta de descarga.

**Con Go** (1.26 o posterior):

```
go install github.com/PMolina00/kensa/cmd/kensa@latest
```

O compila desde un clon:

```
git clone https://github.com/PMolina00/kensa.git
cd kensa
CGO_ENABLED=0 go build -o kensa ./cmd/kensa
```

## Uso

Pruébalo con la bóveda de ejemplo del repositorio:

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

Sintaxis completa:

```
kensa [--format text|json] [--rule id[,id...]] [--folder prefix]... [--summary] <vault-path>
kensa --help | --version
```

Cada opción tiene un nombre en inglés y el nombre original en español; se comportan igual y ambos son estables (`--formato`, `--regla`, `--carpeta`, `--resumen`). `kensa --help` muestra todo esto.

- `--format` (`--formato`): `text` (por defecto; también se acepta `texto`) o `json`.
- `--rule` (`--regla`): ejecuta solo los ids de regla indicados (por defecto, todas).
- `--folder` (`--carpeta`): repetible. Deja solo los avisos cuya ruta empieza por alguno de los prefijos (literal, sin distinguir mayúsculas, `/` como separador; varias banderas se suman). Un prefijo que no existe no da avisos. Escribe `01 Proyectos/` con la barra final para ceñirte a esa carpeta.
- `--summary` (`--resumen`): muestra el número de avisos por regla en vez de la lista; con `--format json` la salida es `{"reglas": {"<id>": n}, "total": n}`.

La salida de texto es `ruta:línea: [regla] mensaje`, ordenada por ruta, línea y regla, seguida de `Total: N warnings` (`Total: 1 warning` si es uno). La salida JSON es un arreglo de objetos `{"regla", "ruta", "linea", "mensaje"}`. **Los nombres de campo JSON, los ids de regla y los nombres de paquetes e identificadores de Go están en español** y son estables; solo las opciones de la línea de órdenes tienen alias en inglés. Las carpetas ocultas (nombre que empieza por punto, como `.obsidian` o `.git`) nunca se recorren.

### Códigos de salida

| Código | Significado |
|---|---|
| `0` | sin avisos |
| `1` | con avisos |
| `2` | error de uso o de lectura (incluye una ruta de bóveda que no existe o no es una carpeta) |

Una nota vacía (sin frontmatter ni cuerpo) solo la reporta `nota-vacia`; `frontmatter-ausente` y `nota-huerfana` la omiten para no listar el mismo problema tres veces.

### Reglas

| Id | Comprueba |
|---|---|
| `enlace-roto` | wikilink cuyo destino no existe |
| `estado-invalido` | valor de `estado` fuera de la lista de su tipo |
| `fecha-formato` | fechas del frontmatter `YYYY-MM-DD` y semana `GGGG-Www` |
| `frontmatter-ausente` | nota sin frontmatter o con frontmatter ilegible |
| `nombre-duplicado` | notas con el mismo nombre en carpetas distintas |
| `nombre-invalido` | nombre con caracteres no permitidos o espacio/punto en los extremos |
| `nota-huerfana` | nota sin enlaces salientes a notas existentes y sin enlaces entrantes |
| `nota-vacia` | nota sin frontmatter ni cuerpo |
| `propiedades-por-tipo` | propiedades obligatorias que faltan según el tipo |
| `tarea-formato` | tareas sin fecha, con fecha no válida o sin texto |
| `tipo-invalido` | falta `tipo` o no es un tipo conocido |

## Estado del proyecto

kensa es pequeño y se usa en la bóveda de su autor: 11 reglas y ningún archivo de configuración. Las convenciones de la bóveda están fijadas en el código. Se aceptan informes de errores y reglas nuevas que encajen en esas convenciones.

## Contribuir

Todo entra por un pull request aprobado por el dueño. Firma los commits (`git commit -s`, DCO), incluye tests y rellena la plantilla del PR. Véanse [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md) y el [Código de conducta](CODE_OF_CONDUCT.md).

Comprobaciones antes de un PR:

```
gofmt -l .
go vet ./...
go test ./...
```

Una regla nueva son tres entradas nuevas y ningún archivo existente modificado: `internal/reglas/<id>.go` (un tipo que implementa `Regla` y un `init()` que llama a `Registrar`), `internal/reglas/<id>_test.go` y, si hace falta, `internal/reglas/testdata/<id>/` con una bóveda pequeña y ficticia. Usa `nota-vacia` como patrón y lee antes [`docs/architecture.md`](docs/architecture.md) y [`docs/writing-rules.md`](docs/writing-rules.md).

El GIF se graba con [vhs](https://github.com/charmbracelet/vhs) a partir de [`examples/demo.tape`](examples/demo.tape): `go build -o bin/kensa ./cmd/kensa && vhs examples/demo.tape`.

## Política de IA

kensa se ha desarrollado con asistencia de IA; el autor sigue siendo el responsable. Se aceptan contribuciones asistidas por IA si se declaran en la plantilla del PR, y quien las envía debe entender, haber probado y responder de cada línea. Detalles en [`CONTRIBUTING.md`](CONTRIBUTING.md) y, para agentes, [`AGENTS.md`](AGENTS.md).

## Licencia

[MIT](LICENSE)
