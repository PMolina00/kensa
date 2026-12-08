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
		{`a\b.md`, `a\b`, `nombre con carácter no permitido: \`},
		{"a:b.md", "a:b", "nombre con carácter no permitido: :"},
		{"a*b.md", "a*b", "nombre con carácter no permitido: *"},
		{"a?b.md", "a?b", "nombre con carácter no permitido: ?"},
		{`a"b.md`, `a"b`, `nombre con carácter no permitido: "`},
		{"a<b.md", "a<b", "nombre con carácter no permitido: <"},
		{"a>b.md", "a>b", "nombre con carácter no permitido: >"},
		{"a|b.md", "a|b", "nombre con carácter no permitido: |"},
		{"a:b?c.md", "a:b?c", "nombre con carácter no permitido: :"},
		{"idea..md", "idea.", "el nombre empieza o termina por espacio o punto"},
		{" idea.md", " idea", "el nombre empieza o termina por espacio o punto"},
		{"08 Sistema/idea..md", "idea.", "el nombre empieza o termina por espacio o punto"},
		{"10 Fuentes/a:b.md", "a:b", "nombre con carácter no permitido: :"},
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
