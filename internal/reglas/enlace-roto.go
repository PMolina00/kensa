package reglas

import (
	"path"
	"strings"

	"github.com/PMolina00/kensa/internal/boveda"
)

// extAdjunto lists the extensions that make a target an attachment; anything
// else is resolved as a note.
var extAdjunto = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".svg": true, ".webp": true,
	".bmp": true, ".pdf": true, ".mp3": true, ".mp4": true, ".wav": true, ".ogg": true,
	".webm": true, ".mov": true, ".m4a": true, ".zip": true,
}

type enlaceRoto struct{}

func init() { Registrar(enlaceRoto{}) }

func (enlaceRoto) ID() string { return "enlace-roto" }

func (enlaceRoto) Descripcion() string { return "Wikilink whose target does not exist" }

func (r enlaceRoto) Revisar(b *boveda.Boveda) []Aviso {
	var avisos []Aviso
	for _, n := range b.Notas {
		if excluida(n) {
			continue
		}
		for _, e := range n.Enlaces {
			if e.Destino == "" {
				continue
			}
			if b.Resolver(e.Destino) != nil || b.ExisteAdjunto(e.Destino) {
				continue
			}
			msg := "link to missing note: "
			if extAdjunto[strings.ToLower(path.Ext(e.Destino))] {
				msg = "missing attachment: "
			}
			avisos = append(avisos, Aviso{r.ID(), n.Ruta, e.Linea, msg + e.Destino})
		}
	}
	return avisos
}
