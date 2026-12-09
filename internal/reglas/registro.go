// Package reglas defines the rule contract and the rule registry. Each rule
// lives in its own file and registers itself from init().
package reglas

import (
	"fmt"
	"sort"

	"github.com/PMolina00/kensa/internal/boveda"
)

// Aviso is a warning reported by a rule about a note.
type Aviso struct {
	Regla   string `json:"regla"`
	Ruta    string `json:"ruta"`
	Linea   int    `json:"linea"` // 1 when the warning applies to the whole note
	Mensaje string `json:"mensaje"`
}

// Regla checks the whole vault and returns its warnings.
type Regla interface {
	ID() string
	Descripcion() string
	Revisar(b *boveda.Boveda) []Aviso
}

var registro = map[string]Regla{}

// Registrar adds a rule; call it from init(). It panics if the id is already
// registered.
func Registrar(r Regla) {
	if _, ok := registro[r.ID()]; ok {
		panic(fmt.Sprintf("reglas: duplicate rule id %q", r.ID()))
	}
	registro[r.ID()] = r
}

// Todas returns the registered rules sorted by id.
func Todas() []Regla {
	out := make([]Regla, 0, len(registro))
	for _, r := range registro {
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID() < out[j].ID() })
	return out
}
