package reglas

import (
	"sort"
	"testing"
)

func TestRegistrarDuplicateIDPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected a panic for a duplicate rule id")
		}
	}()
	Registrar(notaVacia{})
}

func TestTodasSorted(t *testing.T) {
	var ids []string
	for _, r := range Todas() {
		ids = append(ids, r.ID())
	}
	if len(ids) == 0 || !sort.StringsAreSorted(ids) {
		t.Errorf("ids empty or unsorted: %v", ids)
	}
}
