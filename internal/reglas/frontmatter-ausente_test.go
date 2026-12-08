package reglas

import (
	"reflect"
	"testing"
)

func TestFrontmatterAusente(t *testing.T) {
	got := revisarEjemplo(t, "frontmatter-ausente", "frontmatter-ausente")
	want := []Aviso{
		{"frontmatter-ausente", "sin-cierre.md", 1, "el frontmatter no es YAML válido"},
		{"frontmatter-ausente", "sin-frontmatter.md", 1, "la nota no tiene frontmatter"},
		{"frontmatter-ausente", "yaml-invalido.md", 1, "el frontmatter no es YAML válido"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("avisos = %+v\nquiero  %+v", got, want)
	}
}
