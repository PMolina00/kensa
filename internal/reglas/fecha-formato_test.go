package reglas

import (
	"reflect"
	"testing"
)

func comprobarFechaFormato(t *testing.T, carpeta string, want []Aviso) {
	t.Helper()
	got := revisarEjemplo(t, "fecha-formato", carpeta)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}

// CA-1: fechas válidas o propiedades vacías → ninguno.
func TestFechaFormatoValidas(t *testing.T) {
	comprobarFechaFormato(t, "fecha-formato/validas", nil)
}

// CA-2: fechas inválidas → un aviso cada una, en su línea.
func TestFechaFormatoInvalidas(t *testing.T) {
	comprobarFechaFormato(t, "fecha-formato/invalidas", []Aviso{
		{"fecha-formato", "malas.md", 3, "creada: invalid date: 2026-1-5"},
		{"fecha-formato", "malas.md", 4, "fecha: invalid date: 20/11/2026"},
		{"fecha-formato", "malas.md", 5, "inicio: invalid date: 2026-02-30"},
	})
}

// CA-3: semana GGGG-Www.
func TestFechaFormatoSemana(t *testing.T) {
	comprobarFechaFormato(t, "fecha-formato/semana", []Aviso{
		{"fecha-formato", "sin-w.md", 2, "semana: invalid date: 2026-47"},
		{"fecha-formato", "w54.md", 2, "semana: invalid date: 2026-W54"},
	})
}

// CA-4: propiedades fuera de la lista y fechas en el cuerpo → ninguno.
func TestFechaFormatoIgnoradas(t *testing.T) {
	comprobarFechaFormato(t, "fecha-formato/ignoradas", nil)
}
