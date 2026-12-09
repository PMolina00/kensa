package reglas

import "github.com/PMolina00/kensa/internal/boveda"

type frontmatterAusente struct{}

func init() { Registrar(frontmatterAusente{}) }

func (frontmatterAusente) ID() string { return "frontmatter-ausente" }

func (frontmatterAusente) Descripcion() string {
	return "Note without frontmatter, or with unreadable frontmatter"
}

func (r frontmatterAusente) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if excluida(n) || vacia(n) { // an empty note is reported by nota-vacia only
			continue
		}
		switch {
		case !n.TieneFrontmatter:
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "note has no frontmatter"})
		case !n.FrontmatterValido:
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, 1, "frontmatter is not valid YAML"})
		}
	}
	return avisos
}
