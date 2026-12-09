package reglas

import (
	"reflect"
	"testing"
)

func TestNombreDuplicado(t *testing.T) {
	const id = "nombre-duplicado"
	casos := []struct {
		carpeta string
		want    []Aviso
	}{
		{"ca1", []Aviso{
			{id, "a/Nota.md", 1, "name also used by: b/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/Nota.md"},
		}},
		{"ca2", []Aviso{
			{id, "a/nota.md", 1, "name also used by: b/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/nota.md"},
		}},
		{"ca3", []Aviso{
			{id, "a/Nota.md", 1, "name also used by: b/Nota.md, c/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/Nota.md, c/Nota.md"},
			{id, "c/Nota.md", 1, "name also used by: a/Nota.md, b/Nota.md"},
		}},
		{"ca4", nil},
		{"ca5", []Aviso{
			{id, "08 Sistema/Nota.md", 1, "name also used by: 10 Fuentes/Nota.md, a/Nota.md"},
			{id, "10 Fuentes/Nota.md", 1, "name also used by: 08 Sistema/Nota.md, a/Nota.md"},
			{id, "a/Nota.md", 1, "name also used by: 08 Sistema/Nota.md, 10 Fuentes/Nota.md"},
		}},
	}
	for _, c := range casos {
		t.Run(c.carpeta, func(t *testing.T) {
			got := revisarEjemplo(t, id, id+"/"+c.carpeta)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("avisos = %+v\nquiero  %+v", got, c.want)
			}
		})
	}
}
