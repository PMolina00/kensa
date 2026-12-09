package reglas

import (
	"fmt"
	"slices"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// estadosPermitidos copia «Valores de estado permitidos» de docs/convenciones-boveda.md (sin estudio).
var estadosPermitidos = map[string][]string{
	"proyecto":      {"activo", "completado", "archivado"},
	"tarea":         {"pendiente", "en-curso", "hecha"},
	"recurso":       {"por-leer", "leyendo", "leído"},
	"idea":          {"nueva", "refinada", "descartada"},
	"historia":      {"borrador", "lista", "en-curso", "revision", "hecha", "bloqueada"},
	"decision":      {"propuesta", "aceptada"},
	"entrega":       {"pendiente", "aprobada"},
	"documentacion": {"borrador", "activo"},
}

type estadoInvalido struct{}

func init() { Registrar(estadoInvalido{}) }

func (estadoInvalido) ID() string { return "estado-invalido" }

func (estadoInvalido) Descripcion() string { return "Valor de estado fuera de la lista de su tipo" }

func (r estadoInvalido) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if excluida(n) {
			continue
		}
		tipo, _ := n.Frontmatter["tipo"].(string)
		lista, ok := estadosPermitidos[tipo]
		if !ok {
			continue
		}
		bruto, ok := n.Frontmatter["estado"]
		if !ok || bruto == nil {
			continue
		}
		valor := fmt.Sprint(bruto)
		if strings.TrimSpace(valor) == "" {
			continue
		}
		if slices.Contains(lista, valor) {
			continue
		}
		msg := fmt.Sprintf("estado no permitido para %s: %s (permitidos: %s)", tipo, valor, strings.Join(lista, ", "))
		avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaPropiedad(n, "estado"), msg})
	}
	return avisos
}
