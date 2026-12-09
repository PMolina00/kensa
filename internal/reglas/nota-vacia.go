package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// notaVacia is the reference rule: copy it as the pattern for a new rule.
type notaVacia struct{}

func init() { Registrar(notaVacia{}) }

func (notaVacia) ID() string { return "nota-vacia" }

func (notaVacia) Descripcion() string { return "Note with neither frontmatter nor body" }

func (r notaVacia) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if !n.TieneFrontmatter && strings.TrimSpace(n.Cuerpo) == "" {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "note is empty"})
		}
	}
	return avisos
}
