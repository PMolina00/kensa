package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// excluida reports whether a note lives in the templates or sources folder,
// which most rules skip: their notes are not written by hand.
func excluida(n *boveda.Nota) bool {
	return strings.HasPrefix(n.Ruta, "08 Sistema/") || strings.HasPrefix(n.Ruta, "10 Fuentes/")
}

// lineaPropiedad returns the frontmatter line where prop is declared, or 1 if
// it is not found.
func lineaPropiedad(n *boveda.Nota, prop string) int {
	for i := 1; i < n.CuerpoDesde-1 && i < len(n.Lineas); i++ {
		if strings.HasPrefix(n.Lineas[i], prop+":") {
			return i + 1
		}
	}
	return 1
}

// vacia reports whether a note has neither frontmatter nor body. The
// nota-vacia rule reports it, so rules that would only restate the same
// problem (frontmatter-ausente, nota-huerfana) skip it.
func vacia(n *boveda.Nota) bool {
	return !n.TieneFrontmatter && strings.TrimSpace(n.Cuerpo) == ""
}
