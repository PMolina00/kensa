package reglas

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/PMolina00/kensa/internal/boveda"
)

// fecha-formato comprueba el formato de las fechas y de la semana del frontmatter.
type fechaFormato struct{}

var propiedadesFecha = []string{"creada", "fecha", "inicio", "fecha_limite", "actualizada", "capturada"}

var reSemana = regexp.MustCompile(`^\d{4}-W(0[1-9]|[1-4]\d|5[0-3])$`)

func init() { Registrar(fechaFormato{}) }

func (fechaFormato) ID() string { return "fecha-formato" }

func (fechaFormato) Descripcion() string {
	return "Fechas del frontmatter con formato YYYY-MM-DD y semana con formato GGGG-Www"
}

func (r fechaFormato) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if strings.HasPrefix(n.Ruta, "08 Sistema/") || strings.HasPrefix(n.Ruta, "10 Fuentes/") {
			continue
		}
		revisar := func(prop string, valida func(string) bool) {
			v, ok := n.Frontmatter[prop]
			if !ok || v == nil {
				return
			}
			valor := fmt.Sprint(v)
			if valor == "" || valida(valor) {
				return
			}
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, lineaPropiedad(n, prop), prop + ": fecha no válida: " + valor})
		}
		for _, prop := range propiedadesFecha {
			revisar(prop, func(s string) bool {
				_, err := time.Parse("2006-01-02", s)
				return err == nil
			})
		}
		revisar("semana", reSemana.MatchString)
	}
	return avisos
}

// lineaPropiedad devuelve la línea del frontmatter donde se declara prop (1 si no se halla).
func lineaPropiedad(n *boveda.Nota, prop string) int {
	for i := 1; i < n.CuerpoDesde-1 && i < len(n.Lineas); i++ {
		if strings.HasPrefix(n.Lineas[i], prop+":") {
			return i + 1
		}
	}
	return 1
}
