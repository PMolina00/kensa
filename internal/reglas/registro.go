// Paquete reglas define el contrato de las reglas y su registro. Cada regla
// vive en su propio archivo y se registra sola desde init().
package reglas

import (
	"fmt"
	"sort"

	"github.com/PMolina00/kensa/internal/boveda"
)

// Aviso es un hallazgo de una regla sobre una nota.
type Aviso struct {
	Regla   string `json:"regla"`
	Ruta    string `json:"ruta"`
	Linea   int    `json:"linea"` // 1 si el aviso afecta a toda la nota
	Mensaje string `json:"mensaje"`
}

// Regla revisa la bóveda completa y devuelve sus avisos.
type Regla interface {
	ID() string
	Descripcion() string
	Revisar(b *boveda.Boveda) []Aviso
}

var registro = map[string]Regla{}

// Registrar añade una regla; debe llamarse desde init(). Entra en pánico si el
// id ya existe.
func Registrar(r Regla) {
	if _, ok := registro[r.ID()]; ok {
		panic(fmt.Sprintf("reglas: id repetido %q", r.ID()))
	}
	registro[r.ID()] = r
}

// Todas devuelve las reglas registradas ordenadas por id.
func Todas() []Regla {
	out := make([]Regla, 0, len(registro))
	for _, r := range registro {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}
