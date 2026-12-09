package reglas

import (
	"sort"
	"testing"
)

// revisarEstado runs estado-invalido over testdata/<dir>, sorted by path so the
// result does not depend on load order.
func revisarEstado(t *testing.T, dir string) []Aviso {
	t.Helper()
	got := revisarEjemplo(t, "estado-invalido", dir)
	sort.Slice(got, func(i, j int) bool { return got[i].Ruta < got[j].Ruta })
	return got
}

func TestEstadoInvalido(t *testing.T) {
	const id = "estado-invalido"
	casos := []struct {
		nombre, dir string
		want        []Aviso
	}{
		// One note per type with a status list (proyecto in tabla.md), each with a valid status.
		{"valid status per type", "estado-invalido/validos", nil},
		{"tarea with unknown status", "estado-invalido/tarea", []Aviso{
			{id, "tarea.md", 4, "estado not allowed for tarea: terminado (allowed: pendiente, en-curso, hecha)"},
		}},
		{"accents and case matter", "estado-invalido/tildes", []Aviso{
			{id, "proyecto.md", 3, "estado not allowed for proyecto: Activo (allowed: activo, completado, archivado)"},
			{id, "recurso.md", 3, "estado not allowed for recurso: leido (allowed: por-leer, leyendo, leído)"},
		}},
		// estudio, no tipo, tipo without a list, no estado and empty estado.
		{"not checkable", "estado-invalido/no-validables", nil},
		{"excluded folders", "estado-invalido/excluidas", nil},
		// Surrounding spaces are compared verbatim, whitespace-only status is
		// skipped, and the long historia list is reported in full.
		{"edge cases", "estado-invalido/limites", []Aviso{
			{id, "con-espacio.md", 4, "estado not allowed for tarea:  hecha (allowed: pendiente, en-curso, hecha)"},
			{id, "historia.md", 2, "estado not allowed for historia: cerrada (allowed: borrador, lista, en-curso, revision, hecha, bloqueada)"},
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarEstado(t, c.dir), c.want)
		})
	}
}
