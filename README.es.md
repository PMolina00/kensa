# kensa

[Read in English](README.md)

CLI de **solo lectura** que revisa una bóveda de Obsidian (carpeta con notas `.md`, frontmatter YAML y `[[wikilinks]]`) y lista avisos. Nunca modifica la bóveda.

Incluye 11 reglas sobre frontmatter, enlaces rotos, notas huérfanas, nombres de nota, nombres duplicados y formato de fechas.

> kensa valida una convención concreta de bóveda (tipos de nota como `proyecto`, `tarea`, `diaria`, propiedades obligatorias por tipo, carpetas `08 Sistema` y `10 Fuentes` para plantillas y fuentes). Véase [`docs/convenciones-boveda.md`](docs/convenciones-boveda.md). Si tu bóveda se organiza distinto, algunas reglas no encajarán tal cual.

Nació como banco de pruebas de un orquestador de agentes (las historias de [`docs/historias.md`](docs/historias.md) eran pedidos para él).

## Instalación

Requiere Go 1.26 o superior.

```
go install github.com/PMolina00/kensa/cmd/kensa@latest
```

O compilar desde un clon:

```
CGO_ENABLED=0 go build -o kensa ./cmd/kensa
```

## Uso

```
kensa [--formato texto|json] [--regla id[,id...]] [--carpeta prefijo]... [--resumen] <ruta-boveda>
```

- `--formato`: `texto` (por defecto) o `json`.
- `--regla`: limita la revisión a los ids indicados (por defecto, todas).
- `--carpeta`: repetible. Deja solo los avisos cuya ruta empieza por alguno de los prefijos (literal, sin distinguir mayúsculas, `/` como separador; varios = unión). Un prefijo que no existe no da avisos. Escribe `01 Proyectos/` con la barra final para la carpeta exacta.
- `--resumen`: sustituye la lista por una tabla con el total de avisos por regla; con `--formato json` la salida es `{"reglas": {"<id>": n}, "total": n}`.

Salida de texto: `ruta:línea: [regla] mensaje`, ordenada por ruta, línea y regla, y una línea final `Total: N avisos`. Las carpetas ocultas (cualquier nombre que empiece por punto, como `.obsidian` o `.claude`) no se recorren nunca.

### Códigos de salida

| Código | Significado |
|---|---|
| `0` | sin avisos |
| `1` | con avisos |
| `2` | error de uso o de lectura |

## Reglas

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

## Cómo añadir una regla

Una regla nueva son **tres entradas nuevas** y ningún archivo existente modificado:

1. `internal/reglas/<id>.go`: el tipo que implementa `Regla` y un `init()` que llama a `Registrar`.
2. `internal/reglas/<id>_test.go`: tabla corta que usa `revisarEjemplo(t, "<id>", "<carpeta>")`.
3. `internal/reglas/testdata/<id>/`: bóveda mínima y ficticia con los casos del test.

Usa `nota-vacia` como patrón. Lee antes `docs/arquitectura.md` y `docs/reglas.md`.

## Compilar y probar

```
gofmt -l .
go vet ./...
go test ./...
```

## Contribuir

Todo entra por un pull request aprobado por el dueño. Firma los commits (`git commit -s`, DCO), incluye tests y rellena la plantilla del PR. Véanse [`CONTRIBUTING.md`](CONTRIBUTING.md), [`SECURITY.md`](SECURITY.md) y el [Código de conducta](CODE_OF_CONDUCT.md).

## Política de IA

kensa se ha desarrollado con asistencia de IA; el autor sigue siendo el responsable. Se aceptan contribuciones asistidas por IA si se declaran en la plantilla del PR, y quien las envía debe entender, haber probado y responder de cada línea. Detalles en [`CONTRIBUTING.md`](CONTRIBUTING.md) y, para agentes, [`AGENTS.md`](AGENTS.md).

## Licencia

[MIT](LICENSE)
