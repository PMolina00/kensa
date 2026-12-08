# Arquitectura

## Paquetes

| Paquete | Responsabilidad |
|---|---|
| `cmd/kensa` | CLI: lee argumentos, carga la bóveda, ejecuta las reglas, imprime el informe y fija el código de salida. |
| `internal/boveda` | Carga la bóveda una sola vez y la expone como datos de solo lectura. |
| `internal/reglas` | Contrato `Regla`, tipo `Aviso`, registro por autorregistro y las reglas (un archivo por regla). |
| `internal/informe` | Formatos de salida: texto y JSON. |

## Tipos principales

- `boveda.Boveda`: `Raiz`, `Notas []*Nota` (ordenadas por ruta), `Indice map[string][]*Nota` (por nombre sin extensión), `Adjuntos []string` (archivos no-md). Métodos `Resolver(destino) *Nota` y `ExisteAdjunto(destino) bool`.
- `boveda.Nota`: `Ruta` (relativa, con `/`), `Nombre`, `Frontmatter map[string]any`, `TieneFrontmatter`, `FrontmatterValido`, `Cuerpo`, `CuerpoDesde`, `Lineas` (todo el archivo) y `Enlaces []Enlace`.
- `boveda.Enlace`: `Destino`, `Alias`, `Encabezado`, `Incrustado`, `Linea`. Se extraen de todo el archivo, salvo bloques de código y código en línea.
- `reglas.Aviso`: `Regla`, `Ruta`, `Linea`, `Mensaje`.
- `reglas.Regla`: `ID()`, `Descripcion()`, `Revisar(*boveda.Boveda) []Aviso`.

Detalles del frontmatter: las fechas sin comillas se entregan como texto tal cual se escribieron (no como `time.Time`), para poder validar su formato. Un bloque sin cierre cuenta como `TieneFrontmatter` pero no `FrontmatterValido`.

## Flujo

1. `main` parsea argumentos y resuelve `--regla` contra `reglas.Todas()`.
2. `boveda.Cargar` recorre la carpeta (ignora toda carpeta que empieza por punto, p. ej. `.obsidian/`, `.git/`, `.trash/`, `.claude/`) y construye notas, índice y adjuntos.
3. Cada regla activa recibe la misma `*Boveda` y devuelve sus avisos.
4. `informe` ordena (ruta, línea, regla) y escribe texto o JSON.
5. Código de salida: 0 sin avisos, 1 con avisos, 2 error.

## Autorregistro

Cada regla llama a `Registrar` desde el `init()` de su propio archivo; un id repetido provoca pánico. Por eso añadir una regla no toca ningún archivo existente y varias pueden desarrollarse en paralelo sin conflictos. `Todas()` devuelve las reglas ordenadas por id.

## Contrato de las reglas

- Deterministas: misma bóveda, mismos avisos.
- Solo lectura: no modifican la bóveda ni los datos cargados, ni escriben archivos.
- Sin estado global salvo el registro.
- Avisos ordenables: `Ruta` relativa con `/`, `Linea` >= 1 (1 si afecta a toda la nota), `Mensaje` en español.
- Sin dependencias nuevas: solo biblioteca estándar y los paquetes internos.
