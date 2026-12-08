package reglas

import (
	"reflect"
	"testing"
)

const reglaPropiedadesPorTipo = "propiedades-por-tipo"

func avisoProp(ruta, prop, tipo string) Aviso {
	return Aviso{reglaPropiedadesPorTipo, ruta, 1, "falta la propiedad " + prop + " (tipo " + tipo + ")"}
}

// CA-1: una nota completa por tipo, y proyecto con `area:` vacía → 0 avisos.
func TestAceptacionPropiedadesPorTipoCompletas(t *testing.T) {
	got := revisarEjemplo(t, reglaPropiedadesPorTipo, "aceptacion-propiedades-por-tipo/completas")
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-2: tarea sin proyecto ni creada → 2 avisos en línea 1, creada antes que proyecto.
func TestAceptacionPropiedadesPorTipoTarea(t *testing.T) {
	got := revisarEjemplo(t, reglaPropiedadesPorTipo, "aceptacion-propiedades-por-tipo/tarea")
	want := []Aviso{
		avisoProp("tarea-incompleta.md", "creada", "tarea"),
		avisoProp("tarea-incompleta.md", "proyecto", "tarea"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-3: recurso con capturada sin creada → 0; sin creada ni capturada → 1 aviso.
func TestAceptacionPropiedadesPorTipoRecurso(t *testing.T) {
	got := revisarEjemplo(t, reglaPropiedadesPorTipo, "aceptacion-propiedades-por-tipo/recurso")
	want := []Aviso{avisoProp("recurso-sin-fechas.md", "creada", "recurso")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-4: area, home, sistema, tipo desconocido y sin tipo → 0 avisos.
func TestAceptacionPropiedadesPorTipoSinReglas(t *testing.T) {
	got := revisarEjemplo(t, reglaPropiedadesPorTipo, "aceptacion-propiedades-por-tipo/sin-reglas")
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-5: tarea vacía bajo `08 Sistema/` y `10 Fuentes/` → 0 avisos.
func TestAceptacionPropiedadesPorTipoExcluidas(t *testing.T) {
	got := revisarEjemplo(t, reglaPropiedadesPorTipo, "aceptacion-propiedades-por-tipo/excluidas")
	if len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
