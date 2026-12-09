package reglas

import (
	"reflect"
	"sort"
	"testing"
)

// Casos internos que la aceptación no cubre: valor con espacios (comparación
// exacta), estado solo con espacios (se omite) y lista larga de historia.
func TestEstadoInvalidoLimites(t *testing.T) {
	got := revisarEjemplo(t, "estado-invalido", "estado-invalido")
	sort.Slice(got, func(i, j int) bool { return got[i].Ruta < got[j].Ruta })
	want := []Aviso{
		{"estado-invalido", "con-espacio.md", 4, "estado not allowed for tarea:  hecha (allowed: pendiente, en-curso, hecha)"},
		{"estado-invalido", "historia.md", 2, "estado not allowed for historia: cerrada (allowed: borrador, lista, en-curso, revision, hecha, bloqueada)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
