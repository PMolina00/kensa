package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// bovedaK11 crea una bóveda con 4 notas vacías (un aviso nota-vacia cada una).
func bovedaK11(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, rel := range []string{
		"01 Proyectos/a.md",
		"01 Proyectos/Sub/b.md",
		"02 Áreas/c.md",
		"02 Áreas/d.md",
	} {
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

// avisosK11 devuelve el número de avisos listados en la salida de texto.
func avisosK11(out string) int { return strings.Count(out, "[nota-vacia]") }

func carpetaK11(t *testing.T, dir string, extra ...string) (int, string) {
	t.Helper()
	args := append([]string{"--regla", "nota-vacia"}, extra...)
	c, out, _ := correr(append(args, dir)...)
	return c, out
}

func TestAceptacionCarpetaCA1(t *testing.T) { // CA-1
	dir := bovedaK11(t)
	c, out := carpetaK11(t, dir, "--carpeta", "01 Proyectos")
	if c != 1 {
		t.Errorf("código = %d, quiero 1", c)
	}
	if avisosK11(out) != 2 || !strings.Contains(out, "01 Proyectos/a.md") || strings.Contains(out, "02 Áreas") {
		t.Errorf("salida inesperada: %q", out)
	}
}

func TestAceptacionCarpetaCA2(t *testing.T) { // CA-2
	dir := bovedaK11(t)
	_, base := carpetaK11(t, dir, "--carpeta", "01 Proyectos")
	for _, p := range []string{"01 proyectos", "01 PROYECTOS"} {
		if _, out := carpetaK11(t, dir, "--carpeta", p); out != base {
			t.Errorf("%q: salida %q distinta de %q", p, out, base)
		}
	}
	for _, p := range []string{"01 Proyectos/Sub", `01 Proyectos\Sub`} {
		_, out := carpetaK11(t, dir, "--carpeta", p)
		if avisosK11(out) != 1 || !strings.Contains(out, "01 Proyectos/Sub/b.md") {
			t.Errorf("%q: salida inesperada: %q", p, out)
		}
	}
}

func TestAceptacionCarpetaCA3(t *testing.T) { // CA-3
	dir := bovedaK11(t)
	_, o1 := carpetaK11(t, dir, "--carpeta", "01 Proyectos")
	_, o2 := carpetaK11(t, dir, "--carpeta", "02 Áreas")
	_, u := carpetaK11(t, dir, "--carpeta", "01 Proyectos", "--carpeta", "02 Áreas")
	if avisosK11(u) != avisosK11(o1)+avisosK11(o2) || avisosK11(u) != 4 {
		t.Errorf("unión: %d avisos, quiero %d", avisosK11(u), avisosK11(o1)+avisosK11(o2))
	}
	// Prefijos solapados no duplican avisos.
	_, s := carpetaK11(t, dir, "--carpeta", "01 Proyectos", "--carpeta", "01 Proyectos/Sub")
	if avisosK11(s) != 2 {
		t.Errorf("prefijos solapados: %d avisos, quiero 2", avisosK11(s))
	}
}

func TestAceptacionCarpetaCA4(t *testing.T) { // CA-4
	dir := bovedaK11(t)
	c, out := carpetaK11(t, dir, "--carpeta", "99 NoExiste")
	if c != 0 || avisosK11(out) != 0 {
		t.Errorf("código %d, salida %q; quiero 0 y sin avisos", c, out)
	}
}

func TestAceptacionCodigoSalidaCA5(t *testing.T) { // CA-5
	dir := bovedaK11(t)
	casos := []struct {
		args   []string
		codigo int
	}{
		{[]string{"--carpeta", "99 NoExiste"}, 0},
		{[]string{"--carpeta", "99 NoExiste", "--resumen"}, 0},
		{[]string{"--carpeta", "01 Proyectos"}, 1},
		{[]string{"--carpeta", "01 Proyectos", "--resumen"}, 1},
	}
	for _, c := range casos {
		if got, _ := carpetaK11(t, dir, c.args...); got != c.codigo {
			t.Errorf("%v: código = %d, quiero %d", c.args, got, c.codigo)
		}
	}
}

func TestAceptacionResumenCLICA6CA7CA8CA9(t *testing.T) { // CA-6, CA-7, CA-8, CA-9
	dir := bovedaK11(t)

	// CA-6: texto sin avisos individuales y con el total.
	_, out := carpetaK11(t, dir, "--resumen")
	if strings.Contains(out, ".md") || !strings.Contains(out, "nota-vacia") || !strings.Contains(out, "4") {
		t.Errorf("resumen texto inesperado: %q", out)
	}

	// CA-7: JSON exacto.
	_, out = carpetaK11(t, dir, "--resumen", "--formato", "json")
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("JSON inválido %q: %v", out, err)
	}
	want := map[string]any{"reglas": map[string]any{"nota-vacia": float64(4)}, "total": float64(4)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON = %v, quiero %v", got, want)
	}

	// CA-8: --regla limita las reglas del resumen.
	c, out, _ := correr("--resumen", "--formato", "json", "--regla", "nota-vacia", dir)
	if err := json.Unmarshal([]byte(out), &got); err != nil || !reflect.DeepEqual(got, want) || c != 1 {
		t.Errorf("--regla: código %d, salida %q", c, out)
	}

	// CA-9: el resumen con carpeta coincide con la lista con carpeta.
	_, lista := carpetaK11(t, dir, "--carpeta", "01 Proyectos")
	_, out = carpetaK11(t, dir, "--carpeta", "01 Proyectos", "--resumen", "--formato", "json")
	var r struct {
		Reglas map[string]int `json:"reglas"`
		Total  int            `json:"total"`
	}
	if err := json.Unmarshal([]byte(out), &r); err != nil {
		t.Fatal(err)
	}
	if r.Total != avisosK11(lista) || r.Reglas["nota-vacia"] != avisosK11(lista) {
		t.Errorf("resumen %+v, avisos listados %d", r, avisosK11(lista))
	}
}

func TestAceptacionReadmeCA10(t *testing.T) { // CA-10
	var datos []byte
	for _, n := range []string{"README.md", "readme.md"} {
		if b, err := os.ReadFile(filepath.Join("..", "..", n)); err == nil {
			datos = b
			break
		}
	}
	if datos == nil {
		t.Fatal("no se encuentra el README")
	}
	for _, s := range []string{"--carpeta", "--resumen"} {
		if !strings.Contains(string(datos), s) {
			t.Errorf("el README no menciona %s", s)
		}
	}
}
