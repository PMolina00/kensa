package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// nombre-invalido avisa de nombres con caracteres prohibidos o que empiezan o
// terminan por espacio o punto. No excluye ninguna carpeta.
type nombreInvalido struct{}

func init() { Registrar(nombreInvalido{}) }

func (nombreInvalido) ID() string { return "nombre-invalido" }

func (nombreInvalido) Descripcion() string {
	return "Nombre de nota con caracteres no permitidos o con espacio o punto en los extremos"
}

func (r nombreInvalido) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if i := strings.IndexAny(n.Nombre, `\:*?"<>|`); i >= 0 {
			msg := "nombre con carácter no permitido: " + n.Nombre[i:i+1]
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, msg})
		} else if n.Nombre != strings.Trim(n.Nombre, " .") {
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "el nombre empieza o termina por espacio o punto"})
		}
	}
	return avisos
}
