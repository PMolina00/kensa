package reglas

import (
	"sort"
	"testing"
)

func TestRegistrarRepetidoEntraEnPanico(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("esperaba pánico por id repetido")
		}
	}()
	Registrar(notaVacia{})
}

func TestTodasOrdenadas(t *testing.T) {
	var ids []string
	for _, r := range Todas() {
		ids = append(ids, r.ID())
	}
	if len(ids) == 0 || !sort.StringsAreSorted(ids) {
		t.Errorf("ids vacíos o sin ordenar: %v", ids)
	}
}
