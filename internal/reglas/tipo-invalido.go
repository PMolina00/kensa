package reglas

import (
	"fmt"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// tiposValidos copia la lista de `tipo` de la sección Frontmatter de docs/convenciones-boveda.md.
var tiposValidos = []string{"inbox", "proyecto", "tarea", "estudio", "documentacion",
	"conocimiento", "recurso", "reunion", "diaria", "semanal", "area", "idea",
	"historia", "decision", "entrega", "home", "sistema"}

type tipoInvalido struct{}

func init() { Registrar(tipoInvalido{}) }

func (tipoInvalido) ID() string { return "tipo-invalido" }

func (tipoInvalido) Descripcion() string { return "Falta tipo o su valor no es un tipo conocido" }

func (r tipoInvalido) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if !n.TieneFrontmatter || !n.FrontmatterValido ||
			strings.HasPrefix(n.Ruta, "08 Sistema/") || strings.HasPrefix(n.Ruta, "10 Fuentes/") {
			continue
		}
		var valor string
		if bruto := n.Frontmatter["tipo"]; bruto != nil {
			valor = fmt.Sprint(bruto)
		}
		if strings.TrimSpace(valor) == "" {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaTipo(n), "falta la propiedad tipo"})
			continue
		}
		conocido := false
		for _, t := range tiposValidos {
			if t == valor {
				conocido = true
			}
		}
		if !conocido {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaTipo(n), "tipo desconocido: " + valor})
		}
	}
	return avisos
}

// lineaTipo devuelve la línea de la clave tipo: dentro del frontmatter (1 si no se encuentra).
func lineaTipo(n *boveda.Nota) int {
	for i := 1; i < n.CuerpoDesde-1 && i < len(n.Lineas); i++ {
		if strings.HasPrefix(n.Lineas[i], "tipo:") {
			return i + 1
		}
	}
	return 1
}
