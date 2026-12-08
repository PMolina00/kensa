package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// avisosFrontmatter crea una bóveda temporal con las notas dadas (ruta ->
// contenido) y devuelve los avisos de la regla frontmatter-ausente.
func avisosFrontmatter(t *testing.T, notas map[string]string) []Aviso {
	t.Helper()
	raiz := t.TempDir()
	for ruta, contenido := range notas {
		p := filepath.Join(raiz, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := boveda.Cargar(raiz)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == "frontmatter-ausente" {
			return r.Revisar(b)
		}
	}
	t.Fatalf("regla frontmatter-ausente no registrada")
	return nil
}

const (
	msgAusente  = "la nota no tiene frontmatter"
	msgInvalido = "el frontmatter no es YAML válido"
)

// CA-1, CA-2, CA-3 y CA-4: un aviso por nota problemática, ninguno si es válida.
func TestAceptacionFrontmatterAusenteAvisos(t *testing.T) {
	casos := []struct {
		nombre string
		texto  string
		want   []Aviso
	}{
		{"CA-1 sin frontmatter", "# Título\n\ncuerpo\n", []Aviso{{"frontmatter-ausente", "n.md", 1, msgAusente}}},
		{"CA-1 nota vacía", "", []Aviso{{"frontmatter-ausente", "n.md", 1, msgAusente}}},
		{"CA-2 sin cierre", "---\ntitulo: Ejemplo\n\ncuerpo\n", []Aviso{{"frontmatter-ausente", "n.md", 1, msgInvalido}}},
		{"CA-3 YAML inválido", "---\ntitulo: [sin cerrar\n---\ncuerpo\n", []Aviso{{"frontmatter-ausente", "n.md", 1, msgInvalido}}},
		{"CA-4 válido", "---\ntitulo: Ejemplo\n---\ncuerpo\n", nil},
		{"CA-4 cerrado y vacío", "---\n---\ncuerpo\n", nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := avisosFrontmatter(t, map[string]string{"n.md": c.texto})
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}

// CA-5: las notas sin frontmatter bajo 08 Sistema/ y 10 Fuentes/ se ignoran.
func TestAceptacionFrontmatterAusenteCarpetasExcluidas(t *testing.T) {
	got := avisosFrontmatter(t, map[string]string{
		"08 Sistema/plantilla.md": "sin frontmatter\n",
		"10 Fuentes/fuente.md":    "sin frontmatter\n",
		"01 Proyectos/ok.md":      "---\ntitulo: Ejemplo\n---\n",
	})
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
