package reglas

import (
	"fmt"
	"slices"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// tiposValidos mirrors the `tipo` list in docs/vault-conventions.md.
var tiposValidos = []string{"inbox", "proyecto", "tarea", "estudio", "documentacion",
	"conocimiento", "recurso", "reunion", "diaria", "semanal", "area", "idea",
	"historia", "decision", "entrega", "home", "sistema"}

type tipoInvalido struct{}

func init() { Registrar(tipoInvalido{}) }

func (tipoInvalido) ID() string { return "tipo-invalido" }

func (tipoInvalido) Descripcion() string { return "Missing tipo, or a value that is not a known type" }

func (r tipoInvalido) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if !n.TieneFrontmatter || !n.FrontmatterValido || excluida(n) {
			continue
		}
		var valor string
		if bruto := n.Frontmatter["tipo"]; bruto != nil {
			valor = fmt.Sprint(bruto)
		}
		if strings.TrimSpace(valor) == "" {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaPropiedad(n, "tipo"), "missing property tipo"})
			continue
		}
		if !slices.Contains(tiposValidos, valor) {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaPropiedad(n, "tipo"), "unknown tipo: " + valor})
		}
	}
	return avisos
}
