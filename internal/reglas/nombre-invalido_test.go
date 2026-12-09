package reglas

import (
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

// revisarNombre runs nombre-invalido over an in-memory vault holding a single
// note. Building the vault in memory keeps names with characters that some
// file systems reject.
func revisarNombre(t *testing.T, ruta, nombre string) []Aviso {
	t.Helper()
	n := &boveda.Nota{Ruta: ruta, Nombre: nombre, CuerpoDesde: 1}
	b := &boveda.Boveda{
		Notas:  []*boveda.Nota{n},
		Indice: map[string][]*boveda.Nota{nombre: {n}},
	}
	return runRule(t, "nombre-invalido", b)
}

func TestNombreInvalido(t *testing.T) {
	const (
		msgEdge = "name starts or ends with a space or a dot"
		msgChar = "name contains a forbidden character: "
	)
	casos := []struct {
		caso   string
		ruta   string
		nombre string
		msg    string
	}{
		{"backslash", `a\b.md`, `a\b`, msgChar + `\`},
		{"colon", "a:b.md", "a:b", msgChar + ":"},
		{"asterisk", "a*b.md", "a*b", msgChar + "*"},
		{"question mark", "a?b.md", "a?b", msgChar + "?"},
		{"double quote", `a"b.md`, `a"b`, msgChar + `"`},
		{"less than", "a<b.md", "a<b", msgChar + "<"},
		{"greater than", "a>b.md", "a>b", msgChar + ">"},
		{"pipe", "a|b.md", "a|b", msgChar + "|"},
		{"two forbidden, first reported", "a:b?c.md", "a:b?c", msgChar + ":"},
		{"forbidden and trailing dot", "a:b..md", "a:b.", msgChar + ":"},
		{"trailing dot", "idea..md", "idea.", msgEdge},
		{"leading space", " idea.md", " idea", msgEdge},
		{"trailing space", "idea .md", "idea ", msgEdge},
		{"leading dot", ".idea.md", ".idea", msgEdge},
		{"under 08 Sistema", "08 Sistema/idea..md", "idea.", msgEdge},
		{"under 10 Fuentes", "10 Fuentes/a:b.md", "a:b", msgChar + ":"},
	}
	for _, c := range casos {
		t.Run(c.caso, func(t *testing.T) {
			got := revisarNombre(t, c.ruta, c.nombre)
			want := []Aviso{{"nombre-invalido", c.ruta, 1, c.msg}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("warnings = %+v\nwant       %+v", got, want)
			}
		})
	}
}

func TestNombreInvalidoValidName(t *testing.T) {
	nombre := "Reunión de año-nuevo con José"
	checkAvisos(t, revisarNombre(t, nombre+".md", nombre), nil)
}
