package reglas

import "testing"

func TestFrontmatterAusente(t *testing.T) {
	const (
		id         = "frontmatter-ausente"
		msgMissing = "note has no frontmatter"
		msgInvalid = "frontmatter is not valid YAML"
	)
	casos := []struct {
		nombre string
		texto  string
		want   []Aviso
	}{
		{"no frontmatter", "# Title\n\nbody\n", []Aviso{{id, "n.md", 1, msgMissing}}},
		// An empty note is reported by nota-vacia only, not twice.
		{"empty note", "", nil},
		{"blank note", "\n  \n", nil},
		{"unclosed", "---\ntitulo: Ejemplo\n\nbody\n", []Aviso{{id, "n.md", 1, msgInvalid}}},
		{"invalid YAML", "---\ntitulo: [unclosed\n---\nbody\n", []Aviso{{id, "n.md", 1, msgInvalid}}},
		{"valid", "---\ntitulo: Ejemplo\n---\nbody\n", nil},
		{"closed and empty", "---\n---\nbody\n", nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, map[string]string{"n.md": c.texto}), c.want)
		})
	}
}

func TestFrontmatterAusenteExcludedFolders(t *testing.T) {
	got := revisarNotas(t, "frontmatter-ausente", map[string]string{
		"08 Sistema/plantilla.md": "no frontmatter\n",
		"10 Fuentes/fuente.md":    "no frontmatter\n",
		"01 Proyectos/ok.md":      "---\ntitulo: Ejemplo\n---\n",
	})
	checkAvisos(t, got, nil)
}
