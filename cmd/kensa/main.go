// Comando kensa: revisa una bóveda de Obsidian (solo lectura) y lista avisos.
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

const uso = "uso: kensa [--formato texto|json] [--regla id[,id...]] [--carpeta prefijo]... [--resumen] <ruta-boveda>"

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr))
}

// ejecutar corre el CLI y devuelve el código de salida: 0 sin avisos, 1 con
// avisos, 2 por error de uso o de lectura.
func ejecutar(args []string, out, errw io.Writer) int {
	fs := flag.NewFlagSet("kensa", flag.ContinueOnError)
	fs.SetOutput(errw)
	formato := fs.String("formato", "texto", "formato de salida: texto o json")
	filtro := fs.String("regla", "", "ids de reglas separados por comas (por defecto, todas)")
	resumen := fs.Bool("resumen", false, "mostrar el número de avisos por regla en vez de la lista")
	var carpetas []string
	fs.Func("carpeta", "prefijo de carpeta de los avisos a mostrar (repetible)", func(v string) error {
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

// filtrarCarpetas deja los avisos cuya ruta empieza por alguno de los
// prefijos, comparando con "/" y sin distinguir mayúsculas. Sin prefijos, los
// deja todos.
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

// elegir devuelve las reglas pedidas en el filtro, o todas si está vacío.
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
			return nil, fmt.Errorf("regla desconocida %q", id)
		}
		out = append(out, r)
	}
	return out, nil
}
