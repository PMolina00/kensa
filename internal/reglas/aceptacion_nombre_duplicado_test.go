package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// avisosNombreDuplicado crea una bóveda temporal con las rutas dadas, ejecuta
// la regla nombre-duplicado y devuelve sus avisos.
func avisosNombreDuplicado(t *testing.T, rutas []string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	for _, r := range rutas {
		p := filepath.Join(dir, filepath.FromSlash(r))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("contenido\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := boveda.Cargar(dir)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == "nombre-duplicado" {
			return r.Revisar(b)
		}
	}
	t.Fatal("regla nombre-duplicado no registrada")
	return nil
}

func TestAceptacionNombreDuplicado(t *testing.T) {
	const id = "nombre-duplicado"
	casos := []struct {
		nombre string
		rutas  []string
		want   []Aviso
	}{
		{"CA-1 mismo nombre en dos carpetas", []string{"a/Nota.md", "b/Nota.md"}, []Aviso{
			{id, "a/Nota.md", 1, "nombre repetido en: b/Nota.md"},
			{id, "b/Nota.md", 1, "nombre repetido en: a/Nota.md"},
		}},
		{"CA-2 sin distinguir mayúsculas", []string{"a/nota.md", "b/Nota.md"}, []Aviso{
			{id, "a/nota.md", 1, "nombre repetido en: b/Nota.md"},
			{id, "b/Nota.md", 1, "nombre repetido en: a/nota.md"},
		}},
		{"CA-3 tres notas", []string{"a/Nota.md", "b/Nota.md", "c/Nota.md"}, []Aviso{
			{id, "a/Nota.md", 1, "nombre repetido en: b/Nota.md, c/Nota.md"},
			{id, "b/Nota.md", 1, "nombre repetido en: a/Nota.md, c/Nota.md"},
			{id, "c/Nota.md", 1, "nombre repetido en: a/Nota.md, b/Nota.md"},
		}},
		{"CA-4 nombres distintos", []string{"a/Uno.md", "b/Dos.md"}, []Aviso{}},
		{"CA-5 no excluye carpetas del sistema", []string{"08 Sistema/Nota.md", "10 Fuentes/Nota.md", "a/Nota.md"}, []Aviso{
			{id, "08 Sistema/Nota.md", 1, "nombre repetido en: 10 Fuentes/Nota.md, a/Nota.md"},
			{id, "10 Fuentes/Nota.md", 1, "nombre repetido en: 08 Sistema/Nota.md, a/Nota.md"},
			{id, "a/Nota.md", 1, "nombre repetido en: 08 Sistema/Nota.md, 10 Fuentes/Nota.md"},
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := avisosNombreDuplicado(t, c.rutas)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}
