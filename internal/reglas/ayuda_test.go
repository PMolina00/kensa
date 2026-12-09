package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// runRule runs the registered rule id over b and returns its warnings in the
// order the rule emits them.
func runRule(t *testing.T, id string, b *boveda.Boveda) []Aviso {
	t.Helper()
	r, ok := registro[id]
	if !ok {
		t.Fatalf("rule %q is not registered", id)
	}
	return r.Revisar(b)
}

// revisarEjemplo loads the vault in testdata/<dir> and runs rule id over it.
func revisarEjemplo(t *testing.T, id, dir string) []Aviso {
	t.Helper()
	b, err := boveda.Cargar(filepath.Join("testdata", dir))
	if err != nil {
		t.Fatalf("loading testdata/%s: %v", dir, err)
	}
	return runRule(t, id, b)
}

// revisarNotas writes notes (slash-separated path -> content) into a temporary
// vault and runs rule id over it.
func revisarNotas(t *testing.T, id string, notas map[string]string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	for ruta, contenido := range notas {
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
		t.Fatalf("loading vault: %v", err)
	}
	return runRule(t, id, b)
}

// checkAvisos reports a test error unless got equals want; nil and empty
// slices are considered equal.
func checkAvisos(t *testing.T, got, want []Aviso) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %+v\nwant       %+v", got, want)
	}
}
