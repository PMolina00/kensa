package reglas

import "testing"

func TestPropiedadesPorTipo(t *testing.T) {
	const id = "propiedades-por-tipo"
	missing := func(ruta, prop, tipo string) Aviso {
		return Aviso{id, ruta, 1, "missing property " + prop + " (tipo " + tipo + ")"}
	}
	casos := []struct {
		nombre, dir string
		want        []Aviso
	}{
		// One complete note per type, plus a proyecto with an empty area.
		{"complete notes", "propiedades-por-tipo/completas", nil},
		{"tarea missing proyecto and creada", "propiedades-por-tipo/tarea", []Aviso{
			missing("tarea-incompleta.md", "creada", "tarea"),
			missing("tarea-incompleta.md", "proyecto", "tarea"),
		}},
		// capturada stands in for creada; with neither, creada is reported.
		{"recurso dates", "propiedades-por-tipo/recurso", []Aviso{
			missing("recurso-sin-fechas.md", "creada", "recurso"),
		}},
		// area, home, sistema, unknown tipo and no tipo.
		{"types without required properties", "propiedades-por-tipo/sin-reglas", nil},
		{"excluded folders", "propiedades-por-tipo/excluidas", nil},
		// Several warnings for one note come out sorted by property, and a
		// recurso's estado is checked independently of creada.
		{"edge cases", "propiedades-por-tipo/limites", []Aviso{
			missing("recurso-sin-estado.md", "estado", "recurso"),
			missing("tarea-vacia.md", "creada", "tarea"),
			missing("tarea-vacia.md", "estado", "tarea"),
			missing("tarea-vacia.md", "fecha_limite", "tarea"),
			missing("tarea-vacia.md", "prioridad", "tarea"),
			missing("tarea-vacia.md", "proyecto", "tarea"),
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarEjemplo(t, id, c.dir), c.want)
		})
	}
}
