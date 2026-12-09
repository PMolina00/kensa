package reglas

import "testing"

func TestFechaFormato(t *testing.T) {
	const id = "fecha-formato"
	aviso := func(ruta string, linea int, prop, valor string) Aviso {
		return Aviso{id, ruta, linea, prop + ": invalid date: " + valor}
	}
	nota := func(frontmatter string) string {
		return "---\n" + frontmatter + "---\n\nTexto.\n"
	}
	casos := []struct {
		nombre string
		notas  map[string]string
		want   []Aviso
	}{
		{"valid or empty dates", map[string]string{
			"completa.md": nota("creada: 2026-11-20\nfecha: 2026-11-20\ninicio: 2026-11-20\nfecha_limite: 2026-11-20\nactualizada: 2026-11-20\ncapturada: 2026-11-20\n"),
			"vacias.md":   nota("creada:\nfecha:\ninicio:\nfecha_limite:\nactualizada:\ncapturada:\n"),
			"comillas.md": nota("fecha: \"\"\n"),
		}, nil},
		{"invalid dates", map[string]string{
			"malas.md": nota("creada: 2026-1-5\nfecha: 20/11/2026\ninicio: 2026-02-30\n"),
		}, []Aviso{
			aviso("malas.md", 2, "creada", "2026-1-5"),
			aviso("malas.md", 3, "fecha", "20/11/2026"),
			aviso("malas.md", 4, "inicio", "2026-02-30"),
		}},
		{"ISO week", map[string]string{
			"ok.md":    nota("semana: 2026-W47\n"),
			"sin-w.md": nota("semana: 2026-47\n"),
			"w00.md":   nota("semana: 2026-W00\n"),
			"w54.md":   nota("semana: 2026-W54\n"),
		}, []Aviso{
			aviso("sin-w.md", 2, "semana", "2026-47"),
			aviso("w00.md", 2, "semana", "2026-W00"),
			aviso("w54.md", 2, "semana", "2026-W54"),
		}},
		{"other properties and body text", map[string]string{
			"otra.md": "---\nestado: 20/11/2026\n---\n\nEscrito el 2026-1-5.\n",
		}, nil},
		{"excluded folders", map[string]string{
			"08 Sistema/nota.md": nota("creada: 2026-02-30\nsemana: 2026-47\n"),
			"10 Fuentes/nota.md": nota("creada: 2026-02-30\nsemana: 2026-47\n"),
		}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			checkAvisos(t, revisarNotas(t, id, c.notas), c.want)
		})
	}
}
