package reglas

import (
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

type frontmatterAusente struct{}

func init() { Registrar(frontmatterAusente{}) }

func (frontmatterAusente) ID() string { return "frontmatter-ausente" }

func (frontmatterAusente) Descripcion() string {
	return "Nota sin frontmatter o con frontmatter ilegible"
}

func (r frontmatterAusente) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if strings.HasPrefix(n.Ruta, "08 Sistema/") || strings.HasPrefix(n.Ruta, "10 Fuentes/") {
			continue
		}
		switch {
		case !n.TieneFrontmatter:
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "la nota no tiene frontmatter"})
		case !n.FrontmatterValido:
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "el frontmatter no es YAML válido"})
		}
	}
	return avisos
}
