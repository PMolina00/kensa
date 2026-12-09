package reglas

import "testing"

func TestNombreDuplicado(t *testing.T) {
	const id = "nombre-duplicado"
	casos := []struct {
		nombre string
		rutas  []string
		want   []Aviso
	}{
		{"same name in two folders", []string{"a/Nota.md", "b/Nota.md"}, []Aviso{
			{id, "a/Nota.md", 1, "name also used by: b/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/Nota.md"},
		}},
		{"case-insensitive", []string{"a/nota.md", "b/Nota.md"}, []Aviso{
			{id, "a/nota.md", 1, "name also used by: b/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/nota.md"},
		}},
		{"three notes", []string{"a/Nota.md", "b/Nota.md", "c/Nota.md"}, []Aviso{
			{id, "a/Nota.md", 1, "name also used by: b/Nota.md, c/Nota.md"},
			{id, "b/Nota.md", 1, "name also used by: a/Nota.md, c/Nota.md"},
			{id, "c/Nota.md", 1, "name also used by: a/Nota.md, b/Nota.md"},
		}},
		{"different names", []string{"a/Uno.md", "b/Dos.md"}, nil},
		{"system folders are not excluded", []string{"08 Sistema/Nota.md", "10 Fuentes/Nota.md", "a/Nota.md"}, []Aviso{
			{id, "08 Sistema/Nota.md", 1, "name also used by: 10 Fuentes/Nota.md, a/Nota.md"},
			{id, "10 Fuentes/Nota.md", 1, "name also used by: 08 Sistema/Nota.md, a/Nota.md"},
			{id, "a/Nota.md", 1, "name also used by: 08 Sistema/Nota.md, 10 Fuentes/Nota.md"},
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			notas := map[string]string{}
			for _, r := range c.rutas {
				notas[r] = "content\n"
			}
			checkAvisos(t, revisarNotas(t, id, notas), c.want)
		})
	}
}
