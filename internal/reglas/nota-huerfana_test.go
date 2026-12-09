package reglas

import "testing"

func TestNotaHuerfana(t *testing.T) {
	const id = "nota-huerfana"
	orphan := func(ruta string) Aviso {
		return Aviso{id, ruta, 1, "orphan note: links to no existing note and has no incoming links"}
	}
	casos := []struct {
		nombre string
		notas  map[string]string
		want   []Aviso
	}{
		{"isolated", map[string]string{"sola.md": "# Sola\n\ntexto\n"}, []Aviso{orphan("sola.md")}},
		{"link to missing note", map[string]string{"a.md": "# A\n\n[[no-existe]]\n"}, []Aviso{orphan("a.md")}},
		{"links to existing note", map[string]string{
			"a.md": "# A\n\n[[b]]\n",
			"b.md": "# B\n\n[[a]]\n",
		}, nil},
		{"linked from another note", map[string]string{
			"a.md": "# A\n\n[[b]]\n",
			"b.md": "# B\n\ntexto\n",
		}, nil},
		{"link to itself", map[string]string{"a.md": "# A\n\n[[a]]\n"}, []Aviso{orphan("a.md")}},
		{"link to own heading", map[string]string{"a.md": "# A\n\n[[#seccion]]\n"}, []Aviso{orphan("a.md")}},
		// An empty note is reported by nota-vacia only.
		{"empty note", map[string]string{"a.md": ""}, nil},
		{"inbox folder", map[string]string{"00 Inbox/a.md": "# A\n"}, nil},
		{"journal folder", map[string]string{"06 Diario/a.md": "# A\n"}, nil},
		{"archive folder", map[string]string{"07 Archivo/a.md": "# A\n"}, nil},
		{"system folder", map[string]string{"08 Sistema/a.md": "# A\n"}, nil},
		{"sources folder", map[string]string{"10 Fuentes/a.md": "# A\n"}, nil},
		{"tipo home", map[string]string{"a.md": "---\ntipo: home\n---\n# A\n"}, nil},
		{"tipo sistema", map[string]string{"a.md": "---\ntipo: sistema\n---\n# A\n"}, nil},
		{"tipo diaria", map[string]string{"a.md": "---\ntipo: diaria\n---\n# A\n"}, nil},
		{"tipo semanal", map[string]string{"a.md": "---\ntipo: semanal\n---\n# A\n"}, nil},
		{"incoming link from 06 Diario", map[string]string{
			"a.md":           "# A\n\ntexto\n",
			"06 Diario/d.md": "# D\n\n[[a]]\n",
		}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, c.notas), c.want)
		})
	}
}
