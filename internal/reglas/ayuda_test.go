package reglas

import (
	"path/filepath"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// revisarEjemplo carga testdata/<carpeta>, ejecuta la regla id y devuelve sus
// avisos (en el orden en que los produce la regla).
func revisarEjemplo(t *testing.T, id, carpeta string) []Aviso {
	t.Helper()
	b, err := boveda.Cargar(filepath.Join("testdata", carpeta))
	if err != nil {
		t.Fatalf("cargando testdata/%s: %v", carpeta, err)
	}
	for _, r := range Todas() {
		if r.ID() == id {
			return r.Revisar(b)
		}
	}
	t.Fatalf("regla %q no registrada", id)
	return nil
}
