// Command kensa checks an Obsidian vault (read-only) and lists warnings.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
	"github.com/PMolina00/kensa/internal/informe"
	"github.com/PMolina00/kensa/internal/reglas"
)

const uso = "usage: kensa [--format text|json] [--rule id[,id...]] [--folder prefix]... [--summary] <vault-path>"

const ayuda = uso + `

kensa checks an Obsidian vault with 11 rules and lists warnings. It is
read-only: it never modifies the vault.

Options (the Spanish names are the original flags and remain fully supported;
each pair behaves identically):
  --format, --formato  text|json
        output format; "texto" is accepted as an alias of "text" (default text)
  --rule, --regla      id[,id...]
        run only these rule ids, comma-separated (default: all rules)
  --folder, --carpeta  prefix
        keep only warnings whose path starts with this prefix (literal,
        case-insensitive, "/" as separator); repeatable, several are a union
  --summary, --resumen
        print the number of warnings per rule instead of the list
  -h, --help
        show this help and exit
  --version
        print the version and exit

Exit codes:
  0  no warnings
  1  warnings found
  2  usage or read error

JSON field names (regla, ruta, linea, mensaje, reglas, total) are Spanish and
stable.
`

// version is overridden at build time with -ldflags "-X main.version=...".
// When it is left as "dev", the module version embedded by "go install" is
// used instead.
var version = "dev"

func versionString() string {
	if version == "dev" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			return bi.Main.Version
		}
	}
	return version
}

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// ejecutar runs the CLI and returns the exit code: 0 without warnings, 1 with
// warnings, 2 on a usage or read error.
func ejecutar(args []string, out, errw io.Writer) int {
	for _, a := range args {
		if a == "--" {
			break
		}
		switch a {
		case "-h", "-help", "--help":
			fmt.Fprint(out, ayuda)
			return 0
		case "--version", "-version":
			fmt.Fprintln(out, "kensa", versionString())
			return 0
		}
	}
	fs := flag.NewFlagSet("kensa", flag.ContinueOnError)
	fs.SetOutput(errw)
	formato := "texto"
	filtro := ""
	resumen := false
	var carpetas []string
	fs.StringVar(&formato, "formato", formato, "output format: text or json")
	fs.StringVar(&formato, "format", formato, "output format: text or json")
	fs.StringVar(&filtro, "regla", "", "comma-separated rule ids (default: all)")
	fs.StringVar(&filtro, "rule", "", "comma-separated rule ids (default: all)")
	fs.BoolVar(&resumen, "resumen", false, "print the number of warnings per rule")
	fs.BoolVar(&resumen, "summary", false, "print the number of warnings per rule")
	addCarpeta := func(v string) error {
		carpetas = append(carpetas, v)
		return nil
	}
	fs.Func("carpeta", "only show warnings under this folder prefix (repeatable)", addCarpeta)
	fs.Func("folder", "only show warnings under this folder prefix (repeatable)", addCarpeta)
	fs.Usage = func() { fmt.Fprintln(errw, uso+"\ntry 'kensa --help' for more information") }
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if formato == "text" {
		formato = "texto"
	}
	if fs.NArg() != 1 || (formato != "texto" && formato != "json") {
		fs.Usage()
		return 2
	}
	activas, err := elegir(filtro)
	if err != nil {
		fmt.Fprintln(errw, "kensa:", err)
		return 2
	}
	b, err := boveda.Cargar(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(errw, "kensa:", err)
		return 2
	}
	var avisos []reglas.Aviso
	for _, r := range activas {
		avisos = append(avisos, r.Revisar(b)...)
	}
	avisos = filtrarCarpetas(avisos, carpetas)
	escribir := informe.Texto
	switch {
	case resumen && formato == "json":
		escribir = informe.ResumenJSON
	case resumen:
		escribir = informe.ResumenTexto
	case formato == "json":
		escribir = informe.JSON
	}
	if err := escribir(out, avisos); err != nil {
		fmt.Fprintln(errw, "kensa:", err)
		return 2
	}
	if len(avisos) > 0 {
		return 1
	}
	return 0
}

// filtrarCarpetas keeps the warnings whose path starts with one of the
// prefixes, using "/" as separator and ignoring case. With no prefixes it keeps
// them all.
func filtrarCarpetas(avisos []reglas.Aviso, prefijos []string) []reglas.Aviso {
	if len(prefijos) == 0 {
		return avisos
	}
	norm := func(s string) string {
		return strings.ToLower(strings.ReplaceAll(filepath.ToSlash(s), `\`, "/"))
	}
	var ps []string
	for _, p := range prefijos {
		ps = append(ps, norm(p))
	}
	var out []reglas.Aviso
	for _, a := range avisos {
		ruta := norm(a.Ruta)
		for _, p := range ps {
			if strings.HasPrefix(ruta, p) {
				out = append(out, a)
				break
			}
		}
	}
	return out
}

// elegir returns the rules named in the filter, or all of them if it is empty.
func elegir(filtro string) ([]reglas.Regla, error) {
	todas := reglas.Todas()
	if filtro == "" {
		return todas, nil
	}
	porID := map[string]reglas.Regla{}
	for _, r := range todas {
		porID[r.ID()] = r
	}
	var out []reglas.Regla
	for _, id := range strings.Split(filtro, ",") {
		r, ok := porID[strings.TrimSpace(id)]
		if !ok {
			return nil, fmt.Errorf("unknown rule %q", id)
		}
		out = append(out, r)
	}
	return out, nil
}
