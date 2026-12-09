package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// Unlike most rules, nombreInvalido also checks the templates and sources
// folders.
type nombreInvalido struct{}

func init() { Registrar(nombreInvalido{}) }

func (nombreInvalido) ID() string { return "nombre-invalido" }

func (nombreInvalido) Descripcion() string {
	return "Note name with forbidden characters, or starting or ending with a space or a dot"
}

func (r nombreInvalido) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if i := strings.IndexAny(n.Nombre, `\:*?"<>|`); i >= 0 {
			msg := "name contains a forbidden character: " + n.Nombre[i:i+1]
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, msg})
		} else if n.Nombre != strings.Trim(n.Nombre, " .") {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "name starts or ends with a space or a dot"})
		}
	}
	return avisos
}
