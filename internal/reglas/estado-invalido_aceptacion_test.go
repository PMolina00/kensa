package reglas

import (
	"reflect"
	"sort"
	"testing"
)

// avisosEstado ejecuta estado-invalido sobre testdata/estado-invalido-aceptacion/<caso>
// y los devuelve ordenados por ruta para no depender del orden de carga.
func avisosEstado(t *testing.T, caso string) []Aviso {
	t.Helper()
	got := revisarEjemplo(t, "estado-invalido", "estado-invalido-aceptacion/"+caso)
	sort.Slice(got, func(i, j int) bool { return got[i].Ruta < got[j].Ruta })
	return got
}

// CA-1: un estado válido por cada tipo con lista (salvo estudio) no avisa.
func TestEstadoInvalidoAceptacionCA1ValidosNoAvisan(t *testing.T) {
	// Un archivo por tipo en testdata: proyecto (tabla.md), tarea, recurso,
	// idea, historia, decision, entrega y documentacion.
	if got := avisosEstado(t, "ca1"); len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-2: tarea con estado terminado avisa con la lista de tarea y la línea de estado:.
func TestEstadoInvalidoAceptacionCA2Tarea(t *testing.T) {
	got := avisosEstado(t, "ca2")
	want := []Aviso{
		{"estado-invalido", "tarea.md", 4, "estado no permitido para tarea: terminado (permitidos: pendiente, en-curso, hecha)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-3: la comparación distingue tildes y mayúsculas.
func TestEstadoInvalidoAceptacionCA3TildesYMayusculas(t *testing.T) {
	got := avisosEstado(t, "ca3")
	want := []Aviso{
		{"estado-invalido", "proyecto.md", 3, "estado no permitido para proyecto: Activo (permitidos: activo, completado, archivado)"},
		{"estado-invalido", "recurso.md", 3, "estado no permitido para recurso: leido (permitidos: por-leer, leyendo, leído)"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-4: estudio, sin tipo, tipo sin lista, sin estado y estado vacío no avisan.
func TestEstadoInvalidoAceptacionCA4NoValidables(t *testing.T) {
	if got := avisosEstado(t, "ca4"); len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}

// CA-5: se ignoran las notas bajo 08 Sistema/ y 10 Fuentes/.
func TestEstadoInvalidoAceptacionCA5RutasExcluidas(t *testing.T) {
	if got := avisosEstado(t, "ca5"); len(got) != 0 {
		t.Errorf("avisos = %+v\nquiero ninguno", got)
	}
}
