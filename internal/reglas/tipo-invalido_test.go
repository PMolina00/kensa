package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

func TestTipoInvalido(t *testing.T) {
	got := revisarEjemplo(t, "tipo-invalido", "tipo-invalido")
	want := []Aviso{
		{"tipo-invalido", "sin-tipo.md", 1, "falta la propiedad tipo"},
		{"tipo-invalido", "tipo-desconocido.md", 3, "tipo desconocido: proyeto"},
		{"tipo-invalido", "tipo-vacio.md", 3, "falta la propiedad tipo"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

func TestTipoInvalidoSinAvisos(t *testing.T) {
	casos := map[string]string{
		"proyecto.md":        "---\ntipo: proyecto\n---\nCuerpo.\n",
		"sistema.md":         "---\ntipo: sistema\n---\nCuerpo.\n",
		"plana.md":           "Solo cuerpo.\n",
		"08 Sistema/n.md":    "---\nestado: activo\n---\nCuerpo.\n",
		"10 Fuentes/n.md":    "---\nestado: activo\n---\nCuerpo.\n",
		"08 Sistema/otra.md": "---\ntipo: raro\n---\nCuerpo.\n",
	}
	dir := t.TempDir()
	for ruta, contenido := range casos {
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
		t.Fatal(err)
	}
	if got := (tipoInvalido{}).Revisar(b); len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
