package reglas

import (
	"reflect"
	"strings"
	"testing"
)

// avisosTF devuelve los avisos de tarea-formato de las notas bajo prefijo.
func avisosTF(t *testing.T, prefijo string) []Aviso {
	t.Helper()
	var got []Aviso
	for _, a := range revisarEjemplo(t, "tarea-formato", "tarea-formato") {
		if strings.HasPrefix(a.Ruta, prefijo) {
			got = append(got, a)
		}
	}
	return got
}

func comprobarAvisosTF(t *testing.T, prefijo string, want []Aviso) {
	t.Helper()
	got := avisosTF(t, prefijo)
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

func TestTareaFormatoCA1(t *testing.T) {
	comprobarAvisosTF(t, "ca1.md", []Aviso{
		{"tarea-formato", "ca1.md", 4, "task has no due date"},
		{"tarea-formato", "ca1.md", 5, "task has no text"},
	})
}

func TestTareaFormatoCA2(t *testing.T) {
	comprobarAvisosTF(t, "ca2.md", []Aviso{
		{"tarea-formato", "ca2.md", 3, "invalid task date: 25/11/2026"},
		{"tarea-formato", "ca2.md", 4, "invalid task date: 2026-13-01"},
	})
}

func TestTareaFormatoCA3(t *testing.T) {
	comprobarAvisosTF(t, "ca3.md", nil)
}

func TestTareaFormatoCA4(t *testing.T) {
	comprobarAvisosTF(t, "ca4.md", []Aviso{
		{"tarea-formato", "ca4.md", 3, "task has no due date"},
		{"tarea-formato", "ca4.md", 8, "task has no due date"},
	})
}

func TestTareaFormatoCA5(t *testing.T) {
	for _, carpeta := range []string{"07 Archivo/", "08 Sistema/", "10 Fuentes/"} {
		t.Run(carpeta, func(t *testing.T) {
			comprobarAvisosTF(t, carpeta, nil)
		})
	}
}
