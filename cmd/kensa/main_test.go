package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	c := ejecutar(args, &out, &errw)
	return c, out.String(), errw.String()
}

// bovedaCarpetas crea una bóveda con una nota vacía en cada ruta dada.
func bovedaCarpetas(t *testing.T, rutas ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, rel := range rutas {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestFiltroCarpeta(t *testing.T) {
	dir := bovedaCarpetas(t, "01 Proyectos/a.md", "01 Proyectos/Sub/b.md", "02 Áreas/c.md")
	casos := []struct {
		nombre   string
		carpetas []string
		codigo   int
		avisos   int
		ausente  string
	}{
		{"CA-1 una carpeta", []string{"01 Proyectos"}, 1, 2, "02 Áreas"},
		{"CA-2 mayúsculas", []string{"01 PROYECTOS"}, 1, 2, "02 Áreas"},
		{"CA-2 subcarpeta con barra invertida", []string{`01 Proyectos\Sub`}, 1, 1, "01 Proyectos/a.md"},
		{"CA-3 unión sin duplicados", []string{"01 Proyectos", "01 Proyectos/Sub", "02 Áreas"}, 1, 3, "zzz"},
		{"CA-4 inexistente", []string{"99 NoExiste"}, 0, 0, ".md"},
		{"CA-5 sin filtro", nil, 1, 3, "zzz"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			args := []string{"--regla", "nota-vacia"}
			for _, p := range c.carpetas {
				args = append(args, "--carpeta", p)
			}
			codigo, out, _ := correr(append(args, dir)...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quiero %d", codigo, c.codigo)
			}
			if n := strings.Count(out, "[nota-vacia]"); n != c.avisos {
				t.Errorf("avisos = %d, quiero %d: %q", n, c.avisos, out)
			}
			if strings.Contains(out, c.ausente) {
				t.Errorf("la salida no debe contener %q: %q", c.ausente, out)
			}
		})
	}
}

func TestResumenCLI(t *testing.T) {
	dir := bovedaCarpetas(t, "01 Proyectos/a.md", "01 Proyectos/b.md", "02 Áreas/c.md")
	casos := []struct {
		nombre string
		args   []string
		codigo int
		salida string
	}{
		{"CA-5 mismo código con avisos", []string{"--resumen"}, 1, "nota-vacia"},
		{"CA-5 mismo código sin avisos", []string{"--resumen", "--carpeta", "99"}, 0, "0"},
		{"CA-8 regla", []string{"--resumen", "--regla", "nota-vacia"}, 1, "3"},
		{"CA-9 carpeta", []string{"--resumen", "--regla", "nota-vacia", "--carpeta", "01 Proyectos", "--formato", "json"}, 1, `"total": 2`},
		{"CA-7 json", []string{"--resumen", "--formato", "json"}, 1, `"reglas"`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			codigo, out, _ := correr(append(c.args, dir)...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quiero %d", codigo, c.codigo)
			}
			if !strings.Contains(out, c.salida) || strings.Contains(out, ".md") {
				t.Errorf("salida inesperada: %q", out)
			}
		})
	}
}

func TestCodigosDeSalida(t *testing.T) {
	limpia := t.TempDir()
	for nombre, otra := range map[string]string{"a.md": "b", "b.md": "a"} {
		if err := os.WriteFile(filepath.Join(limpia, nombre), []byte("texto [["+otra+"]]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	minima := filepath.Join("testdata", "boveda-minima")
	casos := []struct {
		nombre string
		args   []string
		codigo int
		salida string
	}{
		// Con --regla para que el caso no dependa de las reglas que se vayan añadiendo.
		{"sin avisos", []string{"--regla", "nota-vacia", limpia}, 0, "Total: 0 warnings"},
		{"con avisos", []string{minima}, 1, "vacia.md:1: [nota-vacia]"},
		{"regla elegida", []string{"--regla", "nota-vacia", minima}, 1, "Total: 1 warnings"},
		{"json", []string{"--formato", "json", minima}, 1, `"regla": "nota-vacia"`},
		{"regla desconocida", []string{"--regla", "zzz", minima}, 2, ""},
		{"formato invalido", []string{"--formato", "xml", minima}, 2, ""},
		{"sin ruta", nil, 2, ""},
		{"ruta inexistente", []string{filepath.Join(limpia, "no")}, 2, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			codigo, out, _ := correr(c.args...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quiero %d", codigo, c.codigo)
			}
			if !strings.Contains(out, c.salida) {
				t.Errorf("salida %q no contiene %q", out, c.salida)
			}
		})
	}
}
