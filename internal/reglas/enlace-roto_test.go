package reglas

import "testing"

func TestEnlaceRoto(t *testing.T) {
	const id = "enlace-roto"
	const target = "# X\n"
	casos := []struct {
		nombre string
		notas  map[string]string
		want   []Aviso
	}{
		{"existing targets", map[string]string{
			"Nota.md":             target,
			"01 Proyectos/X.md":   target,
			"10 Fuentes/Libro.md": target,
			"origen.md":           "# Origen\n[[Nota]]\n[[Nota|alias]]\n[[Nota#Encabezado]]\n[[01 Proyectos/X]]\n[[Libro]]\n",
		}, nil},
		// Obsidian trims whitespace inside a wikilink.
		{"whitespace inside link", map[string]string{
			"Nota.md":   target,
			"origen.md": "# Origen\n[[Nota ]]\n[[ Nota]]\n[[Nota\t]]\n[[Nota #Enc]]\n[[Nota |alias]]\n[[Nota\u00a0]]\n",
		}, nil},
		{"missing note", map[string]string{
			"uno.md": "# Uno\n\n[[Inexistente]]\n",
			"dos.md": "# Dos\n\n[[A]] y [[B]]\n",
		}, []Aviso{
			{id, "dos.md", 3, "link to missing note: A"},
			{id, "dos.md", 3, "link to missing note: B"},
			{id, "uno.md", 3, "link to missing note: Inexistente"},
		}},
		{"attachments", map[string]string{
			"foto.png": "x",
			"bien.md":  "# Bien\n![[foto.png]]\n",
			"mal.md":   "# Mal\n![[otra.png]]\n[[doc.pdf]]\n",
		}, []Aviso{
			{id, "mal.md", 2, "missing attachment: otra.png"},
			{id, "mal.md", 3, "missing attachment: doc.pdf"},
		}},
		{"own heading and code block", map[string]string{
			"a.md": "# A\n## Sección\n[[#Sección]]\n```\n[[Inexistente]]\n```\n",
		}, nil},
		{"excluded source folders", map[string]string{
			"08 Sistema/s.md": "# S\n[[Inexistente]]\n",
			"10 Fuentes/f.md": "# F\n[[Inexistente]]\n",
		}, nil},
		{"dot in note name", map[string]string{
			"Reunión v1.2.md": "# Reunión v1.2\n",
			"o.md":            "# O\n[[Reunión v1.2]]\n",
		}, nil},
		{"wikilink in table with escaped pipe", map[string]string{
			"otra.md": "---\ntipo: inbox\ncreada: 2026-01-01\n---\nTexto.\n",
			"uno.md":  "---\ntipo: inbox\ncreada: 2026-01-01\n---\n| a | b |\n|---|---|\n| [[otra\\|alias]] | x |\n",
		}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, c.notas), c.want)
		})
	}
}
