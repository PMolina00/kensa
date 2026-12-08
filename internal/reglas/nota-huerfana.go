package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

var carpetasExentasHuerfana = []string{"00 Inbox/", "06 Diario/", "07 Archivo/", "08 Sistema/", "10 Fuentes/"}

var tiposExentosHuerfana = map[string]bool{"home": true, "sistema": true, "diaria": true, "semanal": true}

type notaHuerfana struct{}

func init() { Registrar(notaHuerfana{}) }

func (notaHuerfana) ID() string { return "nota-huerfana" }

func (notaHuerfana) Descripcion() string {
	return "Nota sin enlaces salientes a notas existentes y sin enlaces entrantes"
}

func (r notaHuerfana) Revisar(b *boveda.Boveda) []Aviso {
	// conectada contiene las notas con algún saliente válido o algún entrante.
	conectada := map[*boveda.Nota]bool{}
	for _, n := range b.Notas {
		for _, e := range n.Enlaces {
			if e.Destino == "" {
				continue
			}
			if d := b.Resolver(e.Destino); d != nil && d != n {
				conectada[n] = true
				conectada[d] = true
			}
		}
	}
	var avisos []Aviso
	for _, n := range b.Notas {
		if conectada[n] || exentaHuerfana(n) {
			continue
		}
		avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "nota huérfana: no enlaza a ninguna nota ni recibe enlaces"})
	}
	return avisos
}

func exentaHuerfana(n *boveda.Nota) bool {
	for _, p := range carpetasExentasHuerfana {
		if strings.HasPrefix(n.Ruta, p) {
			return true
		}
	}
	tipo, ok := n.Frontmatter["tipo"].(string)
	return ok && tiposExentosHuerfana[tipo]
}
