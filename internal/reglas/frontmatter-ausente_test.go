package reglas

import (
	"reflect"
	"testing"
)

func TestFrontmatterAusente(t *testing.T) {
	got := revisarEjemplo(t, "frontmatter-ausente", "frontmatter-ausente")
	want := []Aviso{
		{"frontmatter-ausente", "sin-cierre.md", 1, "frontmatter is not valid YAML"},
		{"frontmatter-ausente", "sin-frontmatter.md", 1, "note has no frontmatter"},
		{"frontmatter-ausente", "yaml-invalido.md", 1, "frontmatter is not valid YAML"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
