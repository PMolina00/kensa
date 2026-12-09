package reglas

import (
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

func revisarNombre(ruta, nombre string) []Aviso {
	b := &boveda.Boveda{Notas: []*boveda.Nota{{Ruta: ruta, Nombre: nombre}}}
	return nombreInvalido{}.Revisar(b)
}

func TestNombreInvalidoAvisos(t *testing.T) {
	casos := []struct{ ruta, nombre, msg string }{
		{`a\b.md`, `a\b`, `name contains a forbidden character: \`},
		{"a:b.md", "a:b", "name contains a forbidden character: :"},
		{"a*b.md", "a*b", "name contains a forbidden character: *"},
		{"a?b.md", "a?b", "name contains a forbidden character: ?"},
		{`a"b.md`, `a"b`, `name contains a forbidden character: "`},
		{"a<b.md", "a<b", "name contains a forbidden character: <"},
		{"a>b.md", "a>b", "name contains a forbidden character: >"},
		{"a|b.md", "a|b", "name contains a forbidden character: |"},
		{"a:b?c.md", "a:b?c", "name contains a forbidden character: :"},
		{"idea..md", "idea.", "name starts or ends with a space or a dot"},
		{" idea.md", " idea", "name starts or ends with a space or a dot"},
		{"08 Sistema/idea..md", "idea.", "name starts or ends with a space or a dot"},
		{"10 Fuentes/a:b.md", "a:b", "name contains a forbidden character: :"},
	}
	for _, c := range casos {
		want := []Aviso{{"nombre-invalido", c.ruta, 1, c.msg}}
		if got := revisarNombre(c.ruta, c.nombre); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: avisos = %+v\nquiero  %+v", c.nombre, got, want)
		}
	}
}

func TestNombreInvalidoNormal(t *testing.T) {
	nombre := "Reunión de año-nuevo con José"
	if got := revisarNombre(nombre+".md", nombre); len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
