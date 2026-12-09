package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

const msgHuerfana = "orphan note: links to no existing note and has no incoming links"

// avisosHuerfana crea una bóveda temporal con los archivos dados y devuelve
// los avisos de la regla nota-huerfana.
func avisosHuerfana(t *testing.T, archivos map[string]string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	for ruta, contenido := range archivos {
		p := filepath.Join(dir, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := boveda.Cargar(dir)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == "nota-huerfana" {
			var out []Aviso
			for _, a := range r.Revisar(b) {
				if a.Regla == "nota-huerfana" {
					out = append(out, a)
				}
			}
			return out
		}
	}
	t.Fatal("regla nota-huerfana no registrada")
	return nil
}

func TestAceptacionNotaHuerfana(t *testing.T) {
	av := func(ruta string) Aviso { return Aviso{"nota-huerfana", ruta, 1, msgHuerfana} }
	casos := []struct {
		nombre   string
		archivos map[string]string
		want     []Aviso
	}{
		{"CA-1 aislada", map[string]string{"sola.md": "# Sola\n\ntexto\n"}, []Aviso{av("sola.md")}},
		{"CA-2 enlace a inexistente", map[string]string{"a.md": "# A\n\n[[no-existe]]\n"}, []Aviso{av("a.md")}},
		{"CA-3 enlaza a existente", map[string]string{
			"a.md": "# A\n\n[[b]]\n",
			"b.md": "# B\n\n[[a]]\n",
		}, nil},
		{"CA-4 enlazada desde otra", map[string]string{
			"a.md": "# A\n\n[[b]]\n",
			"b.md": "# B\n\ntexto\n",
		}, nil},
		{"CA-5 enlace a sí misma", map[string]string{"a.md": "# A\n\n[[a]]\n"}, []Aviso{av("a.md")}},
		{"CA-6 inbox", map[string]string{"00 Inbox/a.md": "# A\n"}, nil},
		{"CA-6 diario", map[string]string{"06 Diario/a.md": "# A\n"}, nil},
		{"CA-6 archivo", map[string]string{"07 Archivo/a.md": "# A\n"}, nil},
		{"CA-6 sistema", map[string]string{"08 Sistema/a.md": "# A\n"}, nil},
		{"CA-6 fuentes", map[string]string{"10 Fuentes/a.md": "# A\n"}, nil},
		{"CA-7 home", map[string]string{"a.md": "---\ntipo: home\n---\n# A\n"}, nil},
		{"CA-7 sistema", map[string]string{"a.md": "---\ntipo: sistema\n---\n# A\n"}, nil},
		{"CA-7 diaria", map[string]string{"a.md": "---\ntipo: diaria\n---\n# A\n"}, nil},
		{"CA-7 semanal", map[string]string{"a.md": "---\ntipo: semanal\n---\n# A\n"}, nil},
		{"CA-8 entrante desde 06 Diario", map[string]string{
			"a.md":           "# A\n\ntexto\n",
			"06 Diario/d.md": "# D\n\n[[a]]\n",
		}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := avisosHuerfana(t, c.archivos)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}
