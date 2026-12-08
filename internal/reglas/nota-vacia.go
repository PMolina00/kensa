package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// nota-vacia es la regla de ejemplo: patrón a copiar para cualquier regla nueva.
type notaVacia struct{}

func init() { Registrar(notaVacia{}) }

func (notaVacia) ID() string { return "nota-vacia" }

func (notaVacia) Descripcion() string { return "Nota sin frontmatter ni cuerpo" }

func (r notaVacia) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if !n.TieneFrontmatter && strings.TrimSpace(n.Cuerpo) == "" {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "la nota está vacía"})
		}
	}
	return avisos
}
