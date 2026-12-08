package reglas

import (
	"reflect"
	"testing"
)

func TestNotaVacia(t *testing.T) {
	got := revisarEjemplo(t, "nota-vacia", "nota-vacia")
	want := []Aviso{
		{"nota-vacia", "en-blanco.md", 1, "la nota está vacía"},
		{"nota-vacia", "vacia.md", 1, "la nota está vacía"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
