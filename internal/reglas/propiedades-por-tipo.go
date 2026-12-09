package reglas

import (
	"sort"

	"github.com/PMolina00/kensa/internal/boveda"
)

// obligatorias mirrors the required-properties table in
// docs/vault-conventions.md (area, home and sistema have none).
var obligatorias = map[string][]string{
	"decision":      {"estado", "proyecto", "creada"},
	"diaria":        {"fecha"},
	"documentacion": {"tecnologia", "estado", "actualizada", "tags"},
	"entrega":       {"proyecto", "fecha", "estado", "rama", "historias", "bloqueadas", "consumo_5h"},
	"recurso":       {"estado", "creada"},
	"historia":      {"id", "proyecto", "estado", "prioridad", "riesgo", "tamano", "origen", "rama", "entrega", "consumo_5h", "creada"},
	"idea":          {"estado", "proyecto", "origen", "creada", "historias"},
	"estudio":       {"materia", "estado", "fuente", "creada", "tags"},
	"conocimiento":  {"creada", "tema", "tags", "fuente"},
	"inbox":         {"creada", "tags"},
	"proyecto":      {"estado", "prioridad", "area", "inicio", "fecha_limite", "tags"},
	"reunion":       {"fecha", "proyecto", "asistentes"},
	"semanal":       {"semana"},
	"tarea":         {"estado", "prioridad", "proyecto", "fecha_limite", "creada"},
}

type propiedadesPorTipo struct{}

func init() { Registrar(propiedadesPorTipo{}) }

func (propiedadesPorTipo) ID() string { return "propiedades-por-tipo" }

func (propiedadesPorTipo) Descripcion() string {
	return "Required properties missing for the note type"
}

func (r propiedadesPorTipo) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if excluida(n) {
			continue
		}
		tipo, _ := n.Frontmatter["tipo"].(string)
		props, ok := obligatorias[tipo]
		if !ok {
			continue
		}
		var faltan []string
		for _, p := range props {
			_, esta := n.Frontmatter[p]
			if p == "creada" && tipo == "recurso" && !esta {
				_, esta = n.Frontmatter["capturada"]
			}
			if !esta {
				faltan = append(faltan, p)
			}
		}
		sort.Strings(faltan)
		for _, p := range faltan {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "missing property " + p + " (tipo " + tipo + ")"})
		}
	}
	return avisos
}
