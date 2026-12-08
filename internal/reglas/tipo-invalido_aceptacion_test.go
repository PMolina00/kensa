package reglas

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// avisosTipoInvalido crea una bóveda temporal con una sola nota y devuelve
// los avisos de la regla tipo-invalido.
func avisosTipoInvalido(t *testing.T, ruta, contenido string) []Aviso {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, filepath.FromSlash(ruta))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := boveda.Cargar(dir)
	if err != nil {
		t.Fatalf("cargando bóveda: %v", err)
	}
	for _, r := range Todas() {
		if r.ID() == "tipo-invalido" {
			return r.Revisar(b)
		}
	}
	t.Fatal("regla tipo-invalido no registrada")
	return nil
}

// CA-1: un aviso por nota con el texto y la línea indicados.
func TestTipoInvalidoAceptacionCA1(t *testing.T) {
	casos := []struct {
		nombre, contenido string
		want              []Aviso
	}{
		{"sin tipo", "---\nestado: activo\n---\nCuerpo.\n",
			[]Aviso{{"tipo-invalido", "n.md", 1, "falta la propiedad tipo"}}},
		{"tipo vacío", "---\nestado: activo\ntipo:\n---\nCuerpo.\n",
			[]Aviso{{"tipo-invalido", "n.md", 3, "falta la propiedad tipo"}}},
		{"tipo desconocido", "---\nestado: activo\ntipo: proyeto\n---\nCuerpo.\n",
			[]Aviso{{"tipo-invalido", "n.md", 3, "tipo desconocido: proyeto"}}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := avisosTipoInvalido(t, "n.md", c.contenido)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}

// CA-2: cero avisos para tipos válidos, sin frontmatter y carpetas excluidas.
func TestTipoInvalidoAceptacionCA2(t *testing.T) {
	type caso struct{ nombre, ruta, contenido string }
	var casos []caso
	validos := []string{"inbox", "proyecto", "tarea", "estudio", "documentacion",
		"conocimiento", "recurso", "reunion", "diaria", "semanal", "area", "idea",
		"historia", "decision", "entrega", "home", "sistema"}
	for _, v := range validos {
		casos = append(casos, caso{"tipo " + v, "n.md", "---\ntipo: " + v + "\n---\nCuerpo.\n"})
	}
	casos = append(casos,
		caso{"sin frontmatter", "n.md", "Solo cuerpo.\n"},
		caso{"08 Sistema sin tipo", "08 Sistema/n.md", "---\nestado: activo\n---\nCuerpo.\n"},
		caso{"10 Fuentes sin tipo", "10 Fuentes/n.md", "---\nestado: activo\n---\nCuerpo.\n"},
	)
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := avisosTipoInvalido(t, c.ruta, c.contenido); len(got) != 0 {
				t.Errorf("avisos = %+v\nquiero ninguno", got)
			}
		})
	}
}
