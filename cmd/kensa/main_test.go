package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	c := ejecutar(args, &out, &errw)
	return c, out.String(), errw.String()
}

// tempVault writes notes (slash-separated path -> content) into a temporary
// directory and returns its path.
func tempVault(t *testing.T, notas map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, contenido := range notas {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// emptyNotesVault returns a vault with four empty notes, so nota-vacia
// reports exactly one warning per note.
func emptyNotesVault(t *testing.T) string {
	t.Helper()
	return tempVault(t, map[string]string{
		"01 Proyectos/a.md":     "",
		"01 Proyectos/Sub/b.md": "",
		"02 Áreas/c.md":         "",
		"02 Áreas/d.md":         "",
	})
}

func TestFolderFilter(t *testing.T) {
	dir := emptyNotesVault(t)
	casos := []struct {
		nombre   string
		carpetas []string
		codigo   int
		avisos   int
		presente string
		ausente  string
	}{
		{"one folder", []string{"01 Proyectos"}, 1, 2, "01 Proyectos/a.md", "02 Áreas"},
		{"lower case", []string{"01 proyectos"}, 1, 2, "01 Proyectos/a.md", "02 Áreas"},
		{"upper case", []string{"01 PROYECTOS"}, 1, 2, "01 Proyectos/a.md", "02 Áreas"},
		{"subfolder", []string{"01 Proyectos/Sub"}, 1, 1, "01 Proyectos/Sub/b.md", "01 Proyectos/a.md"},
		{"subfolder with backslash", []string{`01 Proyectos\Sub`}, 1, 1, "01 Proyectos/Sub/b.md", "01 Proyectos/a.md"},
		{"union", []string{"01 Proyectos", "02 Áreas"}, 1, 4, "02 Áreas/d.md", "zzz"},
		{"overlapping prefixes", []string{"01 Proyectos", "01 Proyectos/Sub"}, 1, 2, "01 Proyectos/Sub/b.md", "02 Áreas"},
		{"missing folder", []string{"99 NoExiste"}, 0, 0, "", ".md"},
		{"no filter", nil, 1, 4, "02 Áreas/c.md", "zzz"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			args := []string{"--regla", "nota-vacia"}
			for _, p := range c.carpetas {
				args = append(args, "--carpeta", p)
			}
			codigo, out, _ := correr(append(args, dir)...)
			if codigo != c.codigo {
				t.Errorf("exit code = %d, want %d", codigo, c.codigo)
			}
			if n := strings.Count(out, "[nota-vacia]"); n != c.avisos {
				t.Errorf("warnings = %d, want %d: %q", n, c.avisos, out)
			}
			if !strings.Contains(out, c.presente) || strings.Contains(out, c.ausente) {
				t.Errorf("output should contain %q and not %q: %q", c.presente, c.ausente, out)
			}
		})
	}
}

func TestSummaryText(t *testing.T) {
	dir := emptyNotesVault(t)
	casos := []struct {
		nombre string
		args   []string
		codigo int
		salida string
	}{
		{"all rules", []string{"--resumen"}, 1, "nota-vacia"},
		{"one rule", []string{"--resumen", "--regla", "nota-vacia"}, 1, "4"},
		{"no warnings", []string{"--resumen", "--carpeta", "99"}, 0, "0"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			codigo, out, _ := correr(append(c.args, dir)...)
			if codigo != c.codigo {
				t.Errorf("exit code = %d, want %d", codigo, c.codigo)
			}
			if !strings.Contains(out, c.salida) || strings.Contains(out, ".md") {
				t.Errorf("unexpected output: %q", out)
			}
		})
	}
}

func TestSummaryJSON(t *testing.T) {
	dir := emptyNotesVault(t)
	casos := []struct {
		nombre string
		args   []string
		want   map[string]any
	}{
		{"one rule", []string{"--regla", "nota-vacia"},
			map[string]any{"reglas": map[string]any{"nota-vacia": 4.0}, "total": 4.0}},
		// The summary for a folder counts the same warnings the list shows.
		{"one folder", []string{"--regla", "nota-vacia", "--carpeta", "01 Proyectos"},
			map[string]any{"reglas": map[string]any{"nota-vacia": 2.0}, "total": 2.0}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			args := append([]string{"--resumen", "--formato", "json"}, c.args...)
			codigo, out, _ := correr(append(args, dir)...)
			if codigo != 1 {
				t.Errorf("exit code = %d, want 1", codigo)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("invalid JSON %q: %v", out, err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("JSON = %v, want %v", got, c.want)
			}
		})
	}
}

func TestExitCodes(t *testing.T) {
	limpia := tempVault(t, map[string]string{
		"a.md": "texto [[b]]\n",
		"b.md": "texto [[a]]\n",
	})
	minima := filepath.Join("testdata", "boveda-minima")
	casos := []struct {
		nombre string
		args   []string
		codigo int
		salida string
	}{
		// --regla keeps the case independent of the rules added over time.
		{"no warnings", []string{"--regla", "nota-vacia", limpia}, 0, "Total: 0 warnings"},
		{"warnings", []string{minima}, 1, "vacia.md:1: [nota-vacia]"},
		{"selected rule", []string{"--regla", "nota-vacia", minima}, 1, "Total: 1 warning\n"},
		{"json", []string{"--formato", "json", minima}, 1, `"regla": "nota-vacia"`},
		{"summary json, all rules", []string{"--resumen", "--formato", "json", minima}, 1, `"reglas"`},
		{"unknown rule", []string{"--regla", "zzz", minima}, 2, ""},
		{"invalid format", []string{"--formato", "xml", minima}, 2, ""},
		{"no path", nil, 2, ""},
		{"missing path", []string{filepath.Join(limpia, "no")}, 2, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			codigo, out, _ := correr(c.args...)
			if codigo != c.codigo {
				t.Errorf("exit code = %d, want %d", codigo, c.codigo)
			}
			if !strings.Contains(out, c.salida) {
				t.Errorf("output %q does not contain %q", out, c.salida)
			}
		})
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, flagName := range []string{"-h", "--help"} {
		codigo, out, errw := correr(flagName)
		if codigo != 0 || errw != "" {
			t.Errorf("%s: code %d, stderr %q; want 0 and empty", flagName, codigo, errw)
		}
		for _, want := range []string{"usage:", "--format", "--formato", "--rule", "--regla", "--folder", "--carpeta", "--summary", "--resumen", "--version", "Exit codes", "Spanish"} {
			if !strings.Contains(out, want) {
				t.Errorf("%s: help does not mention %q", flagName, want)
			}
		}
	}
	codigo, out, _ := correr("--version")
	if codigo != 0 || !strings.HasPrefix(out, "kensa ") {
		t.Errorf("--version: code %d, output %q", codigo, out)
	}
}

func TestEnglishAliasesBehaveLikeSpanishFlags(t *testing.T) {
	dir := emptyNotesVault(t)
	pares := [][2][]string{
		{{"--format", "json", dir}, {"--formato", "json", dir}},
		{{"--format", "text", dir}, {"--formato", "texto", dir}},
		{{"--format=text", dir}, {"--formato=texto", dir}},
		{{"--rule", "nota-vacia", dir}, {"--regla", "nota-vacia", dir}},
		{{"--folder", "01 Proyectos", "--summary", dir}, {"--carpeta", "01 Proyectos", "--resumen", dir}},
		{{"--folder", "01 Proyectos", "--folder", "02 Áreas", "--format", "json", "--summary", "--rule", "nota-vacia", dir},
			{"--carpeta", "01 Proyectos", "--carpeta", "02 Áreas", "--formato", "json", "--resumen", "--regla", "nota-vacia", dir}},
	}
	for _, p := range pares {
		c1, o1, _ := correr(p[0]...)
		c2, o2, _ := correr(p[1]...)
		if c1 != c2 || o1 != o2 {
			t.Errorf("%v differs from %v:\n%d %q\n%d %q", p[0], p[1], c1, o1, c2, o2)
		}
		if o1 == "" {
			t.Errorf("%v produced no output", p[0])
		}
	}
	if codigo, _, _ := correr("--format", "xml", dir); codigo != 2 {
		t.Errorf("--format xml: code %d, want 2", codigo)
	}
}

func TestUsageErrorMentionsHelp(t *testing.T) {
	codigo, out, errw := correr("--nope")
	if codigo != 2 || out != "" || !strings.Contains(errw, "--help") {
		t.Errorf("code %d, stdout %q, stderr %q", codigo, out, errw)
	}
}

func TestSingularWarning(t *testing.T) {
	dir := tempVault(t, map[string]string{"a.md": ""})
	_, out, _ := correr("--regla", "nota-vacia", dir)
	if !strings.HasSuffix(out, "Total: 1 warning\n") {
		t.Errorf("output %q", out)
	}
}

func TestEmptyNoteIsReportedOnce(t *testing.T) {
	dir := tempVault(t, map[string]string{"a.md": ""})
	_, out, _ := correr(dir)
	if strings.Count(out, "[") != 1 || !strings.Contains(out, "[nota-vacia]") {
		t.Errorf("expected only nota-vacia, got %q", out)
	}
}

func TestBadVaultPath(t *testing.T) {
	dir := tempVault(t, map[string]string{"a.md": "x"})
	faltante := filepath.Join(dir, "no-existe")
	fichero := filepath.Join(dir, "a.md")
	casos := []struct{ ruta, want string }{
		{faltante, "does not exist"},
		{fichero, "not a directory"},
	}
	for _, c := range casos {
		codigo, out, errw := correr(c.ruta)
		if codigo != 2 || out != "" {
			t.Errorf("%s: code %d, stdout %q", c.ruta, codigo, out)
		}
		if !strings.Contains(errw, c.ruta) || !strings.Contains(errw, c.want) || strings.Contains(errw, "GetFileAttributesEx") {
			t.Errorf("%s: stderr %q", c.ruta, errw)
		}
	}
}
