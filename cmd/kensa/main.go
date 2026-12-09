// Command kensa checks an Obsidian vault (read-only) and lists warnings.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
	"github.com/PMolina00/kensa/internal/informe"
	"github.com/PMolina00/kensa/internal/reglas"
)

const uso = "usage: kensa [--formato texto|json] [--regla id[,id...]] [--carpeta prefix]... [--resumen] <vault-path>"

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// ejecutar runs the CLI and returns the exit code: 0 without warnings, 1 with
// warnings, 2 on a usage or read error.
func ejecutar(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("kensa", flag.ContinueOnError)
	fs.SetOutput(errw)
	formato := fs.String("formato", "texto", "output format: texto (text) or json")
	filtro := fs.String("regla", "", "comma-separated rule ids (default: all)")
	resumen := fs.Bool("resumen", false, "print the number of warnings per rule instead of the list")
	var carpetas []string
	fs.Func("carpeta", "only show warnings under this folder prefix (repeatable)", func(v string) error {
		carpetas = append(carpetas, v)
		return nil
	})
	fs.Usage = func() { fmt.Fprintln(errw, uso) }
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 || (*formato != "texto" && *formato != "json") {
		fmt.Fprintln(errw, uso)
		return 2
	}
	activas, err := elegir(*filtro)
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
	case *resumen && *formato == "json":
		escribir = informe.ResumenJSON
	case *resumen:
		escribir = informe.ResumenTexto
	case *formato == "json":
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
