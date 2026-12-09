package reglas

import "testing"

func TestTipoInvalido(t *testing.T) {
	const id = "tipo-invalido"
	casos := []struct {
		nombre, contenido string
		want              []Aviso
	}{
		{"no tipo", "---\nestado: activo\n---\nCuerpo.\n",
			[]Aviso{{id, "n.md", 1, "missing property tipo"}}},
		{"empty tipo", "---\nestado: activo\ntipo:\n---\nCuerpo.\n",
			[]Aviso{{id, "n.md", 3, "missing property tipo"}}},
		{"unknown tipo", "---\nestado: activo\ntipo: proyeto\n---\nCuerpo.\n",
			[]Aviso{{id, "n.md", 3, "unknown tipo: proyeto"}}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, map[string]string{"n.md": c.contenido}), c.want)
		})
	}
}

func TestTipoInvalidoNoWarnings(t *testing.T) {
	type caso struct{ nombre, ruta, contenido string }
	var casos []caso
	for _, v := range []string{"inbox", "proyecto", "tarea", "estudio", "documentacion",
		"conocimiento", "recurso", "reunion", "diaria", "semanal", "area", "idea",
		"historia", "decision", "entrega", "home", "sistema"} {
		casos = append(casos, caso{"tipo " + v, "n.md", "---\ntipo: " + v + "\n---\nCuerpo.\n"})
	}
	casos = append(casos,
		caso{"no frontmatter", "n.md", "Solo cuerpo.\n"},
		caso{"08 Sistema without tipo", "08 Sistema/n.md", "---\nestado: activo\n---\nCuerpo.\n"},
		caso{"10 Fuentes without tipo", "10 Fuentes/n.md", "---\nestado: activo\n---\nCuerpo.\n"},
		caso{"08 Sistema with unknown tipo", "08 Sistema/n.md", "---\ntipo: raro\n---\nCuerpo.\n"},
	)
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, "tipo-invalido", map[string]string{c.ruta: c.contenido}), nil)
		})
	}
}
