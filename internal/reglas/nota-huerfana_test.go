package reglas

import (
	"reflect"
	"testing"
)

func TestNotaHuerfana(t *testing.T) {
	got := revisarEjemplo(t, "nota-huerfana", "nota-huerfana")
	msg := "orphan note: links to no existing note and has no incoming links"
	want := []Aviso{
		{"nota-huerfana", "aislada.md", 1, msg},
		{"nota-huerfana", "propia.md", 1, msg},
		{"nota-huerfana", "rota.md", 1, msg},
		{"nota-huerfana", "vacio.md", 1, msg},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
