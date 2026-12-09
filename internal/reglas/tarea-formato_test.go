package reglas

import "testing"

func TestTareaFormato(t *testing.T) {
	const (
		id   = "tarea-formato"
		ruta = "notas/n.md"
	)
	aviso := func(linea int, msg string) Aviso { return Aviso{id, ruta, linea, msg} }
	casos := []struct {
		nombre    string
		contenido string
		want      []Aviso
	}{
		{"complete", "# T\n\n- [ ] Comprar pan 📅 2026-11-25\n", nil},
		{"no due date", "# T\n\n- [ ] Comprar pan\n", []Aviso{aviso(3, "task has no due date")}},
		{"no text", "# T\n\n- [ ] 📅 2026-11-25\n", []Aviso{aviso(3, "task has no text")}},
		{"wrong date format", "# T\n\n- [ ] Comprar pan 📅 25/11/2026\n",
			[]Aviso{aviso(3, "invalid task date: 25/11/2026")}},
		{"month 13 on a done task", "# T\n\n- [x] Hecho 📅 2026-13-01\n",
			[]Aviso{aviso(3, "invalid task date: 2026-13-01")}},
		{"February 30", "# T\n\n- [ ] Comprar pan 📅 2026-02-30\n",
			[]Aviso{aviso(3, "invalid task date: 2026-02-30")}},
		{"done without date", "# T\n\n- [x] Hecho\n", nil},
		{"indented", "# T\n\n  - [ ] Comprar pan\n", []Aviso{aviso(3, "task has no due date")}},
		{"inside code block", "# T\n\n```\n- [ ] Comprar pan\n```\n", nil},
		{"after code block", "# T\n\n```\n- [ ] En código\n```\n- [ ] Comprar pan\n",
			[]Aviso{aviso(6, "task has no due date")}},
		{"plain list item", "# T\n\n- texto\n", nil},
		{"line number counts frontmatter", "---\ntipo: nota\n---\n- [ ] Comprar pan\n",
			[]Aviso{aviso(4, "task has no due date")}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, map[string]string{ruta: c.contenido}), c.want)
		})
	}
}

func TestTareaFormatoExcludedFolders(t *testing.T) {
	for _, carpeta := range []string{"07 Archivo", "08 Sistema", "10 Fuentes"} {
		t.Run(carpeta, func(t *testing.T) {
			got := revisarNotas(t, "tarea-formato", map[string]string{carpeta + "/n.md": "# T\n\n- [ ] Comprar pan\n"})
			checkAvisos(t, got, nil)
		})
	}
}
