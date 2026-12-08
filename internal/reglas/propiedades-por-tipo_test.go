package reglas

import (
	"reflect"
	"testing"
)

func avisoFalta(ruta, prop, tipo string) Aviso {
	return Aviso{"propiedades-por-tipo", ruta, 1, "falta la propiedad " + prop + " (tipo " + tipo + ")"}
}

// Límites no cubiertos por la aceptación: varios avisos de una nota salen
// ordenados por nombre, y en recurso `estado` se comprueba aparte de `creada`.
func TestPropiedadesPorTipoLimites(t *testing.T) {
	got := revisarEjemplo(t, "propiedades-por-tipo", "propiedades-por-tipo/limites")
	want := []Aviso{
		avisoFalta("recurso-sin-estado.md", "estado", "recurso"),
		avisoFalta("tarea-vacia.md", "creada", "tarea"),
		avisoFalta("tarea-vacia.md", "estado", "tarea"),
		avisoFalta("tarea-vacia.md", "fecha_limite", "tarea"),
		avisoFalta("tarea-vacia.md", "prioridad", "tarea"),
		avisoFalta("tarea-vacia.md", "proyecto", "tarea"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
