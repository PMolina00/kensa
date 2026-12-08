package reglas

import (
	"reflect"
	"testing"

	"github.com/PMolina00/kensa/internal/boveda"
)

const (
	msgEspacioPunto = "el nombre empieza o termina por espacio o punto"
	msgCaracter     = "nombre con carácter no permitido: "
)

// avisosNombreInvalido ejecuta la regla sobre una Boveda en memoria con una
// nota por cada par (ruta, nombre).
func avisosNombreInvalido(t *testing.T, notas ...[2]string) []Aviso {
	t.Helper()
	r, ok := registro["nombre-invalido"]
	if !ok {
		t.Fatal("la regla nombre-invalido no está registrada")
	}
	b := &boveda.Boveda{Indice: map[string][]*boveda.Nota{}}
	for _, p := range notas {
		n := &boveda.Nota{Ruta: p[0], Nombre: p[1], CuerpoDesde: 1}
		b.Notas = append(b.Notas, n)
		b.Indice[n.Nombre] = append(b.Indice[n.Nombre], n)
	}
	return r.Revisar(b)
}

// CA-1: caracteres prohibidos, un solo aviso por nota, espacio o punto en los
// extremos y carpetas 08 Sistema/ y 10 Fuentes/ incluidas.
func TestNombreInvalido_CA1(t *testing.T) {
	casos := []struct {
		nombre string
		ruta   string
		nom    string
		msg    string
	}{
		{"barra invertida", `a\b.md`, `a\b`, msgCaracter + `\`},
		{"dos puntos", "a:b.md", "a:b", msgCaracter + ":"},
		{"asterisco", "a*b.md", "a*b", msgCaracter + "*"},
		{"interrogación", "a?b.md", "a?b", msgCaracter + "?"},
		{"comillas", `a"b.md`, `a"b`, msgCaracter + `"`},
		{"menor", "a<b.md", "a<b", msgCaracter + "<"},
		{"mayor", "a>b.md", "a>b", msgCaracter + ">"},
		{"barra vertical", "a|b.md", "a|b", msgCaracter + "|"},
		{"dos prohibidos, el primero", "a:b?c.md", "a:b?c", msgCaracter + ":"},
		{"prohibido y punto final", "a:b..md", "a:b.", msgCaracter + ":"},
		{"termina en punto", "idea..md", "idea.", msgEspacioPunto},
		{"empieza por espacio", " idea.md", " idea", msgEspacioPunto},
		{"termina en espacio", "idea .md", "idea ", msgEspacioPunto},
		{"empieza por punto", ".idea.md", ".idea", msgEspacioPunto},
		{"bajo 08 Sistema", "08 Sistema/idea..md", "idea.", msgEspacioPunto},
		{"bajo 10 Fuentes", "10 Fuentes/a:b.md", "a:b", msgCaracter + ":"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := avisosNombreInvalido(t, [2]string{c.ruta, c.nom})
			want := []Aviso{{"nombre-invalido", c.ruta, 1, c.msg}}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, want)
			}
		})
	}
}

// CA-2: un nombre normal con tildes, guiones y espacios interiores no avisa.
func TestNombreInvalido_CA2(t *testing.T) {
	got := avisosNombreInvalido(t, [2]string{
		"Reunión de año-nuevo con José.md", "Reunión de año-nuevo con José",
	})
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
